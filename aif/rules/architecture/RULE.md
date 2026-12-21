---
name: architecture
description: >-
  Respect package boundaries. Keep one rule runner per file, mutable state invocation-local and Markdown scaffolding in templates.
---

# Package boundaries

Keep external side effects in adapters. The entry point may expose the linker-supplied build version. See [the checker](main.go) for allowed imports.
