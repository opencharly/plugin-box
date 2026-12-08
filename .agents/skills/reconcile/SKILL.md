---
name: reconcile
description: |-
  When @github layer/namespace pins drift across repos and the resolver emits 'referenced at multiple versions' warnings — `charly box reconcile` aligns every pin of a repo to one version.
---

# reconcile — align cross-repo `@github` version pins

## When to load

Before a resolve warns that a layer is referenced at multiple versions, when aligning a
consumer's pins to a freshly-tagged producer, or whenever the project's `@github` pins must be
consistent for a zero-warnings generate or R10. This skill is `/charly-build:reconcile`; the
family overview is `/charly-image:image`.

## Rules that never bend

1. **The resolver compares each layer's PER-ENTITY `version:` (read after fetch), not the repo git
   tag.** The git `:vTAG` is only the fetch coordinate, so re-tagging an UNCHANGED layer warns
   nothing.
2. **A layer that resolves to two versions warns once and uses the newest.** `charly box
   reconcile` removes the warning by rewriting EVERY pin of that repo to one target tag, so every
   reference fetches one commit per repo.
3. **The default target is the newest version ALREADY referenced** — offline, converging, and
   idempotent: after one run every pin holds it, so a second run rewrites nothing.
4. **`--remote` is a different operation.** Its target is the remote's newest tag at the moment of
   the call, so it is idempotent only against a remote that has not moved. Use the plain verb (or
   `--dry-run`) to ANSWER "are the pins aligned?"; never reach for `--remote` to check.
5. **`--remote` invalidates evidence gathered before it ran.** A bed transcript, build log or
   `charly check` run describes the tree at the tags the pins held when it was produced. Run
   `--remote` deliberately at ONE point — after the producer is landed and tagged, before the
   consumer's authoritative R10 — and produce the R10 against the pins it names.
6. **One project per invocation** (cwd; honor the top-level `-C` / `--dir` / `CHARLY_PROJECT_DIR`).
   A multi-repo tree is reconciled per repo, or per submodule with `-C <submodule>`.
7. **Edits are comment-preserving** (the YAML node API). Unpinned refs and single-version repos
   are left untouched.

## The procedure

1. Ask whether the pins are aligned, changing nothing:

   ```sh
   charly box reconcile --dry-run
   ```

2. Align to the newest version already referenced (no network):

   ```sh
   charly box reconcile
   ```

3. Reconcile a submodule's own pins:

   ```sh
   charly -C box/cachyos box reconcile
   ```

4. Adopt a producer's newest tag deliberately — after its land and tag, and only there:

   ```sh
   charly box reconcile --remote
   ```

   Then produce the consumer's R10 against the pins it wrote; a proof gathered at an older tag no
   longer covers the tree.

## When it goes wrong

| Symptom | Cause | The ONE action |
|---|---|---|
| A "referenced at multiple versions" warning survives a reconcile | The warning is about a layer's own `version:`, not the git tag | Give that layer one authored `version:` in its source repo; a re-tag does not change it |
| `--remote` rewrote pins that were already aligned | Its target is whatever is newest on the remote now | Re-run the gate against the new pins, or restore the tags the proofs cover |
| A pin was not rewritten | It is unpinned, or its repo is already at a single version | Declare the version; a single version needs no rewrite |
| A submodule's pins are stale but the root reconcile moves nothing | One project per invocation | Run it with `-C <submodule>` |

## References

- `/charly-internals:go` — the remote-layer resolver this aligns to (the warn-and-newest-wins
  behaviour).
- `/charly-build:validate` — surfaces the multi-version warning reconcile clears.
- `/charly-internals:git-workflow` — the producer → consumer landing order that calls reconcile
  after the producer's tag.
- `/charly-image:image` — `import:` / namespace authoring and project-directory resolution.
- Siblings: `/charly-build:build`, `/charly-build:generate`, `/charly-build:migrate`.
