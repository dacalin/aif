package cli

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"math/big"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"ai-factory/internal/config"
	"ai-factory/internal/documents"
	gitclient "ai-factory/internal/git"
	reporting "ai-factory/internal/output"
	"ai-factory/internal/workflow"
	"ai-factory/internal/worktree"
	"ai-factory/migrations"

	"gopkg.in/yaml.v3"
)

type problem string

func fail(f string, a ...any) { panic(problem(fmt.Sprintf(f, a...))) }
func check(e error) {
	if e != nil {
		fail("%v", e)
	}
}

func read(p string) []byte                           { b, e := os.ReadFile(p); check(e); return b }
func exists(p string) bool                           { _, e := os.Lstat(p); return e == nil }
func write(path string, b []byte)                    { check(documents.Write(path, b)) }
func save(d ...*Doc)                                 { check(documents.Save("", d...)) }
func load(dir string) workflow.Records               { m, e := documents.Load(dir, false); check(e); return m }
func git(dir string, args ...string) (string, error) { return gitclient.Run(dir, args...) }
func parent(id string) string                        { return workflow.Parent(id) }
func yamlBytes(v any) []byte                         { b, e := yaml.Marshal(v); check(e); return b }
func output(v any)                                   { enc := json.NewEncoder(os.Stdout); enc.SetIndent("", "  "); check(enc.Encode(v)) }
func hash(b []byte) string                           { return fmt.Sprintf("%x", sha256.Sum256(b)) }
func (app *App) base() string {
	if app.opt["base"] != "" {
		return app.opt["base"]
	}
	if app.cfg.Git.Base != "" {
		return app.cfg.Git.Base
	}
	b, _ := git(".", "symbolic-ref", "--short", "refs/remotes/origin/HEAD")
	return b
}

func (app *App) get(id string) *Doc {
	d := app.docs[id]
	if d == nil {
		fail("unknown ID %q", id)
	}
	return d
}

func contains(a []string, x string) bool {
	for _, v := range a {
		if v == x {
			return true
		}
	}
	return false
}

func split(s string) []string {
	if s == "" {
		return nil
	}
	return strings.Split(s, ",")
}

func slug(s string) string {
	return strings.Trim(regexp.MustCompile("[^a-z0-9]+").ReplaceAllString(strings.ToLower(s), "-"), "-")
}

func code() string {
	s := ""
	for range 3 {
		n, e := rand.Int(rand.Reader, big.NewInt(36))
		check(e)
		s += string("abcdefghijklmnopqrstuvwxyz0123456789"[n.Int64()])
	}
	return s
}

const help = `aif — repository workflows for AI-assisted development

  --version
  recover [--dry-run]
  init [--agent codex|claude|both|none] [--base dev] [--dry-run]
  update [--agent codex|claude|both] [--dry-run]
  new feature|issue NAME [--components a,b] [--worktree]
  task add ID NAME [--after ID,ID]
  decision add ID NAME [--routine] | decision list ID [--pending]
  decision resolve DECISION --answer TEXT --by NAME --ref REFERENCE
      [--status Accepted|Rejected|Superseded] [--replacement DECISION]
  adr supersede OLD --by NEW
  plan submit ID | adr add ID NAME | approve ID --by NAME --ref REFERENCE
  list [--kind task] [--status TODO] [--ready] [--all-worktrees]
  stats [ID] [--json]
  activity ID planning|implementing|documenting|reviewing|end [--detail LABEL]
  branches [--pending | --merged | --cleanup] [--base REF] [--json]
  status [ID] [--current] [--include-merged] [--fetch] | validate
      --fetch updates the remote-tracking base every five minutes in interactive status.
      Terminal status refreshes every 5s until Ctrl+C. Redirect or use --json for one snapshot.
  context [ID] [--component NAME] [--full] [--json] | context --rule NAME [--json]
  migrations [--json]
  start ID [--worktree] | test unit|integration ID | finish TASK | close ID | reopen ID --reason TEXT
  check [--component NAME] [--rule NAME] [--all] [--list] [--explain]
      Runs all bound Go and command rules. --all includes skill reviews.
  check --event EVENT [--task ID] [--explain]
  review ID --prepare | review ID --report FILE  (use - for stdin)
  review ID RULE --verdict pass|fail --evidence TEXT
  Add --json for machine-readable output.`

func Run(args []string) (exit int) {
	app := &App{}
	app.opt = map[string]string{}
	defer func() {
		if r := recover(); r != nil {
			if _, ok := r.(problem); !ok {
				panic(r)
			}
			if app.opt["json"] != "" {
				output(map[string]any{"error": r, "version": 1, "checks": app.report.Checks, "results": app.report.Results})
			} else if len(app.report.Checks) > 0 {
				// Keep the summary on the same stream as the rows, even in a pipe.
				fmt.Println(r)
			} else {
				fmt.Fprintln(os.Stderr, "aif:", r)
			}
			exit = 1
		}
	}()
	a := app.parseArgs(args)
	if len(a) == 0 || a[0] == "help" || app.opt["help"] != "" {
		fmt.Println(help)
		return
	}
	cmd := a[0]
	app.command = cmd
	timingArgs(cmd, a, app.opt)
	app.branchOptions(a)
	app.validateCheckOptions(cmd, a)
	app.validateCommandOptions(cmd)
	app.validateReviewArgs(a)
	if cmd != "branches" {
		app.validatePlanningArgs(a)
	}
	if cmd == "adr" {
		validateADRArgs(a, app.opt["by"])
	}
	if cmd != "context" && app.opt["full"] != "" {
		fail("--full requires context")
	}
	a = append(a, "", "", "")
	if cmd == "init" || cmd == "update" {
		app.initProject(cmd)
		return
	}
	app.runProject(cmd, a)
	return
}

func (app *App) loadConfig() {
	cfg, err := config.Parse(read("aif/config.yaml"))
	check(err)
	if migrations.Version(cfg.FactoryVersion) != migrations.Current {
		_, err = migrations.Pending(cfg.FactoryVersion)
		check(err)
	}
	app.cfg = cfg
	app.validateReviewConfig()
}

type Doc = workflow.Record
type App struct {
	command   string
	inventory *worktree.Inventory
	opt       map[string]string
	cfg       config.Config
	docs      workflow.Records
	report    reporting.Report
}

func (app *App) parseArgs(args []string) []string {
	var a []string
	for i := 1; i < len(args); i++ {
		s := args[i]
		if !strings.HasPrefix(s, "--") {
			a = append(a, s)
			continue
		}
		k := s[2:]
		switch k {
		case "fetch", "merged", "cleanup", "prepare", "routine", "pending", "full", "json", "ready", "current", "all-worktrees", "include-merged", "worktree", "dry-run", "explain", "help", "all", "list":
			app.opt[k] = "yes"
		case "detail", "report", "answer", "replacement", "rule", "agent", "base", "components", "description", "after", "kind", "status", "component", "by", "ref", "reason", "event", "task", "verdict", "evidence":
			i++
			if i >= len(args) {
				fail("missing --%s value", k)
			}
			app.opt[k] = args[i]
		default:
			fail("unknown flag --%s", k)
		}
	}
	return a
}

func (app *App) validateCheckOptions(cmd string, a []string) {
	if cmd == "context" {
		app.validateContext(a)
		return
	}
	if cmd == "check" {
		if len(a) > 1 {
			fail("unexpected argument %q; use --rule NAME or --component NAME", a[1])
		}
		if app.opt["event"] != "" && (app.opt["rule"] != "" || app.opt["component"] != "" || app.opt["list"] != "" || app.opt["all"] != "") {
			fail("use --event separately from manual check options")
		}
	} else if app.opt["list"] != "" || app.opt["rule"] != "" || app.opt["all"] != "" {
		fail("--list, --rule and --all require check")
	}
}

func (app *App) validateCommandOptions(cmd string) {
	if app.opt["fetch"] != "" && (cmd != "status" || app.opt["current"] != "" || app.opt["json"] != "") {
		fail("--fetch requires interactive status across worktrees")
	}
	if app.opt["worktree"] != "" && cmd != "new" && cmd != "start" {
		fail("--worktree requires new or start")
	}
	if app.opt["dry-run"] != "" && cmd != "init" && cmd != "update" && cmd != "recover" {
		fail("--dry-run is only supported by init, update and recover")
	}
}

func (app *App) recoverProject() {
	check(documents.Recover(app.opt["dry-run"] != ""))
	if app.opt["json"] != "" {
		output(map[string]bool{"ok": true, "dry_run": app.opt["dry-run"] != ""})
	} else if app.opt["dry-run"] != "" {
		fmt.Println("Pending operation can be resumed with aif recover")
	} else {
		fmt.Println("Recovered pending operation")
	}
}

func (app *App) dispatch(cmd string, a []string) {
	app.loadRecords(cmd)
	if app.opt["routine"] != "" && !app.planning() {
		fail("--routine requires factoryVersion 0.0.3")
	}
	if cmd == "start" && app.opt["worktree"] != "" {
		app.startWorktree(a[1])
		return
	}
	switch cmd {
	case "stats":
		app.stats(a[1])
		return
	case "activity":
		app.activity(a[1], a[2])
		return
	case "branches", "status", "list", "context":
		app.query(cmd, a[1])
		return
	case "validate":
		app.audit()
	case "check":
		app.checkCommand()
	default:
		app.workflow(cmd, a[1], a[2], a[3])
		return
	}
	if app.opt["json"] != "" {
		output(map[string]any{"ok": true, "version": 1, "checks": app.report.Checks, "results": app.report.Results})
	} else if cmd != "check" {
		fmt.Println("OK")
	}
}

func (app *App) runProject(cmd string, a []string) {
	root, e := os.Getwd()
	check(e)
	defer os.Chdir(root)
	for !exists("aif/config.yaml") {
		if filepath.Dir(root) == root {
			fail("run aif init first")
		}
		root = filepath.Dir(root)
		check(os.Chdir(root))
	}
	if cmd == "check" && app.opt["event"] == "pre_commit" {
		staged, e := git(".", "diff", "--cached", "--name-only", "--no-renames", "-z")
		check(e)
		app.opt["staged"] = staged
		tmp, e := os.MkdirTemp("", "aif-index-")
		check(e)
		defer os.RemoveAll(tmp)
		defer os.Chdir(root)
		_, e = git(".", "checkout-index", "--all", "--prefix="+filepath.ToSlash(tmp)+"/")
		check(e)
		check(os.Chdir(tmp))
	}
	app.loadConfig()
	app.withProject(cmd, a, root)
}

func (app *App) withProject(cmd string, a []string, root string) {
	if cmd == "migrations" {
		app.migrations()
		return
	}
	if !(cmd == "decision" && a[1] == "list") && !contains([]string{"stats", "branches", "list", "status", "context", "validate", "check"}, cmd) {
		if e := os.Mkdir("aif/.lock", 0700); e != nil {
			fail("cannot lock project: %v", e)
		}
		defer os.Remove(filepath.Join(root, "aif/.lock"))
	}
	if cmd == "recover" {
		app.recoverProject()
		return
	}
	if exists(documents.Journal) {
		fail("interrupted workflow update; inspect aif/.pending.json and run aif recover --dry-run")
	}
	app.dispatch(cmd, a)
}

func (app *App) headersOnly(cmd string) bool {
	return cmd == "context" || cmd == "list" && app.opt["all-worktrees"] == "" || cmd == "status" && app.opt["current"] != ""
}

func (app *App) loadRecords(cmd string) {
	var e error
	headersOnly := app.headersOnly(cmd)
	app.docs, e = documents.Load(".", headersOnly)
	check(e)
	check(app.docs.Validate())
	if cmd != "approve" {
		check(app.docs.ValidateSupersession())
	}
	if app.planning() {
		check(app.docs.ValidateDecisionTypes())
	}
}

func (app *App) validateContext(a []string) {
	if len(a) > 2 || app.opt["rule"] != "" && (len(a) > 1 || app.opt["component"] != "") || app.opt["list"] != "" || app.opt["all"] != "" {
		fail("use context [ID] [--component NAME] or context --rule NAME")
	}
}

func validateADRArgs(args []string, by string) {
	if len(args) < 2 {
		fail("expected adr add ID NAME or adr supersede OLD --by NEW")
	}
	if args[1] == "supersede" && (len(args) != 3 || by == "") {
		fail("expected adr supersede OLD --by NEW")
	}
}

func (app *App) checkCommand() {
	if app.opt["event"] == "ci" {
		app.audit()
	}
	if app.opt["event"] == "" {
		app.manualChecks()
	} else {
		app.runChecks(config.Event(app.opt["event"]), app.opt["task"])
	}
}
