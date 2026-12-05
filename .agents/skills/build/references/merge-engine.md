# Layer merging, engine configuration, host prerequisites

## Layer Merging

Post-build optimization that merges consecutive small layers:

```bash
charly box merge <image> --dry-run         # Preview what would be merged
charly box merge <image>                   # Merge small layers
charly box merge --all                     # Merge all images with merge.auto enabled
charly box merge <image> --max-mb 512      # Custom per-layer threshold
charly box merge <image> --max-total-mb 4096  # Custom total image size limit
```

Configure on the box, a `candy:` node carrying `base:` (spec `schema/box.cue`, `#Box.merge` →
`#BoxMerge`):

```yaml
my-image:
  candy:
    base: quay.io/fedora/fedora:43
    build: [rpm]
    merge:
      auto: true        # Auto-merge after builds
      max_mb: 128       # Max merged layer size (MB)
      max_total_mb: 0   # Max total image size for merge (0 = no limit)
```

CLI flags `--max-mb` and `--max-total-mb` override `charly.yml`. `auto` is only used by `charly box merge --all` to select which images to merge; `charly box merge <image>` always merges regardless. `max_total_mb` controls whether large images skip merging entirely (the merge process decompresses layers in memory). Set to `0` to disable (default), or a positive value like `2048` to cap on low-memory CI runners.

### Algorithm

1. Load image from engine via `<engine> save` -> `tarball.ImageFromPath()`
2. Get compressed sizes via `layer.Size()`
3. Group consecutive layers into groups totaling <= `max_mb`
4. Single-layer "groups" are kept as-is (need 2+ layers to merge)
5. For each merge group: read uncompressed tarballs, deduplicate entries by path (last writer wins), write combined tar into a single new layer
6. Reconstruct image with `mutate.Append()`, preserving OCI history alignment (empty-layer entries for ENV/USER/EXPOSE kept in correct positions)
7. Save via `tarball.WriteToFile()` -> `<engine> load`

Merge is idempotent -- running again after merging shows all layers as `[keep]`. The engine itself lives out-of-process in `candy/plugin-oci/merge.go` (`runMerge`/`mergeImageRef`, the P14a cutover); `charly box merge`'s CLI surface is `candy/plugin-box/merge_cmd.go` (P14 — relocated OUT of charly core, which now carries zero merge-specific code).

### Inline Merge

Images are merged immediately after building, before their children are built. Child images inherit a merged (fewer-layer) base, producing smaller final images. Both local and push builds merge inline. `candy/plugin-build/drive.go`'s `mergeBox` handles this -- it checks `MergeAuto` on the build-resolve model and asks `verb:oci` to run the merge via `InvokeProvider` if enabled.

For filtered builds (`charly box build <image>`), only the built images are merged. For full builds (`charly box build`), merge runs after each dependency level completes.

## Engine Configuration

```bash
charly settings set engine.run docker     # or podman / containerd — which engine RUNS containers
```

`engine.run` accepts `auto` (detect podman, then docker), `podman`, `docker`, and
`containerd`; `containerd` is opt-in and driven through the `nerdctl` CLI (`nerdctl` is the
binary, not an engine value). See `/charly-build:settings`.

**There is no `engine.build`**: the image builder is BuildKit, which is not a container
engine — it cannot run a container and therefore cannot be selected like one. `engine.run`
is unaffected and still selectable.

## Host Prerequisites (First Time)

Building images needs the `charly` binary and a container engine — `podman`, `docker`, or `containerd`, whichever `engine.run` names (BuildKit builds the image; the drive bridges it into
that engine's store). Nothing else, and no project checkout: `charly box build` runs against the `charly.yml` in the current directory, one started by `charly box new project <dir>` or read from a published project with `--repo <owner>/<repo>`.

Install `charly` as a distro-native package with your OWN package manager (`pacman -U` / `dnf install` / `apt install`) — the `charly generate-packages` plugin (nFPM) builds the `.pkg.tar.zst`/`.rpm`/`.deb` published to the per-distro package repos. Obtaining the binary is covered end to end at [Install](https://opencharly.ai/start/install/); it is the one page that describes building from a source tree.

```bash
charly box build   # Generate + build + merge all images
```

Multi-platform `--push` builds additionally need a Docker buildx builder that can target more than the host platform — a Docker-side prerequisite, not a charly one. Single-platform local builds need no builder setup.
