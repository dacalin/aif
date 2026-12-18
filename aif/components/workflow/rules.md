# Workflow

- Keep transition tests independent of command execution and Git.
- Preserve existing status labels, identifiers and unknown header fields.
- Every new transition that rewrites related records should use the `documents` package's recoverable save.
