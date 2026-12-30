# Site configuration

Edit the HCL files here and run these commands from the repository root.

```sh
go run ./cmd/xesitectl config fmt
go run ./cmd/xesitectl config validate
go run ./cmd/xesitectl config fmt --check
```

The development server watches this directory. Lume and the Typst resume
use the same configuration. Edit resume.hcl for content and resume/resume.typ
at the repository root for PDF layout.

## Editing records

To add someone to the job board, append an object to the signalboost list
in signalboost.hcl. Keep the trailing comma.

```hcl
{
  name = "Example"
  tags = ["Go", "Linux"]
  links = [
    { title = "Portfolio", url = "https://example.org" },
  ]
},
```

Use snake_case for fields. Each top-level attribute can appear once.
Job and character blocks preserve source order within each file and
lexical filename order across files. A job label must match the company
name. A character label supplies the character name.

## Expressions

All files share locals and functions. Use local.name to reference a value.
Forward references work across files. Cycles and recursive functions fail
validation. Use a static name when referencing another local in a definition.

```hcl
locals {
  example = merge(local.ottawa, { remote = false })
}

function "monthly" {
  params = [amount]
  result = merge(annual(amount), { per = "month" })
}
```

Use annual(rate), annual_cad(rate), or hourly(rate) for salaries.
Defaults are USD per year, remote work in Canada, and stock options
vesting over four years with a one-year cliff. Stock stays out of site JSON.

Expressions support conditionals, for expressions, interpolation, and
the following built-ins.

- Objects and collections use merge, keys, values, lookup, concat,
  flatten, distinct, sort, length, contains, and range.
- Strings use join, split, lower, upper, trimspace, replace, and format.
- Numbers use min, max, abs, ceil, and floor.
- Other helpers include coalesce, try, can, jsonencode, and jsondecode.

PORT and WEBMENTION_ENDPOINT override port and web_mention_endpoint.
Expressions have no access to arbitrary environment variables or files.
