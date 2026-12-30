package config

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strconv"

	"github.com/hashicorp/hcl/v2"
	"github.com/hashicorp/hcl/v2/hclparse"
	"github.com/hashicorp/hcl/v2/hclwrite"
	"github.com/zclconf/go-cty/cty"
	"github.com/zclconf/go-cty/cty/gocty"
)

func files(dir string) ([]string, error) {
	paths, err := filepath.Glob(filepath.Join(dir, "*.hcl"))
	if err == nil && len(paths) == 0 {
		return nil, fmt.Errorf("no HCL files in %s", dir)
	}
	return paths, err
}

func Format(dir string, check bool) error {
	paths, err := files(dir)
	if err != nil {
		return err
	}
	for _, path := range paths {
		src, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		_, d := hclparse.NewParser().ParseHCL(src, path)
		if d.HasErrors() {
			return d
		}
		out := hclwrite.Format(src)
		if bytes.Equal(src, out) {
			continue
		}
		if check {
			return fmt.Errorf("%s needs formatting", path)
		}
		if err := os.WriteFile(path, out, 0644); err != nil {
			return err
		}
	}
	return nil
}

func Load(dir string) (*Config, error) {
	paths, err := files(dir)
	if err != nil {
		return nil, err
	}
	parser := hclparse.NewParser()
	var bodies []hcl.Body
	for _, path := range paths {
		f, d := parser.ParseHCLFile(path)
		if d.HasErrors() {
			return nil, d
		}
		bodies = append(bodies, f.Body)
	}
	ctx, body, err := evaluate(hcl.MergeBodies(bodies))
	if err != nil {
		return nil, err
	}
	blocks, attrs, d := body.PartialContent(&hcl.BodySchema{Blocks: []hcl.BlockHeaderSchema{{Type: "job", LabelNames: []string{"company"}}, {Type: "character", LabelNames: []string{"name"}}}})
	if d.HasErrors() {
		return nil, d
	}
	c := &Config{Port: 3030, WebMentionEndpoint: "https://mi.within.website/api/webmention/accept", ClackSet: []string{"Ashlynn"}, Resume: Resume{Name: "Xe Iaso", Tagline: "CEO @ Techaro", Location: Location{City: "Ottawa", Country: "CAN", Remote: true, StateOrProvince: "ON"}}}
	if err := decodeBody(ctx, attrs, c); err != nil {
		return nil, err
	}
	for _, b := range blocks.Blocks {
		switch b.Type {
		case "job":
			j := Job{Title: "Unknown", StartDate: "0000-01-01", Company: Company{Name: b.Labels[0], Location: defaultLocation()}, Salary: Salary{Currency: "USD", Per: "year"}, Locations: []Location{}, Highlights: []string{}}
			if err := decodeBody(ctx, b.Body, &j); err != nil {
				return nil, err
			}
			if j.Company.Name != b.Labels[0] {
				return nil, fmt.Errorf("%s: company does not match job label", b.DefRange)
			}
			c.JobHistory = append(c.JobHistory, j)
		case "character":
			ch := Character{Name: b.Labels[0], Stickers: []string{}}
			for _, p := range c.Pronouns {
				if p.Nominative == "she" {
					ch.Pronouns = p
				}
			}
			if err := decodeBody(ctx, b.Body, &ch); err != nil {
				return nil, err
			}
			c.Characters = append(c.Characters, ch)
		}
	}
	if p := os.Getenv("PORT"); p != "" {
		c.Port, err = strconv.Atoi(p)
		if err != nil || c.Port < 0 {
			return nil, fmt.Errorf("invalid PORT %q", p)
		}
	}
	if endpoint := os.Getenv("WEBMENTION_ENDPOINT"); endpoint != "" {
		c.WebMentionEndpoint = endpoint
	}
	return c, nil
}

func defaultLocation() Location { return Location{Country: "CAN", Remote: true} }

func decodeBody(ctx *hcl.EvalContext, body hcl.Body, out any) error {
	schema := &hcl.BodySchema{}
	typ := reflect.TypeOf(out).Elem()
	for i := 0; i < typ.NumField(); i++ {
		key := typ.Field(i).Tag.Get("cty")
		if key == "characters" || key == "job_history" || typ == reflect.TypeOf(Character{}) && key == "name" {
			continue
		}
		schema.Attributes = append(schema.Attributes, hcl.AttributeSchema{Name: key})
	}
	content, d := body.Content(schema)
	if d.HasErrors() {
		return d
	}
	for key, a := range content.Attributes {
		v, d := a.Expr.Value(ctx)
		if d.HasErrors() {
			return d
		}
		if err := setField(reflect.ValueOf(out).Elem(), key, v); err != nil {
			return fmt.Errorf("%s: %w", a.Range, err)
		}
	}
	return nil
}

// Decode only supplied fields so nested objects retain their defaults.
func setField(dst reflect.Value, key string, v cty.Value) error {
	for i := 0; i < dst.NumField(); i++ {
		if dst.Type().Field(i).Tag.Get("cty") != key {
			continue
		}
		if err := decode(dst.Field(i), v); err != nil {
			return fmt.Errorf("%s: %w", key, err)
		}
		return nil
	}
	return fmt.Errorf("unknown attribute %q", key)
}

func decode(dst reflect.Value, v cty.Value) error {
	if v.IsNull() {
		return nil
	}
	t := v.Type()
	switch dst.Kind() {
	case reflect.Pointer:
		dst.Set(reflect.New(dst.Type().Elem()))
		return decode(dst.Elem(), v)
	case reflect.Struct:
		if !t.IsObjectType() && !t.IsMapType() {
			return fmt.Errorf("expected object")
		}
		switch p := dst.Addr().Interface().(type) {
		case *Stock:
			*p = Stock{Kind: "Options", VestingYears: 4, CliffYears: 1}
		case *Location:
			if *p == (Location{}) {
				*p = defaultLocation()
			}
		case *Salary:
			if *p == (Salary{}) {
				*p = Salary{Currency: "USD", Per: "year"}
			}
		}
		it := v.ElementIterator()
		for it.Next() {
			k, x := it.Element()
			if err := setField(dst, k.AsString(), x); err != nil {
				return err
			}
		}
		if s, ok := dst.Interface().(Stock); ok && s.Kind != "Grant" && s.Kind != "Options" {
			return fmt.Errorf("invalid stock kind %q", s.Kind)
		}
	case reflect.Slice:
		if !t.IsTupleType() && !t.IsListType() {
			return fmt.Errorf("expected list")
		}
		dst.Set(reflect.MakeSlice(dst.Type(), v.LengthInt(), v.LengthInt()))
		it := v.ElementIterator()
		for i := 0; it.Next(); i++ {
			_, x := it.Element()
			if err := decode(dst.Index(i), x); err != nil {
				return fmt.Errorf("[%d]: %w", i, err)
			}
		}
	default:
		if err := gocty.FromCtyValue(v, dst.Addr().Interface()); err != nil {
			return err
		}
		if dst.Kind() == reflect.Int && dst.Int() < 0 {
			return fmt.Errorf("expected nonnegative integer")
		}
	}
	return nil
}
