---
name: validate
description: |-
  `charly box validate`, validation rules, common validation errors, checking charly.yml and layer definitions.
---

# validate — check charly.yml and every layer definition

## When to load

Before any build or generate, after editing `charly.yml` or a candy, or when a load or build
reports a structural error. This skill is `/charly-build:validate`; the family overview is
`/charly-image:image`, the step and field catalog it enforces is `/charly-image:layer`, and the
schema's single source is `/charly-internals:go`.

## Rules that never bend

1. **Validation collects every error at once** rather than failing on the first. Exit codes: `0`
   passed, `1` a validation or user error, `2` an internal error.
2. **The schema is CUE-single-source.** The `@go()`-annotated `spec/schema/*.cue` defs are the sole
   source for both the Go params and the load-time validation, so a validated field changes in CUE
   and is regenerated (`charly task cue-gen`); the authoring surface is node-form only
   (`<name>: {<kind>: …}`), and a document that keys its top level by kind rather than by entity
   name is rejected at load with a `charly migrate` hint.
3. **Enabled images only, unless asked.** The default pass covers enabled images;
   `--include-disabled` extends it to `enabled: false` images without modifying the file.
4. **There is no `box:` kind.** Images and layers are both `candy:` nodes (an image carries
   `base:`/`from:`, a layer carries neither).
5. **Cross-file name reuse is permitted; a same-document collision is rejected.** A layer
   `candy/<name>/charly.yml` and an image `box/<name>/charly.yml` are distinct; two entities of one
   document may not share a name.
6. **A layer must carry at least one install source**: a non-empty `plan:` with `run:` steps, an
   `rpm:`/`deb:`/`pac:`/`aur:` package section, an auto-detected builder manifest
   (`pixi.toml`/`pyproject.toml`/`environment.yml`/`package.json`/`Cargo.toml`), an
   `external_builder:`, a `plugin:` block, a `candy:` composition field, an owned `skill:` node, or
   a `packaging:` section. A **packaging node declares only `description:` and `packaging:`**
   (D-VAL-23). Every local candy carries a non-empty `description:`; its `check:` steps are
   optional (D-VAL-1); a fetched remote candy is exempt from the local rules.
7. **A `run:` step carries exactly one op verb** (`cmd`/`mkdir`/`copy`/`write`/`link`/`download`/
   `setcap`/`build`/`config`) with its required modifiers, and paths, `mode:`, `run_as:`, `var:`
   keys and `${VAR}` references follow the catalog `/charly-image:layer` owns. Setting `PATH`
   directly in `env` is an error (use `path_append:`).
8. **A local `volume:` entry only PLACES a layer-declared volume** (D-VOL-1): its `name` must
   match the declaration and it carries only the backing (`type`, and `host` for a bind); `path`
   and `sharing` belong to the layer, and a local one is a closed-schema error; names are unique
   within a candy and within a deployment.
9. **Remote layers dedupe by their own `version:`, not the git tag.** A re-tag of an unchanged
   layer is silent; two per-entity versions warn once and resolve to the newest
   (`charly box reconcile` aligns the pins); a fetched layer with no `version:` is a hard error.
   Collection is reachability-scoped to the enabled images' `base:`/`builder:` chains.

## The procedure

1. Validate the project, then build:

   ```sh
   charly box validate
   charly box validate --include-disabled
   ```

2. Debug what a failure names, without changing anything:

   ```sh
   charly box validate 2>&1        # every error at once
   charly box inspect <image>      # the resolved configuration
   charly box list candies         # whether the layer exists at all
   ```

   The project is resolved from the working directory; override with `-C <dir>`, `--dir <dir>` or
   `CHARLY_PROJECT_DIR=<dir>`.

## When it goes wrong

| Symptom | Cause | The ONE action |
|---|---|---|
| `circular dependency` | `depends` fields form a cycle | Break the cycle in the named layers |
| `layer X not found` | A `depends` entry or image names a layer that does not exist | Create the layer or fix the name (`charly box list candies`) |
| `PATH must not be set directly` | `env: {PATH: …}` | Use `path_append:` |
| `duplicate volume name` | Two mounts in one candy share a name | Rename one |
| An undeclared volume in a local `volume:` entry, or a local `path`/`sharing` | The local entry places a layer volume and carries only the backing (D-VOL-1) | Declare the volume (with its path and sharing) in the layer, and keep the local entry to `type`/`host` |
| A document rejected at load with a `charly migrate` hint | The document keys its top level by kind rather than by entity name | Run `charly migrate` (`/charly-build:migrate`) |
| A packaging node is rejected for a field beside `description:`/`packaging:` | A packaging node installs nothing (D-VAL-23) | Remove the extra field; a packaging node holds package metadata only |
| A local candy is rejected for an empty description | Every local candy states a non-empty `description:` | Write one (see `/charly-image:layer`) |

## References

- `/charly-image:layer` — the canonical `run:`/`check:` verb catalog, `var:` substitution and
  field semantics this validator enforces.
- `/charly-internals:go` — the CUE-single-source recipe (`spec/schema/*.cue` → `charly task
  cue-gen`).
- `/charly-build:reconcile` — clears a remote-layer multi-version warning.
- `/charly-build:migrate` — brings a document to the current schema.
- `/charly-check:check` — the `check:` entry schema the validator applies.
- Siblings: `/charly-build:build`, `/charly-build:generate`, `/charly-build:inspect`,
  `/charly-build:list`.
