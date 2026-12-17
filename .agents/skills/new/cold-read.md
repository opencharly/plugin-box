# Cold-reader tasks — new

Coverage: rules 1–6 and error rows 1–3 are each exercised by at least one task (task → rules/rows:
1 → 1; 2 → 1,2,3 and row 2; 3 → 3 and row 1; 4 → 6 and row 3; 5 → 4 and row 2; 6 → 5).

## Starting a brand-new charly project from nothing
**Must:** run `charly box new project <dir>`; it writes `charly.yml` with `box/`, `candy/` and `.gitignore`; the default distro/builder/init/resource vocabulary is embedded.
**Must not:** copy a vocabulary file into the project or hand-write the starter `charly.yml`.

## Wiring a box to two candies, one of which does not exist yet
**Must:** create the missing candy first with `box new candy <name>`, then `box new box <name> --base <source-node> --candy a,b`; the box file `box/<name>/charly.yml` is a keyless node `<name>: {description, from: <source-node>, require: [...]}`.
**Must not:** add a `name:` field to the box or reference an uncreated candy and expect it to resolve.

## Adding a candy to an existing box
**Must:** pass the candy in `--candy` (comma-separated) to `box new box`, written to the box's `require:` list.
**Must not:** expect `default:` to supply a box's `from:` or `require:`.

## A teammate wants to add packages to a new candy without editing YAML
**Must:** run `charly candy add-rpm <candy> <pkgs>` (or `add-deb` / `add-pac` / `add-aur`), which creates the matching package section.
**Must not:** write a separate shell script for install logic.

## A candy name is rejected, or a new name is debated
**Must:** use lowercase-hyphenated names that do not conflict with existing node names.
**Must not:** use dots, uppercase or a name an existing node already holds.

## `charly box new box` fails asking for `--base`
**Must:** pass `--base <source-node>` naming the source node the box starts from (e.g. `arch-image`).
**Must not:** pass a raw image URL as `--base`; it names a source node.

## Someone asks whether a fresh project must declare its build vocabulary
**Must:** say no — the default distro/builder/init/resource vocabulary is embedded in the binary; declare those sections only to extend or override it.
**Must not:** require a vocabulary section for a fresh project to build.
