---
ID: F-delimit-embedded-context-documents-ivd/T-001
Kind: task
Name: Wrap Markdown sources with typed document tags
Status: Done
Description: ""
Components: [cli, workflow]
DependsOn: []
CompletedAt: "2026-12-20T00:40:56.430433441Z"
Tested: a2a543757b69318f6df37ddd2c177161b396e9ced22497f0e6639f5a1b7324dc
Unit: passed
---

## Acceptance criteria
Show source boundaries around embedded Markdown, preserving nested headings and leaving generated metadata outside.

## Implementation
Use shared document formatting from the context template and record renderer.

## Unit tests
Cover escaped attributes, conflicting tags, full and summary modes and preserved headings.
