# `charly box build` flags

## charly box build Commands

```bash
charly box build [image...]                         # Build for local platform
charly box build --push [image...]                  # Build for all platforms and push
charly box build --platform linux/amd64 [image...]  # Specific platform
charly box build --cache registry [image...]         # Registry cache (read+write)
charly box build --cache image [image...]           # Image cache (read-only, default)
charly box build --cache gha [image...]             # GitHub Actions cache
charly box build --no-cache [image...]              # Disable cache entirely
charly box build --concurrency N [image...]          # Boxes built at once per DAG level (0: section.build.concurrency, else the build plugin's default)
charly box build --action-concurrency N [image...]   # IR actions of ONE build run at once (0: section.build.action_concurrency, else auto)
charly box build <image> --include-disabled         # Build an `enabled: false` image without flipping authored config
charly box build <image> --dev-local-pkg            # EVAL-BED ONLY: build localpkg candies (the charly toolchain) from LOCAL in-dev source, not the published release
```

### `--dev-local-pkg` — disposable check beds bake the IN-DEVELOPMENT charly

The charly toolchain normally installs the latest **published** package in an
image build (downloaded from the per-distro repo via `download_template`). The
check-bed runner instead passes `--dev-local-pkg` for EVERY bed image build, so the
package is BUILT via the `charly generate-packages` plugin (nFPM) from the LOCAL
in-development binary + plugins — a disposable check bed always tests the
in-development charly, never a stale release. Generic across all kinds + all
localpkg candies, one decision point (`deploykit.RenderLocalPkgImageInstall`); a
production box build omits the flag. A dev build that cannot build via the plugin
HARD-errors, never falling back to the release silently (C5).
Full mechanics: `/charly-internals:install-plan` "Check-vs-production charly
toolchain"; the candy view: `/charly-tools:charly`.

## `--include-disabled` — operational rebuild of disabled images

Images with `enabled: false` in `charly.yml` are excluded from the build /
inspect / validate working set by default. To rebuild ONE such image without
flipping the authored flag (which would commit local-deployment intent into
shared project config), pass `--include-disabled`:

```bash
charly box build immich --include-disabled    # builds the disabled image
git diff --quiet charly.yml                  # confirms charly.yml is untouched
```

**Scoping.** When you pass positional `<image>` args together with
`--include-disabled`, the override is **scoped to those names**. Other
disabled images stay filtered out — important because widening the
working set globally would surface unrelated dep errors (e.g., a
disabled image with remote layers that haven't been fetched yet).
`charly box build --include-disabled` (no positional args) widens
globally; `charly box build immich --include-disabled` only relaxes the
gate for `immich`.

The flag flows from `BuildCmd.IncludeDisabled` → `ResolveOpts.IncludeDisabled`
+ `ResolveOpts.IncludeDisabledNames` → `ResolveAllBox` (a `*Config` method)
→ `ResolveBox`. The `shouldIncludeDisabled(name)` helper centralises the
scoping rule. Sibling commands `charly box inspect <name> --include-disabled`
and `charly box validate --include-disabled` accept the same flag for
diagnostic / validation work on disabled entries. See `/charly-build:inspect`
and `/charly-build:validate`.
