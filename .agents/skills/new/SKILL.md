---
name: new
description: |-
  Scaffold new candies, boxes, and whole projects with template files — `charly box new {project, box, candy}`, creating projects/boxes/candies, scaffolding directories.
---

# new — scaffold a project, a candy or a box

## When to load

Before creating a charly project, a candy directory, or a box entry in a repository's `charly.yml`.

## Rules that never bend

1. **Three verbs, in decreasing scope.** `charly box new project <dir>` writes `charly.yml`, empty
   `box/` and `candy/` directories and a `.gitignore`; `charly box new candy <name>` writes
   `candy/<name>/charly.yml`; `charly box new box <name>` writes `box/<name>/charly.yml`.
2. **A box is a keyless node in its own file.** `box new box` writes `<name>: {description, from:
   <source>, require: [...]}` through `kit.AddBox`; the NAME is the node key and the box starts
   from the named source node (`--base`, e.g. `arch-image`).
3. **A box lists the candies it requires.** `--candy` is an optional comma-separated list written
   to the box's `require:` composition list.
4. **The default build vocabulary is embedded in the binary.** Declare
   `distro:`/`builder:`/`init:`/`resource:` only to extend or override it; a fresh project needs
   none.
5. **Names are lowercase-hyphenated** and must not conflict with existing node names.
6. **Packages are added by the candy verbs, not by hand.** `charly candy add-rpm <candy> <pkgs>`
   (and `add-deb` / `add-pac` / `add-aur`) creates the matching distro package section on demand.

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

3. Create the box that composes it:

   ```sh
   charly -C ~/my-project box new box my-app \
       --base arch-image \
       --candy my-svc
   ```

   Flags: `--base` (required — the source node the box starts from, e.g. `arch-image`),
   `--candy` (optional, comma-separated candies written to `require:`).

4. Validate and build:

   ```sh
   charly -C ~/my-project box validate
   charly -C ~/my-project box build my-app
   ```

   `charly box new candy <name>` writes relative to the working directory; override with
   `-C <dir>`, `--dir <dir>` or `CHARLY_PROJECT_DIR=<dir>`.

## When it goes wrong

| Symptom | Cause | The ONE action |
|---|---|---|
| `box new box` fails asking for `--base` | The box needs a source node to start from | Pass `--base <source-node>` |
| A candy named in `--candy` is not resolved | The list composes candies the project scans, and that one does not exist yet | Create it first with `box new candy <name>` |
| The new candy shows no packages | The stub carries only its name and version | `charly candy add-rpm <candy> <pkgs>` (or `add-deb` / `add-pac` / `add-aur`) |

## References

- `/charly-image:image` — the family overview, `charly.yml` composition and project-directory
  resolution.
- `/charly-image:layer` — the layer-authoring verb catalog the scaffold bootstraps, and the
  `charly candy` editing surface.
- `/charly-build:load` · `/charly-build:reconcile` — the other box commands served by this plugin.
