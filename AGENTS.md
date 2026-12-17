# AGENTS.md — plugin-box

Standalone plugin repo for the build-mode `charly box` subcommands (`subcommand:<word>:box`). The
plugin is a Go module at `candy/plugin-box/` (module path
`github.com/opencharly/plugin-box/candy/plugin-box`); the root `charly.yml` only declares
`discover: candy` so the repo is a project and its candy is scanned.

Canonical files:

- `candy/plugin-box/charly.yml` — the `plugin-box:` candy entity (`plugin:` block, `plan:` check);
  the nested `plugin.providers:` identities and the skill nodes.
- `candy/plugin-box/` — the Go source: `plugin.go`, `runrow.go`, `box.go`, `box_load.go`,
  `validate.go`, `reconcile.go`, `reconcile_plugins.go`, `cmd/serve/main.go`.
- `.github/workflows/tag-on-merge.yml` — the CalVer tag at every merge commit.
- `.agents/skills/<name>/SKILL.md` — the skills for the commands this plugin serves now (`new`,
  `load`, `reconcile`), authored HERE beside the handlers they document.
- `README.md` — user overview only; never agent guidance.

## Load these skills first (R0)

- `/charly-image:image` — the `charly box` command family, box definitions in `charly.yml`, and
  the box dependency graph. Load before changing a command.
- `/charly-internals:plugin` — the plugin authoring reference: the `plugin:` block, the unified
  Provider model, nested command parents. Load before touching the provider.
- `/charly-internals:git-workflow` — before any git/PR action.

## Build / validate / test

- `go build ./...` in `candy/plugin-box/` — compile the plugin module.
- `go test ./...` in `candy/plugin-box/` — the plugin's Go tests.
- `charly box validate` at the repo root — the structural check once the D-PLUG-6 closure host row
  is served; until then it refuses loudly with the pending-row diagnostic.
- The merge gate is the **org-wide** `charly/pr-validator` (required check `validate / validate`,
  defined in `opencharly/.github`); this repo has **no** per-repo candy gate.

## Modify this repo

- These are **nested command** providers (`subcommand:<word>:box`); keep the parent identity on
  the wire when adding a verb.
- The plugin serves `describe` through `sdk.Meta` and the streaming `run` row; the call header key
  selects the word.
- Delete retired provider-API code; do not reintroduce `InvokeProvider`/`HostBuild` or core
  reentry.
- `box validate` is the D-PLUG-6 plugin-closure report owned by core; it refuses loudly until the
  closure host row is signed (opencharly/opencharly#2133).

## Landing

- PR-only. Every change lands through a pull request; the org-required
  `charly/pr-validator` validates the diff and body and arms native auto-merge on PASS. Direct
  pushes to `main` are blocked.
- History is `git log`: one squash commit per PR, whose message is the PR title and body, at its
  CalVer tag.
- The authoritative rulebook is the umbrella `AGENTS.md` in `opencharly/opencharly` and
  `charly/AGENTS.md` in the charly repo. Do not restate its rules here.
