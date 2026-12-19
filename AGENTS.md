# AGENTS.md — plugin-box

Standalone plugin repo for the build-mode `charly box` command (`subcommand:box`). The
plugin is a Go module at `candy/plugin-box/` (module path
`github.com/opencharly/plugin-box/candy/plugin-box`); the root `charly.yml` only declares
`discover: candy` so the repo is a project and its candy is scanned.

Canonical files:

- `candy/plugin-box/charly.yml` — the `plugin-box:` candy entity (`plugin:` block, `plan:` check);
  the nested `plugin.providers:` identities and the skill nodes.
- `candy/plugin-box/` — the Go source: `plugin.go`, `runrow.go`, `box.go`, `box_load.go`,
  `validate.go`, `reconcile.go`, `reconcile_plugins.go`, `cmd/serve/main.go`.
- `.github/workflows/tag-on-merge.yml` — the CalVer tag at every merge commit.
- `.agents/skills/<name>/SKILL.md` — the skills for the served commands that carry one (`new`,
  `load`, `reconcile`; `labels` has none), authored HERE beside the handlers they document.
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
- `charly box validate` at the repo root — the plugin-closure report core answers through the host
  `closure` method (D-PLUG-6); a failing exit means a project-declared plugin nothing uses.
- The merge gate is the **org-wide** `charly/pr-validator` (required check `validate / validate`,
  defined in `opencharly/.github`); this repo has **no** per-repo candy gate.

## Modify this repo

- The plugin serves ONE word, `box` (D-PLUG-1); a new box subcommand is a case of `dispatchBoxCommand` in `candy/plugin-box/box.go`
  and part of the `box` grammar of DESIGN §22, never a second capability.
- The plugin serves `describe` through `sdk.Meta` and the streaming `run` row; the first `config.args`
  element selects the subcommand.
- The plugin reaches core only through the host service (`hostClient`); it has no provider-API
  entry points such as `InvokeProvider`/`HostBuild` and no core reentry.
- `box validate` formats the D-PLUG-6 plugin-closure report core computes; it holds no closure logic
  of its own and reaches it only through `Executor.Closure`.

## Landing

- PR-only. Every change lands through a pull request; the org-required
  `charly/pr-validator` validates the diff and body and arms native auto-merge on PASS. Direct
  pushes to `main` are blocked.
- History is `git log`: one squash commit per PR, whose message is the PR title and body, at its
  CalVer tag.
- The authoritative rulebook is the umbrella `AGENTS.md` in `opencharly/opencharly` and
  `charly/AGENTS.md` in the charly repo. Do not restate its rules here.
