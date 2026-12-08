# Cold-reader tasks — new

Coverage: rules 1–7 and error rows 1–5 are each exercised by at least one task (task → rules/rows:
1 → 1,5; 2 → 1,2,3 and row 2; 3 → 3 and row 5; 4 → 7 and row 3; 5 → 4 and row 4; 6 → 6;
7 → 5; 8 → row 1).

## Starting a brand-new charly project from nothing
**Must:** run `charly box new project <dir>`; it writes `charly.yml` (`discover: [box, candy]` + `default: {image_registry}`), empty `box/` and `candy/`, and a `.gitignore`; the default distro/builder/init/resource vocabulary is embedded, so nothing has to be declared.
**Must not:** copy a vocabulary file into the project; hand-write the `charly.yml`.

## Wiring a box to two candies, one of which does not exist yet
**Must:** create the missing candy first with `box new candy <name>`, then `box new box <name> --base <ref> --build <fmt> --candy a,b`; the box is a kind-keyed `candy:` node with `base:`, and its name is the node key.
**Must not:** add a `name:` field to the box; reference an uncreated candy and expect resolution.

## A box must build both rpm and deb packages
**Must:** pass `--build rpm,deb` at creation (and re-run with `--build` if it was omitted); the document `default:` never supplies a box's formats, platform or tag (D-DEF-2).
**Must not:** add a `build:` to the document `default:` expecting boxes to inherit it; edit the box's `build:` by hand if the verb can set it.

## A teammate wants to add packages to a new candy without editing YAML
**Must:** run `charly candy add-rpm <candy> <pkgs>` (or `add-deb` / `add-pac` / `add-aur`), which creates the matching `distro.*.package:` section; install logic stays `task:` steps in `charly.yml`.
**Must not:** write a separate shell script for install logic; hand-edit the `distro:` map.

## Adding a candy to an existing box must not lose the comments in its `charly.yml`
**Must:** make the change through `charly box new` / `charly candy …`; the verbs edit through the YAML node API, so comments and key order survive.
**Must not:** rewrite the file with a value-based editor or a plain script.

## A candy name is rejected, or a new name is debated
**Must:** use lowercase-hyphenated names that do not conflict with existing candies.
**Must not:** use dots, uppercase or a name an existing candy already holds.

## Someone asks whether a fresh project must declare its build vocabulary
**Must:** say no — the default distro/builder/init/resource vocabulary is embedded in the binary; declare those sections only to extend or override it.
**Must not:** require a vocabulary section for a fresh project to build.

## `charly box new box` fails asking for `--base` or `--build`
**Must:** pass both: `--base <ref>` and `--build <fmt>` (the box states its own fields).
**Must not:** rely on the document `default:` to fill either.
