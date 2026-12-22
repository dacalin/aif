---
ID: F-track-follow-up-corrections-and-recommend-prevention-zln/T-001
Kind: task
Name: Route follow-ups through tasks and analyze prevention in both clients
Status: Done
Description: ""
Components: [cli, workflow]
DependsOn: []
CompletedAt: "2026-12-22T11:13:38.503355879Z"
Tested: bf8f683ced37f85980c2b242eac67618c1e7665afd0430da5f7b552efdc2293c
Unit: passed
---

## Acceptance criteria
Verify client instructions, correction routing, optional notes, prevention approval, upgrade and migration. Exercise archived task correction and changed scope.

## Implementation
Updated project and scaffold instructions, implementation routing, aif-learn, optional task notes and 0.0.6 guide. Kept checkout marker compatible with the installed 0.0.5 client.

## Unit tests
TestScaffoldingFollowUp and TestFollowUpGuide cover the template and migration. CLI cases cover upgrade, archived work and stale plan rejection.

## Follow-up and prevention

R-001 found that unrelated approval text satisfied the scaffold test. Scoped the assertion to the prevention instruction and verified it fails in a disposable copy with only that clause removed. For release preparation, synchronize aif/config.yaml after the installed client supports 0.0.6, then verify zero pending migrations.
