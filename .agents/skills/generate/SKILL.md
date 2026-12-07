---
name: generate
description: |-
  Containerfile generation from charly.yml and layers — `charly box generate`, .build/ contents, the task-verb emission pipeline. Use before any of those.
---

# generate — rendering Containerfiles with `charly box generate`

## When to load

Before you run `charly box generate`, read or debug a generated `.build/<box>/Containerfile`,
change how a candy's steps, packages, builders or init services are emitted, or edit a format,
builder or init template in the build vocabulary. This skill is `/charly-build:generate`; the
family overview is `/charly-image:image`, and authoring the steps themselves is
`/charly-image:layer`.

## Rules that never bend

1. **Generate renders and builds nothing.** It resolves the project, writes `.build/`, and starts
   no engine; `charly box build` runs the same resolve and then builds
   (`references/dispatch.md`).
2. **Steps render in authored order.** The only change to the order is that adjacent
   same-verb, same-user `mkdir`, `link` and `setcap` steps coalesce into one directive, and a
   missing parent directory of a `copy:`/`write:` gets one `mkdir` right before it
   (`references/pipeline.md`).
3. **An install that cannot be rendered fails generation.** A candy whose resolved packages have
   no template, a template error, an unresolvable plugin verb or builder, or an empty builder
   stage stops the run naming the candy; it never yields a Containerfile that silently lacks
   the step. A candy with no packages for this distro is not an error.
4. **Template functions come only from `buildkit.TemplateFuncs`.** Any other function in a
   format's `phases.install.container` fails at render time (`references/pipeline.md`).
5. **`.build/` is disposable.** Never edit a generated file; every one starts with
   `# <path> (generated -- do not edit)`, and the next generation rewrites it.
6. **Labels come last.** Every `ai.opencharly.*` `LABEL` is emitted at the end of the final
   stage, so a `check:` or label edit rebuilds only the label steps (`references/stages.md`).

## The procedure

1. Validate first: `charly box validate` (`/charly-build:validate`).
2. Generate every enabled box, or the boxes you name:

   ```sh
   charly box generate
   charly box generate my-app
   charly box generate --tag v1.2.3     # override the image tag
   ```

   Run from another directory with the GLOBAL `-C <dir>` / `--dir <dir>` placed BEFORE the
   verb (`charly -C <dir> box generate …`), or with `CHARLY_PROJECT_DIR=<dir>`; after the verb
   both flags are rejected.
3. Read what was written:

   | Path | Holds |
   |---|---|
   | `.build/<box>/Containerfile` | The rendered `RUN` / `COPY` / `ENV` / `LABEL` directives |
   | `.build/<box>/_inline/<candy>/<sha256>` | A `write:` step's content, content-addressed |
   | `.build/<box>/traefik-routes.yml` | Traefik dynamic config, for a box with `route:` candies |
   | `.build/<box>/<fragment_dir>/*.conf` | Init-system service fragments (`supervisor/`, `systemd/`) |
   | `.build/_layers/<name>` | Symlinks to remote candy directories |

   It worked when every named box has a fresh `Containerfile`; a box removed or renamed since
   the last run has no `.build/<box>/` left, because generation cleans stale ones first.
4. To trace a directive back to its step, find the candy's `# Layer: <name>` header and follow
   the emission order in `references/pipeline.md`; users, bootstrap, architecture variables and
   bootc rules are in `references/stages.md`.
5. Build when the output is right: `charly box build my-app` (`/charly-build:build`).

## When it goes wrong

| Symptom | Cause | The ONE action |
|---|---|---|
| Generation fails naming a candy, a format and a box | The candy's packages resolved, but the box's distro has no template for that format | Declare `build:` on the box with the format its base family uses (`references/pipeline.md`) |
| A render error names an unknown template function | The format template calls a function outside `buildkit.TemplateFuncs` | Use one from the map, or do the work in the emitted shell |
| A `download:` URL resolves with an empty architecture and 404s | `${BUILD_ARCH}` was expanded before it was set | Use `${BUILD_ARCH}` only in `download:`/`command:` steps, which export it first (`references/stages.md`) |
| `Unknown argument "config-manager" for command "dnf5"` | A URL repository on a base that strips `dnf5-plugins` | Declare the repository as an `rpm` `repos:` entry with `url:`, so the install phase prepends `dnf5-plugins` (`references/stages.md`) |
| A bootc build fails binding an empty `systemd-services` stage | An init fragment stage was emitted with no fragments | Report it with the Containerfile: the pre-scan must suppress that stage (`references/stages.md`) |
| A plugin verb step fails with an unresolved verb | The plugin candy is not composed or not connected | Compose the plugin candy into the project and re-run (`references/dispatch.md`) |
| An edit to `.build/<box>/Containerfile` disappeared | Generation rewrote the file | Change the candy or box in `charly.yml` instead |

## References

- `references/dispatch.md` — rule 1: how `charly box generate` reaches the renderer, build mode
  versus deploy mode, plugin verb steps and the builder leg, three-phase templates.
- `references/pipeline.md` — rules 2 to 4 and step 4: the per-candy emission order, the per-verb
  emitters, the shell probe, cache mounts.
- `references/stages.md` — rule 6 and step 4: `USER` emission, the bootstrap user, tag
  sections, `ARCH`, inline content, label placement, the bootc rules.
- `cold-read.md` — the skill's cold-reader tasks.
- Siblings: `/charly-build:build`, `/charly-build:inspect`, `/charly-build:list`,
  `/charly-build:merge`, `/charly-build:new`, `/charly-build:pull`, `/charly-build:validate`.
- Internals: `/charly-internals:generate-source` (the Go call graph),
  `/charly-internals:install-plan` (the deploy IR), `/charly-internals:plugin` (placement).
- `/charly-selkies:ffmpeg` — a candy whose RPM Fusion repositories are base URLs, which still
  triggers the `dnf5-plugins` prepend.
