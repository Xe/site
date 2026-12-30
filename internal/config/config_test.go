package config

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoad(t *testing.T) {
	t.Setenv("PORT", "")
	t.Setenv("WEBMENTION_ENDPOINT", "")
	c, err := Load("../../config")
	if err != nil {
		t.Fatal(err)
	}
	stocks := 0
	for _, j := range c.JobHistory {
		if j.Salary.Stock != nil {
			stocks++
		}
	}
	if len(c.Characters) == 0 || len(c.JobHistory) == 0 || stocks == 0 {
		t.Fatal("missing site data")
	}
	data, err := json.Marshal(c)
	if err != nil || strings.Contains(string(data), `"stock":`) {
		t.Fatal("unexpected stock output", err)
	}
}

func TestExpressions(t *testing.T) {
	t.Setenv("PORT", "4000")
	t.Setenv("WEBMENTION_ENDPOINT", "https://example.org")
	dir := t.TempDir()
	for name, src := range map[string]string{
		"a.hcl": `locals { a = f(3) }
clack_set = [for x in local.a : upper(x)]
function "f" {
 params = [n]
 result = [for i in range(n) : local.prefix]
}`,
		"b.hcl": `locals { prefix = "hi" }
job "Test" {
 salary = merge({ amount = 42 }, { stock = {} })
 locations = [{}]
}`} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(src), 0600); err != nil {
			t.Fatal(err)
		}
	}
	c, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	j := c.JobHistory[0]
	if c.Port != 4000 || c.WebMentionEndpoint != "https://example.org" || strings.Join(c.ClackSet, "") != "HIHIHI" || j.Salary.Currency != "USD" || j.Salary.Stock.VestingYears != 4 || !j.Locations[0].Remote {
		t.Fatal(c)
	}
}

func TestInvalid(t *testing.T) {
	for _, src := range []string{`locals { a = local.a }`, `locals { a = 1 }
locals { a = 2 }`, `function "f" {
 params = []
 result = f()
}`, `port = local.missing`, `port = -1`, `port = "hello"`, `unknown = 42`, `job "x" { salary = {stock = {kind = "bad"}} }`} {
		t.Run(src, func(t *testing.T) {
			dir := t.TempDir()
			if err := os.WriteFile(filepath.Join(dir, "bad.hcl"), []byte(src), 0600); err != nil {
				t.Fatal(err)
			}
			if _, err := Load(dir); err == nil || !strings.Contains(err.Error(), "bad.hcl:") {
				t.Fatalf("expected source diagnostic, got %v", err)
			}
		})
	}
}
