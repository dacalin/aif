---
ID: F-modular-cli-zg5
Kind: feature
Name: Modular CLI
Status: Done
Description: Separate workflow policies, storage, checks and presentation without breaking existing repositories.
Components: []
DependsOn: []
Integration: passed
Tested: 7c4a8d7b7c9fe1ca9464b551e58da6ce5aed059d2bac507649e63478dcb75b56
---

## Goal

Use AI Factory to refactor itself and keep existing projects readable.

## Acceptance criteria

- Existing CLI workflows and skill installs pass unchanged.
- Load headers for local lists and batch Git reads.
- Verify exact checklist labels, recover interrupted transitions and fail visibly on Git errors.
- Support typed check results without removing legacy strings.

## Design

Use embedded templates, capability packages, and repository-local checks.

## Documentation impact

- [x] Overview reviewed
- [x] Architecture and component docs reviewed
- [x] Rules reviewed
- [x] README reviewed

Updated the package map, architecture, development rules, component guidance and README. The CLI keeps the legacy JSON checks and Markdown fields.
