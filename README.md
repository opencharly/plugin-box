# plugin-box

The `charly box` command plugin for OpenCharly — the one word `box` and its subcommands.

`charly box` is served by this plugin as the `subcommand:box` capability on the released
method-table `pb.CharlyServer` (DESIGN §4.2, D-PLUG-1); the plugin answers `describe` and the one
streaming `run` row, and runs in the same way compiled into charly or served out-of-process. The
first `config.args` element names the subcommand.

## What it provides

| Subcommand | Surface |
|---|---|
| `new` | `charly box new candy\|project\|box` — the scaffold engine |
| `labels` | `charly box labels <ref>` — the image's OCI labels |
| `load` | `charly box load <target> <image>` — stream an image into a running pod's nested store |
| `reconcile` | `charly box reconcile` — align cross-repo `@github` pins and write each `plugin:` entry's release and digest |
| `validate` | `charly box validate` — the D-PLUG-6 plugin-closure report |
| `build`, `pull`, `push`, `inspect`, `list`, `merge`, `set`, `add-candy`, `rm-candy`, `write`, `cat` | the remaining DESIGN §22 subcommands; each refuses with an error saying the subcommand is not ported and naming its tracker; an unknown word is refused as unknown |

`box validate` asks core for the plugin closure of the project through the host `closure` method
(DESIGN §4.6, D-PLUG-6) and prints it: one block per plugin with its repository and release (or its
repository override), how it runs, whether the project uses it, the registry keys it provides and
every declaring path. A plugin the project's own `plugin:` list declares and nothing uses is an
error. The command computes nothing: with no host service attached it fails naming the method.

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
