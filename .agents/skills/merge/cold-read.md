# Cold-reader tasks — merge

Coverage: rules 1–8 and error rows 1–5 are each exercised by at least one task (task → rules/rows:
1 → 1,3,6; 2 → 4 and row 2; 3 → 2 and row 4; 4 → 5,7 and row 1; 5 → 3,5 and row 3;
6 → 1,6; 7 → 8 and row 5).

## An image has too many layers and someone wants to reduce them, without risking the image
**Must:** preview first with `charly box merge <image> --dry-run`, then `charly box merge <image>`; consecutive layers under the threshold (default 128 MB, `--max-mb N`) are grouped, deduplicated last-writer-wins, and the image is rebuilt; the run is idempotent.
**Must not:** merge without a preview when the image is one you cannot rebuild; expect a second run to change anything.

## A teammate asks which images `charly box merge --all` will touch
**Must:** only the images whose `candy:` node declares `merge.auto: true`.
**Must not:** say it merges every image in the project.

## A merged layer fails to unpack with `EEXIST`
**Must:** name a file and its own whiteout ending up in one merged layer, and state the rules the merge applies — a regular `.wh.<name>` suppresses the earlier file, an opaque `.wh..wh..opq` suppresses the whole directory under it, and a re-created file supersedes its whiteout; report the image tag and keep the archive.
**Must not:** delete the whiteout by hand; retry the merge hoping for a different result.

## After a build of a multi-stage RPM image, `podman load` fails with `file exists`
**Must:** treat the working explanation as a podman-side overlay-unpack quirk on specific layer patterns where the merge is non-fatal: the build returns 0, the image is tagged and runs unmerged with more layers; keep the archive with `CHARLY_MERGE_KEEP_TMP=1` to inspect it.
**Must not:** treat the build as a failure; rebuild in a loop; delete the unmerged image.

## A built image still has many layers, and no error is shown
**Must:** say the inline merge fails and prints a non-fatal warning, so the build keeps the unmerged image; read the warning and keep the archive if diagnosing.
**Must not:** claim the build silently skipped merging.

## Someone wants to merge only the large layers
**Must:** point out that the threshold selects candidates — layers BELOW `--max-mb` are merged with their neighbours — so raising it includes more layers; use `--dry-run` to see the plan.
**Must not:** describe `--max-mb` as a maximum merged-layer size.

## The command reports another project's images
**Must:** name the working directory as the resolver and re-run with `-C <dir>`, `--dir <dir>` or `CHARLY_PROJECT_DIR=<dir>`.
**Must not:** edit a file in place to compensate.
