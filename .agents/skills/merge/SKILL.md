---
name: merge
description: |-
  Post-build layer optimization via merging consecutive small layers — `charly box merge`, image layer reduction, merge configuration.
---

# merge — reduce an image's layer count

## When to load

Before you merge an image's layers, change the threshold or opt a box in to `--all`, or diagnose a
merge that did not happen. This skill is `/charly-build:merge`; the family overview is
`/charly-image:image`.

## Rules that never bend

1. **Consecutive layers below the threshold are grouped and rebuilt.** Each layer under
   `--max-mb N` (default 128 MB) joins its neighbour, filesystem entries are deduplicated
   last-writer-wins, and the image is reconstructed in one pass; the operation is idempotent.
2. **Whiteouts survive the merge.** A regular `.wh.<name>` in a layer suppresses the earlier file
   and keeps the deletion; an opaque `.wh..wh..opq` suppresses everything under that directory
   from earlier layers; a file re-created after a whiteout supersedes it. A merged layer never
   carries a file and its own whiteout — the pair makes the runtime's overlay unpack fail with
   `EEXIST`.
3. **Merge runs inline after each build level**, so an image `charly box build` produced is
   already merged.
4. **`--all` merges only the images that opt in** with `merge.auto: true` on their `candy:` node.
5. **A merge failure is non-fatal.** The build returns 0, the image is tagged at its CalVer, every
   layer digest is valid and `charly start` runs the unmerged image with no functional difference
   — only the layer count is higher. The failure prints as a warning.
6. **`--dry-run` prints the plan and changes nothing.**
7. **`CHARLY_MERGE_KEEP_TMP=1` keeps the failing archive** at `/tmp/charly-merge-<random>.tar`
   (the path is printed to stderr) instead of deleting it, for inspection.
8. **The project is resolved from the working directory.** Override with `-C <dir>`,
   `--dir <dir>` or `CHARLY_PROJECT_DIR=<dir>`.

## The procedure

1. Preview the plan:

   ```sh
   charly box merge <image> --dry-run
   ```

2. Merge, with a custom threshold when the default is wrong:

   ```sh
   charly box merge <image>
   charly box merge <image> --max-mb 64
   ```

3. Merge every opted-in image:

   ```sh
   charly box merge --all
   ```

   Opt an image in on its `candy:` node:

   ```yaml
   sway-browser-vnc:
       candy:
           base: fedora
           merge:
               auto: true      # include in `charly box merge --all`
               max_mb: 128     # size threshold (default: 128)
   ```

4. On a multi-stage RPM image that fails `podman load`, keep the archive and inspect its layers:

   ```sh
   CHARLY_MERGE_KEEP_TMP=1 charly box merge <image>
   ```

## When it goes wrong

| Symptom | Cause | The ONE action |
|---|---|---|
| `podman load: file exists` after a build on a multi-stage RPM image | The working explanation is a podman-side overlay-unpack quirk on specific layer-content patterns; the merge is non-fatal and the build succeeds | Keep the archive (`CHARLY_MERGE_KEEP_TMP=1`) and treat the unmerged image as valid — it runs correctly, at a higher layer count |
| `--all` merges nothing | No image declares `merge.auto: true` | Set `merge:` on the image's `candy:` node |
| A built image still has many layers | The merge fails and the build keeps the unmerged image | Read the warning, then keep the archive if you need the layer chain |
| A merged layer fails to unpack with `EEXIST` | A file and its whiteout end up in one merged layer | Report it with the image tag and the retained archive; the whiteout rules above are what the merge must apply |
| The command names another project | `charly.yml` resolves from another directory | Re-run with `-C <dir>`, `--dir <dir>` or `CHARLY_PROJECT_DIR=<dir>` |

Inspecting a retained archive:

```bash
tar -xOf /tmp/charly-merge-<random>.tar manifest.json | head   # the layer chain
zcat <hash>.tar.gz | tar -tvf -                                 # one layer's paths
```

## References

- `/charly-image:image` — the family overview, `charly.yml` composition and project-directory
  resolution.
- `/charly-image:layer` — layer authoring (layer size and content affect the merge).
- `/charly-build:build` — the build whose inline merge this configures.
- `/charly-build:inspect` — inspect a merged image's resolved config.
- Siblings: `/charly-build:generate`, `/charly-build:list`, `/charly-build:new`,
  `/charly-build:pull`, `/charly-build:validate`.
