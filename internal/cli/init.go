package cli

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"ai-factory/internal/workflow"
	"ai-factory/skills"
	"ai-factory/templates"

	"gopkg.in/yaml.v3"
)

const manifest = "aif/.skills.yaml"

func (app *App) initProject(cmd string) {
	requireGo()
	agent := app.opt["agent"]
	if agent == "" {
		agent = "codex"
	}
	if !contains([]string{"codex", "claude", "both", "none"}, agent) {
		fail("invalid agent")
	}
	files := map[string]string{}
	if cmd == "init" {
		app.scaffold(files)
	} else if !exists("aif/config.yaml") {
		fail("run aif init first")
	}
	for _, name := range workflow.DefaultReviews() {
		files["aif/rules/"+name+"/SKILL.md"] = templates.Text("reviews/" + name + ".md")
	}
	files["aif/components/TEMPLATE.md"] = templates.Text("component.md")
	addSkills(files, agent)
	managed := map[string]string{}
	if exists(manifest) {
		check(yaml.Unmarshal(read(manifest), &managed))
	}
	if cmd == "init" && agent != "none" {
		addInstructions(files, agent)
	}
	var paths, retired []string
	if cmd == "update" {
		retired = retireSkills(files, managed)
	}
	paths = planWrites(files, managed, cmd)
	app.applyWrites(files, paths, retired)
}

func (app *App) scaffold(files map[string]string) {
	check(yaml.Unmarshal([]byte(templates.Text("config.yaml")), &app.cfg))
	app.cfg.Git.Base = app.base()
	files["aif/config.yaml"] = string(yamlBytes(app.cfg))
	for _, area := range []string{"features/open", "features/done", "issues/open", "issues/done", "components", "adr"} {
		files["aif/"+area+"/.gitkeep"] = ""
	}
	files["aif/rules/go.mod"] = templates.Text("rules.mod")

	for _, name := range []string{"overview.md", "architecture.md"} {
		files["aif/"+name] = templates.Text(name)
	}
}

func addSkills(files map[string]string, agent string) {
	entries, err := skills.Templates.ReadDir(".")
	check(err)
	for client, dir := range map[string]string{"codex": ".agents", "claude": ".claude"} {
		if agent != client && agent != "both" {
			continue
		}
		for _, entry := range entries {
			path := entry.Name() + "/SKILL.md"
			body, err := skills.Templates.ReadFile(path)
			check(err)
			files[dir+"/skills/"+path] = string(body)
		}
	}
}

func addInstructions(files map[string]string, agent string) {
	for client, path := range map[string]string{"codex": "AGENTS.md", "claude": "CLAUDE.md"} {
		if agent != client && agent != "both" {
			continue
		}
		text := ""
		if exists(path) {
			text = string(read(path))
		}
		if !strings.Contains(text, "<!-- aif -->") {
			files[path] = text + "\n" + templates.Text("instructions.md")
		}
	}
}

func retireSkills(files, managed map[string]string) []string {
	var retired []string
	for _, dir := range []string{".agents", ".claude"} {
		next := dir + "/skills/aif-implement/SKILL.md"
		old := dir + "/skills/aif-start/SKILL.md"
		if _, selected := files[next]; !selected || managed[old] == "" {
			continue
		}
		if exists(old) {
			if hash(read(old)) != managed[old] || exists(next) && hash(read(next)) != managed[next] {
				fmt.Fprintln(os.Stderr, "preserving legacy skill", old)
				continue
			}
			retired = append(retired, old)
		}
		delete(managed, old)
	}
	return retired
}

func preserveFile(p, body, cmd string, skill bool, managed map[string]string) bool {
	if !exists(p) || p == "AGENTS.md" || p == "CLAUDE.md" {
		return false
	}
	if !skill || cmd != "update" {
		return true
	}
	current := read(p)
	if string(current) == body {
		return true
	}
	if managed[p] != hash(current) {
		fmt.Fprintln(os.Stderr, "preserving edited skill", p)
		return true
	}
	return false
}

func planWrites(files, managed map[string]string, cmd string) []string {
	var paths []string
	for p, body := range files {
		skill := strings.HasSuffix(p, "/SKILL.md")
		if preserveFile(p, body, cmd, skill, managed) {
			continue
		}

		if skill {
			if managed == nil {
				managed = map[string]string{}
			}
			managed[p] = hash([]byte(body))
		}
		paths = append(paths, p)
	}
	if len(managed) > 0 && (!exists(manifest) || string(read(manifest)) != string(yamlBytes(managed))) {
		files[manifest] = string(yamlBytes(managed))
		paths = append(paths, manifest)
	}
	sort.Strings(paths)
	return paths
}

func (app *App) applyWrites(files map[string]string, paths, retired []string) {
	for _, p := range paths {
		if app.opt["dry-run"] == "" {
			write(p, []byte(files[p]))
		}
	}
	for _, old := range retired {
		if app.opt["dry-run"] == "" {
			check(os.Remove(old))
			_ = os.Remove(filepath.Dir(old)) // Only removes an empty directory.
		}
		paths = append(paths, "remove "+old)
	}
	if app.opt["json"] != "" {
		output(paths)
	} else {
		fmt.Println(strings.Join(paths, "\n"))
	}
}
