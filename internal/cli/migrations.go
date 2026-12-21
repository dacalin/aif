package cli

import (
	"fmt"

	"ai-factory/migrations"
)

func (app *App) migrations() {
	current := migrations.Version(app.cfg.FactoryVersion)
	pending, err := migrations.Pending(current)
	check(err)
	if app.opt["json"] != "" {
		output(map[string]any{"projectVersion": current, "targetVersion": migrations.Current, "pending": pending})
		return
	}
	fmt.Printf("Project %s · target %s · %d pending migrations\n", current, migrations.Current, len(pending))
	for _, g := range pending {
		fmt.Printf("\n%s → %s · %s\n\n%s\n", g.From, g.To, g.Description, g.Content)
	}
}
