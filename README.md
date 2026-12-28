# golangci-lint-plugins

Custom linters for [golangci-lint](https://golangci-lint.run) using the
[module plugin system](https://golangci-lint.run/plugins/module-plugins/).

Each linter lives in its own top-level directory, with a `README.md` that
describes what it checks. The directory name is the linter name.

## Usage

Add the [ctxflow](ctxflow/) plugin to `.custom-gcl.yml`. For another plugin,
replace `ctxflow` with its directory name in both configuration files.

```yaml
version: v2.16.0
plugins:
  - module: github.com/TrogonStack/golangci-lint-plugins
    import: github.com/TrogonStack/golangci-lint-plugins/ctxflow/plugin
    version: v0.3.1
```

Build the custom binary with `golangci-lint custom`. Enable the plugin and
the built-in `nolintlint` linter in your project's `.golangci.yml`.

```yaml
version: "2"
linters:
  default: standard
  enable:
    - ctxflow
    - nolintlint
  settings:
    nolintlint:
      require-specific: true
      require-explanation: true
      allow-unused: false
    custom:
      ctxflow:
        type: module
```

## Suppressing a finding

This repository uses [`nolintlint`](.golangci.yml) to check suppressions
across all enabled linters. Enable it in your own project as shown above.
Loading a plugin does not import this repository's lint settings.

Name the linter and explain why the exception is necessary on the affected line.

```go
logger.Warn("connection lost") //nolint:ctxflow // The driver invokes this callback without a request context.
```

Use `//nolint:linter1,linter2 // reason` to name multiple linters.
`nolintlint` rejects `//nolint`, `//nolint:all` and directives without an
explanation. Remove a suppression when it no longer silences a finding.
