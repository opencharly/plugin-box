# Troubleshooting detail

## Troubleshooting

### "charly not found"

Install a distro-native package (built by the `charly generate-packages` plugin and published to the per-distro package repos) with your OWN package manager (`pacman -U`/`dnf install`/`apt install`). If it is installed but not resolving, `$PATH` is the usual cause — `which charly` reports which copy wins.

### Build Fails with Missing Base

Build base images first. `charly box build` handles dependency ordering automatically, but if building a single image, its base must already exist.

### Cache Miss

First build on a new machine won't have cache. Use `--cache registry` to pull from registry cache if available.

### RPM Conflict: ffmpeg-free vs RPM Fusion ffmpeg

If a build fails with `conflicting requests` involving `libavcodec-free` (or another `*-free` FFmpeg library) against `ffmpeg-libs`, a candy is installing Fedora's `ffmpeg-free` into an image that already holds the RPM Fusion `ffmpeg` that `/charly-selkies:ffmpeg` installs on Fedora. RPM Fusion's `ffmpeg-libs` declares `Conflicts:` on `libavcodec-free` and the other `*-free` libraries, and its `ffmpeg` on `ffmpeg-free`. Fix: remove `ffmpeg-free` from the candy's packages and `require:` the ffmpeg candy instead, so the image has one FFmpeg install point.

### YAML Unmarshal Error on charly.yml

If you see `cannot unmarshal !!str ... into int` or similar YAML parsing errors on layer fields, the `charly` binary is older than the schema the file is stamped at. `charly version` prints its CalVer; upgrade to a newer published package and re-run `charly box validate`.

### Stale `charly` binary produces stale Containerfiles

Beyond the YAML-unmarshal symptom, a stale `charly` binary can produce *syntactically valid but outdated* Containerfile output — e.g. emitting an old broken form of a template a later release already fixed. Symptom: a build fails on a step whose generated shell does not match what the current release documents. Quick diagnostic: `charly version` against the CalVer of the release that carries the fix; if the binary predates it, upgrade to a newer published package and rebuild.

If the symptom persists after upgrading, the copy on `$PATH` may not be the one you just installed — `which charly` reports which wins.

### Cache-mount corruption (pixi tzdata et al.)

Cache mounts are declared as `--mount=type=cache,id=charly-<path>,dst=<path>,sharing=locked` (pixi, npm, cargo,
rattler and dnf all use one — `buildkit.SharedCacheMount` emits the format). Their **id is stable on purpose**:
that is what makes the cache survive layer-hash churn, which is the entire reason cache mounts exist
(`candy/plugin-build/cache_mount_test.go`). A cache mount is therefore not the build cache: `charly box build
--no-cache` disables the build cache for that build, and the mount's contents persist regardless. A disk-full event mid-download can leave a partial package in the cache, and every subsequent build re-hits the same broken file:

```
error: × failed to link tzdata-2025c-hc9c84f9_1.conda
  ├─▶ failed to copy file ... zoneinfo/<Region>/<City>: No such file or directory
```

Because the id is stable, neither a layer edit nor `--no-cache` clears the mount. The engine's
`image prune -af` is not the remedy either (next section). No charly verb clears one broken cache
mount.

### Engine-level `image prune -a -f` caveat — removes tagged-but-idle images

An engine-level `image prune -a -f` deletes tagged images that are **not referenced by a running container**. That means the image you just built via `charly box build` — and haven't started as a container yet — is eligible for prune. Observed sequence: `charly box build` → an engine-level `image prune -af` → a manual rootful reload fails with `image not known`. Never run the engine's prune: rebuild the image with `charly box build`, and reclaim space only with `charly clean`, which keeps the images `section.operations.retention.image` names.

### Forcing a rebuild of one layer's scratch stage

A layer's scratch stage is keyed by the layer directory's own content — the cache key is
`(parent-image-SHA, instruction-text, COPY-source-content)` (`cache-and-tags.md` "Cache Efficiency") — so editing any
file under `candy/<name>/` rebuilds that stage and everything downstream of it. To force that rebuild without
changing the file that matters, bump the layer's `charly.yml`:

```bash
echo "" >> candy/labwc/charly.yml          # bump the layer's content hash
charly box build selkies-desktop            # rebuilds the labwc scratch stage
git diff candy/labwc/charly.yml             # the appended line, and nothing else
```

This works for a candy with its own directory, whose stage copies the whole directory. An inline
candy (declared in the project's root `charly.yml`) has no directory to bump: its stage carries
only the `copy:` and `data:` paths its plan names, so only a change to one of those rebuilds it.

Remove the added line to revert it. Do not reach for `git checkout -- <file>` to undo it: that restores the
file from the index and discards any other uncommitted work it holds.
