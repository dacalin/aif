// Package skills bundles the Markdown templates installed by aif init and update.
package skills

import "embed"

//go:embed aif-*/SKILL.md
var Templates embed.FS
