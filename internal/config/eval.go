package config

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/hashicorp/hcl/v2"
	"github.com/hashicorp/hcl/v2/ext/tryfunc"
	"github.com/hashicorp/hcl/v2/ext/userfunc"
	"github.com/hashicorp/hcl/v2/hclsyntax"
	"github.com/zclconf/go-cty/cty"
	"github.com/zclconf/go-cty/cty/function"
	"github.com/zclconf/go-cty/cty/function/stdlib"
)

func builtins() map[string]function.Function {
	return map[string]function.Function{
		"merge":      stdlib.MergeFunc,
		"keys":       stdlib.KeysFunc,
		"values":     stdlib.ValuesFunc,
		"lookup":     stdlib.LookupFunc,
		"concat":     stdlib.ConcatFunc,
		"flatten":    stdlib.FlattenFunc,
		"distinct":   stdlib.DistinctFunc,
		"sort":       stdlib.SortFunc,
		"length":     stdlib.LengthFunc,
		"contains":   stdlib.ContainsFunc,
		"range":      stdlib.RangeFunc,
		"join":       stdlib.JoinFunc,
		"split":      stdlib.SplitFunc,
		"lower":      stdlib.LowerFunc,
		"upper":      stdlib.UpperFunc,
		"trimspace":  stdlib.TrimSpaceFunc,
		"replace":    stdlib.ReplaceFunc,
		"format":     stdlib.FormatFunc,
		"min":        stdlib.MinFunc,
		"max":        stdlib.MaxFunc,
		"abs":        stdlib.AbsoluteFunc,
		"ceil":       stdlib.CeilFunc,
		"floor":      stdlib.FloorFunc,
		"coalesce":   stdlib.CoalesceFunc,
		"try":        tryfunc.TryFunc,
		"can":        tryfunc.CanFunc,
		"jsonencode": stdlib.JSONEncodeFunc,
		"jsondecode": stdlib.JSONDecodeFunc,
	}
}

func evaluate(body hcl.Body) (*hcl.EvalContext, hcl.Body, error) {
	ctx := &hcl.EvalContext{Variables: map[string]cty.Value{}, Functions: builtins()}
	defs, rest, diags := body.PartialContent(&hcl.BodySchema{Blocks: []hcl.BlockHeaderSchema{{Type: "locals"}, {Type: "function", LabelNames: []string{"name"}}}})
	if diags.HasErrors() {
		return nil, nil, diags
	}
	nodes := map[string]hcl.Expression{}
	for _, b := range defs.Blocks {
		attrs, d := b.Body.JustAttributes()
		if d.HasErrors() {
			return nil, nil, d
		}
		if b.Type == "function" {
			name := b.Labels[0]
			_, builtin := ctx.Functions[name]
			if builtin || nodes["function."+name] != nil {
				return nil, nil, fmt.Errorf("%s: duplicate function %s", b.DefRange, name)
			}
			if a := attrs["result"]; a != nil {
				nodes["function."+name] = a.Expr
			}
			continue
		}
		for k, a := range attrs {
			if nodes["local."+k] != nil {
				return nil, nil, fmt.Errorf("%s: duplicate local %s", a.Range, k)
			}
			nodes["local."+k] = a.Expr
		}
	}
	funcs, _, d := userfunc.DecodeUserFunctions(body, "function", func() *hcl.EvalContext { return ctx })
	if d.HasErrors() {
		return nil, nil, d
	}
	maps.Copy(ctx.Functions, funcs)
	locals := map[string]cty.Value{}
	ctx.Variables["local"] = cty.EmptyObjectVal
	// Visit function bodies too, since a call can indirectly depend on another local.
	active := map[string]bool{}
	var visit func(string) error
	visit = func(name string) error {
		e := nodes[name]
		if e == nil {
			return nil
		}
		if active[name] {
			return fmt.Errorf("%s: cyclic dependency on %s", e.Range(), name)
		}
		active[name] = true
		for _, t := range e.Variables() {
			if t.RootName() != "local" {
				continue
			}
			if len(t) < 2 {
				return fmt.Errorf("%s: use a static local name", t.SourceRange())
			}
			var key string
			switch v := t[1].(type) {
			case hcl.TraverseAttr:
				key = v.Name
			case hcl.TraverseIndex:
				if v.Key.Type() == cty.String {
					key = v.Key.AsString()
				}
			}
			if err := visit("local." + key); err != nil {
				return err
			}
		}
		var failed error
		hclsyntax.VisitAll(e.(hclsyntax.Expression), func(n hclsyntax.Node) hcl.Diagnostics {
			if call, ok := n.(*hclsyntax.FunctionCallExpr); ok && failed == nil {
				failed = visit("function." + call.Name)
			}
			return nil
		})
		if failed != nil {
			return failed
		}
		if key, ok := strings.CutPrefix(name, "local."); ok {
			v, d := e.Value(ctx)
			if d.HasErrors() {
				return d
			}
			locals[key] = v
			ctx.Variables["local"] = cty.ObjectVal(locals)
		}
		delete(nodes, name)
		return nil
	}
	for _, name := range slices.Sorted(maps.Keys(nodes)) {
		if err := visit(name); err != nil {
			return nil, nil, err
		}
	}
	return ctx, rest, nil
}
