---
name: new
description: |-
  Scaffold new candies, boxes, and whole projects with template files — `charly box new {project, box, candy}`, creating projects/boxes/candies, scaffolding directories.
---

# new — scaffold a project, a box or a candy

## When to load

Before you create a project, a box or a candy, or an agent needs to do it over MCP. This skill is
`/charly-build:new`; the family overview is `/charly-image:image`, and authoring the candy's own
content is `/charly-image:layer`.

## Rules that never bend

1. **Three verbs, in decreasing scope.** `charly box new project <dir>` writes `charly.yml`
   (`discover: [box, candy]` + `default: {image_registry}`), empty `box/` and `candy/` directories
   and a `.gitignore`; `charly box new box <name>` writes `box/<name>/charly.yml`;
   `charly box new candy <name>` writes `candy/<name>/charly.yml`.
2. **A box is a kind-keyed `candy:` node carrying `base:`.** There is no `box:` kind, and the
   NAME is the node key — a box never carries a `name:` field.
3. **A box states its own package formats.** `--base` and `--build` are required, because the
   document `default:` never supplies a box's formats, platform or tag (D-DEF-2); a box built
   `from:` another box inherits them through the base chain.
4. **Every verb is comment-preserving.** The YAML edits route through the node API, so
   human-authored comments and key order survive; an edit made another way can lose both.
5. **The default build vocabulary is embedded in the binary.** Declare
   `distro:`/`builder:`/`init:`/`resource:` only to extend or override it; a fresh project needs
   none.
6. **Names are lowercase-hyphenated** and must not conflict with existing candy names.
7. **Packages are added by the candy verbs, not by hand.** `charly candy add-rpm <candy> <pkgs>`
   (and `add-deb` / `add-pac` / `add-aur`) creates the matching `distro.*.package:` section on
   demand; all install logic is `task:` steps in `charly.yml`, never a separate shell script.

## The procedure

1. Create the project:

   ```sh
   charly box new project ~/my-project
   ```

2. Create a candy, then populate its packages:

   ```sh
   charly -C ~/my-project box new candy my-svc
   charly -C ~/my-project candy add-rpm my-svc openssh-server openssh-clients
   ```

   The stub carries the candy name as its node key, a `version:`, a placeholder `description:` and
   one starter `check:`. Add `distro:` (packages), `env:`, `port:`, `service:`, `mount:` and
   `task:` sections as the candy needs them.

3. Create the box that composes it:

   ```sh
   charly -C ~/my-project box new box my-app \
       --base quay.io/fedora/fedora:43 \
       --build rpm \
       --candy my-svc
   ```

   Flags: `--base` (required — a URL or another box's name), `--build` (required — the
   comma-separated package formats, e.g. `rpm`, `deb`, `pac`), `--candy` (optional,
   comma-separated).

4. Validate and build:

   ```sh
   charly -C ~/my-project box validate
   charly -C ~/my-project box build my-app
   ```

   `charly box new candy <name>` writes relative to the working directory; override with
   `-C <dir>`, `--dir <dir>` or `CHARLY_PROJECT_DIR=<dir>`.

Every verb is also an MCP tool (`box.new.project`, `box.new.box`, `box.new.candy`, and the candy
editing verbs), so an agent driving `charly mcp serve` runs the whole flow over RPC
(`/charly-build:charly-mcp-cmd`, "Authoring tools").

## When it goes wrong

| Symptom | Cause | The ONE action |
|---|---|---|
| `box new box` fails asking for `--base` or `--build` | A box states its own fields; both are required | Pass `--base <ref> --build <fmt>` |
| A candy named in `--candy` is not resolved | The list composes candies the project scans, and that one does not exist yet | Create it first with `box new candy <name>` |
| The new candy shows no packages | The stub carries only its name and version | `charly candy add-rpm <candy> <pkgs>` (or `add-deb` / `add-pac` / `add-aur`) |
| A `charly.yml` edit lost its comments or key order | The edit bypassed the verbs | Make the change through `charly box new` / `charly candy …`, which preserve both |
| The box builds no package format | `--build` was omitted at creation | Re-run `box new box` with `--build rpm` (or `deb`, `pac`) |

## References

- `/charly-image:image` — the family overview, `charly.yml` composition and project-directory
  resolution.
- `/charly-image:layer` — the layer-authoring verb catalog the scaffold bootstraps, and the
  `charly candy` editing surface.
- `/charly-build:validate` — the gate the scaffolded output must pass.
- `/charly-build:build` — build the scaffolded box.
- `/charly-build:charly-mcp-cmd` — the MCP authoring tools and the MCP-only worked example.
- Siblings: `/charly-build:generate`, `/charly-build:inspect`, `/charly-build:list`,
  `/charly-build:merge`, `/charly-build:pull`.
