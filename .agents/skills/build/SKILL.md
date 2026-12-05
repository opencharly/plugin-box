---
name: build
description: |-
  Building container images, `charly box build`, pushing to registries, merging layers, build caches, or Containerfile generation. Use before any of those.
---

# build — building box images with `charly box build`

## When to load

Before you build, rebuild or push a box image, change build caching, tags, merging or the build
vocabulary, or debug a failed or stale build. This skill is `/charly-build:build`; the family
overview is `/charly-image:image`.

## Rules that never bend

1. **A build reads the project `charly.yml` only.** The per-host local document never overlays
   it, so the image's OCI labels come from authored configuration alone
   (`references/architecture.md`).
2. **BuildKit is the only image builder.** `charly box build` generates the Containerfiles and
   builds the boxes in dependency order; boxes at one dependency level build in parallel, up to
   `--concurrency`.
3. **Tags carry the CalVer, never `:latest`.** A box build is tagged `<calver>`, and a check
   bed's builds `<bed>-<calver>`; charly never emits `:latest`, so no build resolves a float tag
   an earlier build left behind (`references/cache-and-tags.md`).
4. **A check bed builds with `--dev-local-pkg`, a production build never does.** The flag builds
   the charly toolchain from the in-development source; without it the published package is
   installed (`references/commands.md`).
5. **Prune with `charly clean`, never an engine-level `image prune -a`.** The engine prunes
   tagged images that no container uses, including the image you just built.
6. **Unchanged inputs hit the cache completely.** A stage rebuilds only when its parent image,
   its instruction text or its copied content changes; to force the scratch stage of a candy with
   its own directory, bump that candy's `charly.yml`, never `git checkout` a file
   (`references/troubleshooting.md`).

## The procedure

1. Validate first: `charly box validate`.
2. Build one box, or every box in dependency order:

   ```sh
   charly box build my-app
   charly box build
   ```

   It worked when each box prints `--- <box> -> <image>:<calver> (built …)` or `(reused …)`.
3. Prove the image: `charly check box my-app` (`/charly-check:check`).
4. Push for every platform once the registry is authenticated: `charly box build --push`.
5. Build a box whose authored config says `enabled: false` without changing that config:
   `charly box build my-app --include-disabled`.
6. Run from another directory with `-C <dir>`, `--dir <dir>` or `CHARLY_PROJECT_DIR=<dir>`.

Flags, cache modes and host settings: `references/commands.md`, `references/cache-and-tags.md`,
`references/host-settings.md`.

## When it goes wrong

| Symptom | Cause | The ONE action |
|---|---|---|
| `charly: command not found`, or a different copy runs | The package is missing, or another copy wins on `$PATH` | Install the distro package; `which charly` names the copy that runs |
| A single-box build fails with a missing base | Its base image is not built yet | Build without naming the box, or build the base first |
| `cannot unmarshal !!str … into int` on a layer field | The `charly` binary is older than the schema the file uses | Upgrade to a newer published package and re-run `charly box validate` |
| A generated step does not match what the current release documents | A stale `charly` binary renders an old template | Compare `charly version` with the release that carries the fix; upgrade and rebuild |
| `conflicting requests` naming `libavcodec-free` on Fedora | A candy installs `ffmpeg-free` into an image that holds RPM Fusion's `ffmpeg` | Remove `ffmpeg-free` from that candy and `require:` the ffmpeg candy (`/charly-selkies:ffmpeg`) |
| A pixi step fails on the same broken file every build (`failed to link tzdata…`) | A partial download sits in a cache mount, whose id is stable across builds, so neither a layer edit nor `--no-cache` clears it | No charly verb clears one mount: do not prune at the engine level, and report the broken mount id with the build log (`references/troubleshooting.md`) |
| `image not known` right after a build | An engine-level `image prune -a` removed the unused fresh image | Rebuild, and prune only with `charly clean` |
| A first build on a new machine is slow | No cache exists yet | `charly box build --cache registry` reads the registry cache |

## References

- `references/architecture.md` — rule 1: how `charly box build` dispatches to the build plugin
  and how the Containerfiles are rendered.
- `references/commands.md` — step 2 and 5: every flag, `--dev-local-pkg`, `--include-disabled`.
- `references/vocabulary.md` — the embedded build vocabulary, `base_user:`, `version:`, the build flow.
- `references/host-settings.md` — `--concurrency` and `--action-concurrency`, the build-context
  excludes, image-tag retention.
- `references/cache-and-tags.md` — rules 3 and 6: cache modes, CalVer tagging, cache efficiency, push.
- `references/merge-engine.md` — layer merging, engine configuration, host prerequisites.
- `references/troubleshooting.md` — the long form of the table above.
- `cold-read.md` — the skill's cold-reader tasks.
- Siblings: `/charly-build:generate`, `/charly-build:inspect`, `/charly-build:list`,
  `/charly-build:merge`, `/charly-build:new`, `/charly-build:pull`, `/charly-build:validate`;
  then `/charly-core:deploy` and `/charly-core:service`.
