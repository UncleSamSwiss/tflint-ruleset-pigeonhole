# TFLint Ruleset: pigeonhole

A [TFLint](https://github.com/terraform-linters/tflint) plugin that enforces which file each Terraform block lives in: every block in its pigeonhole. Every rule is opt-in and configurable, so teams encode their own conventions.

Work in progress: see [#1](https://github.com/UncleSamSwiss/tflint-ruleset-pigeonhole/issues/1).

## Rules

### `pigeonhole_block_file`

Each configured top-level block type (`terraform`, `provider`, `module`, `output`, `variable`, `locals`, `data`, `moved`, `import`, `removed`, `check`, `ephemeral`, `resource`) must be in one of its allowed files. Patterns match the file's basename, case-sensitively, with Go [`path.Match`](https://pkg.go.dev/path#Match) globs; exact names work too. A block type without a `files` entry isn't checked.

```hcl
rule "pigeonhole_block_file" {
  enabled  = true
  severity = "error" # default; or "warning", "notice"
  files = {
    terraform = ["main.tf", "backend.tf"]
    provider  = ["providers*.tf"]
    module    = ["modules.tf"]
    output    = ["outputs.tf"]
  }
}
```

## Development

Go is pinned to 1.25.x by the `toolchain` line in `go.mod` (newer Go breaks the SDK's gRPC dependency); build with `CGO_ENABLED=0`.

```sh
make test   # unit tests, plus the end-to-end tests if tflint is on PATH
make e2e    # end-to-end tests only, failing if tflint is missing
make build
```

The end-to-end tests (`e2e/`) build the plugin and run the real `tflint` with a plain run, `--chdir` and `--recursive` over the fixture trees in `testdata/e2e/`.
