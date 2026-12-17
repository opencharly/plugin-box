# plugin-box

The `charly box` command plugin for OpenCharly — twelve nested subcommands under the shared `box`
command group.

`charly box` is a shared group whose subcommands have different owners: core's `BoxCmd` is the
attachment holder, `plugin-authoring` contributes the authoring words, and this plugin contributes
the twelve build-mode words. Each word is a `subcommand:<word>:box` capability on the released
method-table `pb.CharlyServer` (DESIGN §4.2, D-ROLE-6); the plugin answers `describe` and the one
streaming `run` row, and runs in the same way compiled into charly or served out-of-process.

## What it provides

| Capability | Surface |
|---|---|
| `subcommand:new:box` | `charly box new candy\|project\|box` — the scaffold engine |
| `subcommand:labels:box` | `charly box labels <ref>` — the image's OCI labels |
| `subcommand:load:box` | `charly box load <target> <image>` — stream an image into a running pod's nested store |
| `subcommand:reconcile:box` | `charly box reconcile` — align cross-repo `@github` pins and write each `plugin:` entry's release and digest |
| `subcommand:validate:box` | `charly box validate` — the D-PLUG-6 plugin-closure report |
| `subcommand:generate:box`, `subcommand:pull:box`, `subcommand:build:box`, `subcommand:inspect:box`, `subcommand:list:box`, `subcommand:merge:box`, `subcommand:feature:box` | declared box words whose handlers are not yet served; they refuse with a loud not-ported error |

`box validate` refuses with an explicit diagnostic while the D-PLUG-6 closure host row
(`DESIGN §4.6`, opencharly/opencharly#2133) is not yet signed and served; it never fabricates a
tree. The remaining box words land with their producer rows.

## How to use it

The commands are compiled in or served out-of-process by the host — no candy composition is
needed:

```bash
charly box new box my-app --base arch-image --candy my-svc
charly box labels my-app
charly box load my-target my-app
charly box reconcile
```

## Layout

- `candy/plugin-box/` — the plugin module: `plugin.go`, `runrow.go`, `box.go`, `box_load.go`,
  `validate.go`, `reconcile.go`, `reconcile_plugins.go`, `cmd/serve/main.go`.
- `candy/plugin-box/charly.yml` — the `plugin-box:` candy entity (`plugin:` block, `plan:` check).
- `charly.yml` — the root project manifest (`discover: candy`).
- `.github/workflows/tag-on-merge.yml` — the CalVer tag at every merge commit.

## Related

- Owning skill: `/charly-image:image` — the `charly box` command family, box definitions, and the
  box dependency graph.
- `/charly-build:new` · `/charly-build:load` · `/charly-build:reconcile` — the command skills
  served by this plugin.
- `/charly-internals:plugin` — the plugin/provider model.
- [`opencharly/charly`](https://github.com/opencharly/charly) — the charly CLI.
