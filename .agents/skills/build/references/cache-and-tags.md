# Build cache, CalVer tags, push

## Build Cache

| Mode | Backend | Use Case |
|------|---------|----------|
| `image` | `<registry>/<image>` | Read-only cache from registry image (default) |
| `registry` | `<registry>/cache:<image>` | Production CI/CD (read + write) |
| `gha` | GitHub Actions cache | CI builds on GitHub Actions |
| `none` | No cache | Same as `--no-cache` |

```bash
charly box build --cache registry my-image        # Read+write registry cache
charly box build --cache image my-image          # Read-only from registry image
CHARLY_BUILD_CACHE=registry charly box build         # Via environment variable
```

The default cache mode is also config-driven: precedence is `--cache` →
`CHARLY_BUILD_CACHE` → `section.build.cache` in the local (per-host) document (DESIGN
D-STORE-15) → auto (`image` for local builds, `registry` for `--push`). Set
`section: {build: {cache: image}}` to make the read-only registry cache this machine's default
without per-invocation flags.

## CalVer tagging (no `:latest`)

`charly box build` tags every image with exactly one tag — its CalVer
(e.g. `ghcr.io/opencharly/fedora-supervisord:2026.114.1022`), or the `--tag` value when one
is given. A check bed passes `--tag <bed>-<calver>` to every build of its run, so two beds that
build one image at once never share a tag. charly does
**not** emit a `:latest` tag, ever. Short-name resolution (in
`sdk/kit/local_image.go`, `kit.ResolveLocalImageRef`) picks the newest CalVer for a given short name
via the `ai.opencharly.box=<short>` + `ai.opencharly.version=<calver>`
OCI labels. The CLI accepts an explicit `--tag <calver>` for pinning;
an empty `--tag` resolves to newest-local automatically.

Rationale:
1. **Nothing can pin a stale float tag.** charly never emits `:latest`, so a build can never
   resolve to a float tag a previous build left behind.
2. **No "ambiguous short name" errors under multiple tags.** With CalVer tags only, the
   resolver never sees a `:latest` tag beside the `:<calver>` tags of the same image as a
   competing candidate; the CalVer sort picks the newest one deterministically.
3. **One-tag-per-build keeps registry + local storage lean.** A float
   tag is a permanent nameable handle you have to garbage-collect;
   a CalVer tag is self-describing and rotates naturally.

Any stray `:latest` tag in local storage is never refreshed by a new
build; prune it with `charly clean` if you want it gone.

## Cache Efficiency

### Core invariant — cache hits fully when nothing has changed

**Running `charly box build <image>` with no source changes completes in seconds — every RUN/COPY/LABEL step hits the cache.** This is the invariant the rest of this section builds on. Cache-miss only happens when something in the build input genuinely changes; a rebuild you triggered "just to be sure" is free.

Concretely: the cache is keyed by `(parent-image-SHA, instruction-text, COPY-source-content)`. The parent-image SHA resolves from the FROM reference at build time — a fresh CalVer tag that still points at the same image SHA keeps the subsequent RUN/COPY steps cached. Only when the underlying image SHA changes (because that upstream was rebuilt with changed content) does cache-miss cascade to the downstream steps.

### What legitimately invalidates cache

Three kinds of source changes are real cache invalidators — if you see a long rebuild, one of these is the cause:

1. **Layer source file content changed.** Editing a file under `candy/<name>/` — the canonical case is a local-source charly artifact being rebuilt as the worktree-local CalVer-stamped build (C10, `/charly-internals:go`) after a Go source edit — changes the scratch stage's content hash, which invalidates `COPY --from=<layer>` and everything downstream that depends on it.
2. **Package list / task text changed.** Adding/removing an rpm/deb/pac entry or editing a `command:` body changes the RUN instruction text emitted for that layer, invalidating cache from that RUN onward.
3. **Upstream image content changed.** If a base image (external like `fedora` or internal like `fedora-supervisord`) has different content from the last cached build, the FROM step resolves to a new SHA and downstream RUN/COPY steps all cache-miss. This cascades through the dependency graph — rebuilding `fedora-supervisord` forces its children to re-run from the `FROM fedora-supervisord` step.

### What does NOT invalidate cache

- **CalVer tag shifts alone.** The Containerfile emits `ARG BASE_IMAGE=<registry>/<name>:<calver>` with a fresh CalVer on every generate. That ARG default appears in the Containerfile text but is not part of the cache key for subsequent RUN/COPY steps — BuildKit resolves the FROM to an image digest first, and caches downstream steps off that digest. If the SHA is unchanged, cache hits. The cache cost comes from content changes in the layer itself, not the tag.
- **Baked `plan:` edits.** LABEL directives are emitted last in every final stage (after the last USER). Editing a baked step (a `check:`/`agent-check:` step, or a runtime-context `run:` step) — a common layer mutation — only re-runs the final LABEL block (~2 seconds on a 138-step stack like `immich-ml`). (Editing a build/deploy-context `run:` step changes the install timeline, so it re-runs that RUN/COPY instead.) See `/charly-internals:generate-source` for the rationale.
- **Re-running `charly box build` without source changes.** Fully cached; seconds to complete.

### `write:` vs `copy:` — cache granularity

- `write:` steps use `StageInlineContent` (content-addressed staging under `.build/<image>/_inline/<layer>/<sha256>/`). Editing a `write: content:` block changes only that single COPY layer's cache key — siblings in the same layer keep their cache.
- `copy:` steps reference files from the candy's scratch stage. For a candy with its own directory, editing any file under `candy/<name>/` changes the WHOLE stage's content hash (its stage is one `COPY candy/<name>/ /`), invalidating every downstream `COPY --from=<candy>` step. An inline candy's stage carries only the paths its plan names, so only an edit to one of those counts (`host-settings.md`, "What a candy's scratch stage carries").

### Rule of thumb for rebuild cost

| Edit | Cost |
|------|------|
| `charly box build` with zero source changes | Seconds — every step cache-hits |
| A baked `check:` step / label entry | ~2 sec (LABEL re-emit only) |
| A `write:` step's content | Just that single content-addressed COPY layer |
| A `copy:` source file's content | Rebuild from that layer's COPY onward + downstream |
| A `command:` / `download:` run step body | Rebuild from that RUN onward + downstream |
| A package added/removed in `rpm:`/`deb:`/`pac:` | Rebuild from the install RUN onward + downstream |
| a local-source charly artifact rebuilt (the worktree-local build, C10) | Rebuild the `charly` layer + every image that includes it |
| An upstream image got content-changed and rebuilt | Rebuild from the FROM step onward in every descendant |

## Build Flow Details

**Internal base images** use exact CalVer tags in Containerfiles (`FROM ghcr.io/opencharly/fedora:2026.46.1415`), so each image names the precise version of its parent. **The builder does not resolve that tag through a local-image lookup**: BuildKit's OCI worker has no local-first resolution.

Every build's export is NAMED — `io.containerd.image.name=<FullTag>` plus `org.opencontainers.image.created` on the manifest — and written to the **charly image store**, one engine-neutral OCI layout at `$XDG_DATA_HOME/charly/images` (`CHARLY_IMAGE_STORE_DIR` relocates it for a disposable target). The store is the build's canonical artefact, and it is what a dependent box's parent is solved from: when `ARG BASE_IMAGE=<ref>` names an image already in the store, the drive hands the store to the daemon as an `--oci-layout` and binds that ref to the parent's manifest digest as a named context, so the parent is read **from the store and not from the registry** (`opencharly/opencharly#481`). The registry remains the fallback when the parent is absent locally, and the buildkitd mirrors `ghcr.io/opencharly` to charly's local OCI registry, so any base the store does not hold resolves internally rather than against the upstream registry (`opencharly/charly#937`).

The image is then materialised into the configured RUN engine's store with a plain `load` — **no `tag` step**: the naming annotation is what applies the reference, and the drive verifies the reference resolves before the build is reported successful. Every later read of it — capability labels, deploy, status, inline merge, `charly clean` — resolves it through that engine.

## Push Mode

BuildKit's image exporter is the ONE push path — `--output type=image,name=<ref>,push=true` —
and the only one that can push the multi-platform image a `--push` build produces. It
replaces the engine-native push drivers — no per-engine push path remains.

Source: `candy/plugin-build/buildkit.go` (`pushOutput`).
