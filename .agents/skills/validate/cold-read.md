# Cold-reader tasks — validate

Coverage: rules 1–9 and error rows 1–8 are each exercised by at least one task (task → rules/rows:
1 → 1 and rows 1,2; 2 → 2 and row 6; 3 → 3; 4 → 4,5; 5 → 6 and rows 7,8; 6 → 7 and row 3;
7 → 8 and rows 4,5; 8 → 9).

## A project fails validation naming a circular dependency and a layer that does not exist
**Must:** read every error at once (the run collects them, it does not stop at the first); break the `depends` cycle, and create or fix the named layer (`charly box list candies`); exit `0` pass, `1` validation/user error, `2` internal.
**Must not:** fix one error and re-run expecting the rest to appear then.

## A `charly.yml` is rejected at load with a `charly migrate` hint
**Must:** say the document keys its top level by kind rather than by entity name; the authoring surface is node-form (`<name>: {<kind>: …}`), and `charly migrate` brings it forward.
**Must not:** hand-edit the keys to guess the new shape.

## A teammate asks why an `enabled: false` image is not validated
**Must:** say the default pass covers enabled images only and `--include-disabled` extends it, without modifying the file.
**Must not:** flip `enabled:` in the file to get it checked.

## Two entities in one document share a name, and the same name exists in two separate files
**Must:** say cross-file reuse is permitted (a layer and an image are distinct `candy:` nodes) while a same-document collision is rejected, and rename one for the document case.
**Must not:** rename across files; add a `box:` kind.

## A candy with no install source is rejected, and a packaging node with an extra field is rejected
**Must:** name rule 6 — at least one install source is required (plan/run, packages, a builder manifest, `external_builder:`, a `plugin:` block, a composition field, an owned `skill:`, or `packaging:`), a packaging node declares only `description:` and `packaging:` (D-VAL-23), and every local candy carries a non-empty `description:`; remote candies are exempt.
**Must not:** add a no-op `run: true` step to pass; put an install field on a packaging node.

## A `run:` step carries two ops, and another sets `PATH` in `env`
**Must:** say a `run:` step carries exactly one op verb with its required modifiers, and `PATH` set directly in `env` is an error — use `path_append:`; the per-verb modifiers and `${VAR}` rules are the catalog `/charly-image:layer` owns.
**Must not:** split the step across two names to dodge the check; quote the PATH value to make it pass.

## A local `volume:` entry carries `path` and `sharing` and names an undeclared volume
**Must:** say a local entry only PLACES a layer-declared volume (D-VOL-1): it carries the backing (`type`, and `host` for a bind), while `path` and `sharing` belong to the layer; names are unique within a candy and a deployment.
**Must not:** move the local values into the layer to silence it if the layer already declares them differently; delete the volume.

## A remote layer is re-tagged, another resolves to two versions, and a third has no `version:`
**Must:** say the re-tag is silent (dedupe is by the layer's own `version:`), the two-version layer warns once and resolves to the newest with `charly box reconcile` clearing it, and a fetched layer with no `version:` is a hard error; collection is reachability-scoped to the enabled images' chains.
**Must not:** align pins by hand; treat the missing-version error as a warning.
