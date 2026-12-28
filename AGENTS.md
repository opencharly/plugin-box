# plugin-box — agent rules

> The org rulebook is the umbrella [`AGENTS.md`](https://github.com/opencharly/opencharly/blob/main/AGENTS.md)
> (opencharly/opencharly). It governs this repo. This file adds the rules only this repo has; read
> the org rulebook first. The D-numbers are rows of the umbrella's
> [`DESIGN.md`](https://github.com/opencharly/opencharly/blob/main/DESIGN.md).

## C0 for this repo

- `/charly-internals:plugin` — before any change to the command or its manifest.
- `/charly-internals:go` — before any change to Go code or to `schema/box.cue`.
- `/charly-image:image` — before a subcommand is added or changed.

## A subcommand uses the call, never the process

*Enforces: C3 (D-PROTO-10, D-PROTO-16).* **When:** you write or change a subcommand. **Do:** print to the
call's `Stdout` and `Stderr`, take the project's root from the call's `project()` in `box.go`, and resolve a
path the user typed against the call's `Directory`: where the command was typed, or what `-C` names. Built into charly, the plugin shares its output with
every other call of the process; fetched, it runs in a process whose working directory is not the user's.
**Done when:** its test in `server_test.go` starts the plugin as core does and passes. *Detail:*
`/charly-internals:plugin`.

## `validate` prints what core computes

*Enforces: C4 (D-PLUG-6).* **When:** you want `charly box validate` to find one more mistake. **Do:** put
the check where DESIGN places the rule: in core, or in the plugin that serves the kind or verb concerned.
This command prints the closure core computes. It fails for one reason of its own: the project declares a
plugin that core marks as unused, and that plugin serves no command. **Done when:** `validate.go` reads nothing but the reply of core's
`closure` method. *Detail:* `/charly-internals:design`.

## A subcommand is a field of `grammar`

*Enforces: C4 (D-PLUG-1, D-CLI-4).* **When:** you add a subcommand. **Do:** add its field to `grammar` in
`box.go`, embed `output` in its type so that `--format json` works, write its skill below
`.agents/skills/` and give the skill its node in `charly.yml`, and name the subcommand in `README.md`; the plugin keeps its one key, `subcommand:box`. Help, and the error for a word that is
not served, come from `grammar`. **Done when:** `TestDescribeNamesTheOneCommand` passes unchanged and
`TestEachSubcommandPrintsJSON` has a case for it. *Detail:* `/charly-internals:plugin`.

## A subcommand asks core

*Enforces: C4, C5 (D-CORE-4, D-CORE-5, D-PROTO-13).* **When:** a subcommand needs something about the
project, a repository or an image. **Do:** ask core through a host method; when there is none, DESIGN gets
it first (C3), and the subcommand is written after that. Started as a process of its own, the plugin has no
`PATH` and no credentials of the user, so a program it starts by name works built in and fails fetched.
**Done when:** no Go file outside the tests imports `os/exec`. *Detail:* `/charly-internals:design`.

## `reconcile` changes a tag and nothing beside it

*Enforces: C3 (D-REF-5, D-PROTO-17, D-PROTO-18).* **When:** you change what `charly box reconcile` moves or
refuses. **Do:** take the places from core's `document` store and the release from its `release` store, find
every error before the first byte is written, and overwrite the tag where it stands. The command never
looks for a reference in a file: a description may name one too. **Done when:**
`TestReconcileMovesEachOlderCalVerTag` and `TestReconcileRefusesAndWritesNothing` pass, the second with a
case for a new error. *Detail:* `/charly-internals:design`.

## The gate

Before a push, run the commands of every class the change has, in this repository's root.

| Change class | Command |
|---|---|
| Go code or the schema | `go vet ./...`, `golangci-lint run ./...`, `go test -race ./...` |
| A `charly.yml` | `charly box validate` |

## Where things are documented

- `README.md` — what the command does.
- `.agents/skills/` — how each subcommand is used: `build`, `new`, `reconcile` and `validate`.
