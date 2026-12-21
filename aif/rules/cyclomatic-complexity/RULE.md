---
name: cyclomatic-complexity
description: >-
  Keep functions, methods and closures within the configured --max. Simplify branching and extract independent responsibilities.
---

# Cyclomatic complexity

The required check scans `cmd`, `internal`, `skills`, `templates`, `examples` and `aif/rules` on task finish, pre-commit, CI and before close. It skips generated Go files, `*_test.go` files and directories named `testdata`, `fixtures` or `vendor`.

Each function starts at 1. Add 1 for each `if` (including `else if`), loop (including `range`), non-default switch or select case, `&&` and `||`. Each closure has its own score. A case with multiple values counts once.

Use a positive integer in the configured `--max` flag. The limit is inclusive. Run `bin/aif check --rule cyclomatic-complexity`.
