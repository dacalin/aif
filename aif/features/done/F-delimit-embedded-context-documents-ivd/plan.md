---
ID: F-delimit-embedded-context-documents-ivd
Kind: feature
Name: Delimit embedded context documents
Status: Done
Description: ""
Components: [cli, workflow]
DependsOn: []
Integration: passed
PlanApprovedAt: "2026-12-20T00:40:08Z"
PlanDigest: 9c76692da910b02e5bc23e5661eadc85bd357e253bbc76a599c5c81721fedf83
PlanReference: 'Conversation 2026-12-20 approving XML document boundaries: "okay, lets try with XML. go"'
PlanReviewer: Project owner
Tested: 13a641de7c63618c099641e7bcee38e331ae384f74cd0316de6670bc64c8884a
---

## Goal
Separate embedded Markdown from the generated context outline.

## Acceptance criteria
Each guide, rule and record has a document tag with path, type and full or summary mode. Generated headings and check settings stay outside. JSON stays unchanged.

## Design
Render XML-style delimiters in the Markdown view. Escape conflicting tags. Exercise project, scoped, rule, work item and JSON output through the CLI.

## Architecture impact

None: Presentation only. No changes to adapters, storage, JSON contracts, topics or security boundaries.

## Documentation impact

- [x] Overview reviewed
- [x] Architecture and component docs reviewed
- [x] Rules reviewed
- [x] README reviewed

README documents the Markdown boundaries and escaping. Overview, architecture, component contracts and rule policies are unchanged. Unit tests, six required checks and CLI integration tests passed.
