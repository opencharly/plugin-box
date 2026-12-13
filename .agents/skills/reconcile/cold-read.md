# Cold-reader tasks — reconcile

Coverage: rules 1–8 and error rows 1–5 are each exercised by at least one task (task → rules/rows:
1 → 2; 2 → 1 and row 1; 3 → 4; 4 → 3; 5 → 3,5 and row 2; 6 → 6 and row 4; 7 → 7 and row 3;
8 → 5; 9 → 8; 10 → row 5).

## A generate warns that a layer is referenced at multiple versions
**Must:** run `charly box reconcile` (the newest version already referenced is the target, idempotent), then regenerate; every pin of that repo then fetches one commit.
**Must not:** edit one pin by hand; run `--remote` to make the warning go away.

## A repo is re-tagged with the same layer, and no warning appears
**Must:** explain that the resolver compares each layer's own `version:` read after fetch, not the git tag; the `:vTAG` is only the fetch coordinate.
**Must not:** expect a warning from a re-tag; change the tag to force one.

## Someone asks whether the pins are aligned and runs `--remote` to find out
**Must:** stop them: `--remote` targets whatever is newest on the remote at call time; the question is answered by plain `charly box reconcile` or `--dry-run`.
**Must not:** use `--remote` as an alignment check.

## The pins of a project without `plugin:` entries must be aligned with no network
**Must:** run `charly box reconcile`; it reads only the versions the tree already references and converges.
**Must not:** wait for a remote; hand-edit tags.

## Adopting the producer's newest tag after its land and tag
**Must:** run `charly box reconcile --remote` at that one point (after the producer's land and tag, before the consumer's authoritative R10), then produce the R10 against the pins it wrote; note that a proof gathered at an older tag does not cover the tree.
**Must not:** ship the new pins on an older proof; run `--remote` again "to be safe".

## A submodule's pins are stale and the root reconcile moves nothing
**Must:** run `charly box reconcile` with `-C <submodule>`; one project per invocation.
**Must not:** edit the submodule's `charly.yml` by hand.

## A pin is left untouched by reconcile
**Must:** say it is unpinned or its repo is at a single version, so no rewrite is needed; declare the version if it should be pinned.
**Must not:** invent a tag for it.

## After a `--remote` run, a bed transcript from earlier is quoted as proof
**Must:** say the transcript describes the tree at the older tags; re-run the gate against the new pins, or restore the tags the transcript covers.
**Must not:** treat the older transcript as covering the new pins.

## A plugin must be declared, and its release and digest are unknown
**Must:** write the `plugin:` entry with its `repo:` only, then run `charly box reconcile`, which writes `release` and `digest`.
**Must not:** write a release or a digest by hand.

## Reconcile refuses an entry because the repository is overridden
**Must:** unset `CHARLY_REPO_OVERRIDE` for that repository and re-run: the digest names the release, not a working tree.
**Must not:** copy a digest of the local tree into the entry.
