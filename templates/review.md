
## Independent review
{{range .Results}}
### {{.Rule}} · {{.Verdict}}

{{.Evidence}}
{{range .Findings}}
#### {{.Severity}} · {{.Task}} · {{.Location}}

{{.Finding}}

- Risk — {{.Risk}}
- Correction — {{.Correction}}
- Verification — {{.Verification}}
{{end}}{{end}}
