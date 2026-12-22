# Project context

AI Factory {{.FactoryVersion}} · {{.Config}}

Headings inside document tags belong to the referenced source. Each tag identifies its path, type and whether it contains a summary or the full text.
{{range .Guides}}
## {{.Name}}

{{guide .}}
{{end}}
{{- if .Rules}}
## Applicable rules
{{range .Rules}}
### {{.Name}} · {{.Type}}

{{policy .}}

- Required: {{.Required}}
{{- if .Reviewer}}
- Reviewer: {{.Reviewer}}
{{- end}}
- Events: {{.Events}}
{{- if .Argv}}
- Arguments: {{printf "%q" .Argv}}
{{- end}}
{{- if .Package}}
- Package: {{.Package}}
{{- end}}
{{- if .Empty}}
- Standard output must be empty.
{{- end}}
{{- if .Timeout}}
- Timeout: {{.Timeout}}
{{- end}}
{{end}}{{end}}
{{- if .Guides}}
## Testing
{{range $stage,$args := .Tests}}
- {{$stage}}: {{printf "%q" $args}}
{{else}}
No test suites configured.
{{end}}
{{- if .Coverage}}
Minimum changed-line coverage {{.Coverage.Minimum}}%
{{else}}
No changed-line coverage threshold configured.
{{end}}{{end}}
{{- if .ADRs}}
## Accepted architecture decisions
{{range .ADRs}}{{record . false}}{{end}}{{end}}
{{- if .Item}}
## Work · {{.Item.ID}}
{{range .Related}}{{if not (and (eq .Kind "adr") (eq .Status "Accepted") .Approved)}}{{record . (and (eq .Kind "adr") (not .Approved))}}{{end}}{{end}}{{end}}
