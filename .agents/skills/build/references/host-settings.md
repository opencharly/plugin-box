# Host settings: concurrency, build context, image retention

## Concurrency: `--concurrency` vs `--action-concurrency`

charly exposes **two** concurrency knobs with distinct meanings. Both are the MACHINE's, never the
project's: they live in the build plugin's section of the local (per-host) document,
`section: {build: …}` (DESIGN D-STORE-15), and a repository's `charly.yml` carries none of them.

| Flag | Env var | `section.build` key | What it controls |
|---|---|---|---|
| `--concurrency N` | — | `concurrency` | **Outer** concurrency: how many boxes build at once within a DAG level (e.g., when `charly box build` rebuilds the whole graph). |
| `--action-concurrency N` | `CHARLY_ACTION_CONCURRENCY` | `action_concurrency` (+ `action_concurrency_limit`) | **Inner** concurrency: how many IR actions of ONE build run at once. It becomes the BuildKit daemon's `[worker.oci] max-parallelism`, applied when the daemon starts. |

Precedence is **CLI flag (or its env var) → the local document's `section.build` → the build
plugin's own default**. The inner value is `auto` when nothing sets a count (`action_concurrency:
auto` says so explicitly): CPU-proportional, capped at `action_concurrency_limit`:
`min(NCPU, limit)`.

```yaml
# the local document (per-host charly.yml) — section.build
section:
  build:
    concurrency: 4                 # outer: boxes per DAG level
    action_concurrency: auto       # inner: auto = min(NCPU, action_concurrency_limit)
    action_concurrency_limit: 8    # ceiling for auto
```

```bash
charly box build <image> --action-concurrency 16      # fully parallel actions (override)
CHARLY_ACTION_CONCURRENCY=8 charly update <image> --build  # via env
charly box build <image> --action-concurrency 1       # fully serialised, worst-case debugging
```

Source: `sdk/buildkit/build_helpers.go` (`ResolveActionConcurrency`), covered by
`buildkit/build_helpers_test.go`. The outer and inner knobs are separate fields so the two
semantics don't get conflated.

## Build-context excludes (`section.build.context_ignore`)

`charly box generate` writes BOTH `.containerignore` and `.dockerignore` at the
project root from a single source: a built-in baseline (`.git`, `bin`, `charly`,
`*.md`, plus editor/python/node cache-bust globs) **plus** every entry in
`section.build.context_ignore` in the local (per-host) document (DESIGN D-STORE-15). Both files
are generated artifacts (gitignored) — do not hand-edit them; add excludes to
`section.build.context_ignore` instead.

```yaml
# the local document (per-host charly.yml) — section.build
section:
  build:
    context_ignore:        # heavy dirs never COPYed by any Containerfile
      - image
      - .check
      - output
      - pkg
      - tests
```

Why it matters: the build context tar is streamed to the engine on **every**
build regardless of cache state, so excluding large never-COPYed directories is
the dominant warm-rebuild win. BuildKit's dockerfile frontend reads `.dockerignore`;
`.containerignore` is the engine-native name kept for engine-native builds — emitting both
keeps the two readers in lockstep. Only add a
directory you've confirmed no Containerfile COPY/ADDs from (generated Containerfiles COPY only
from `candy/<name>/`, `.build/_candy/<name>.<version>/` and `.build/_content/<box>/` for a normal
candy, plus — for an INLINE candy, whose directory is the build root — the exact paths its plan
names; see below). Source:
`candy/plugin-build/host_prep.go:writeContextIgnore` + `charly/host_build_buildengine.go`
(`baselineContextIgnore`, the embedded `context_ignore_baseline` directive the
`buildengine-context-ignore-baseline` seam serves).

### What a candy's scratch stage carries

Each candy that something reads from gets a `FROM scratch AS <candy>` stage, and a candy nothing
reads from gets **none**: a `copy:` step, a `data:` declaration, a `command:` step or a plugin
verb step makes a candy consumed (`stageConsumed`). What the stage carries depends on where the
candy lives:

- **A candy with its own directory** (`candy/<name>/`, or a fetched candy staged under
  `.build/_candy/<name>.<version>/`) is staged **whole**, with one `COPY <dir>/ /`
  (`sdk/deploykit/candy_stage.go:117-118`). Every file in that directory, its `charly.yml`
  included, is part of the stage's content hash.
- **An INLINE candy** (declared in the project's root `charly.yml`, with no directory of its own)
  has the **build root** as its directory; it is staged by the exact `copy:` and `data:` paths its
  plan names, one `COPY <path> <path>` each (`candy_stage.go:124-126`, `stageSources`), never with
  a whole-project `COPY ./ /`: one `copy:` step from such a stage would put
`.git`, `.check` run logs, `.build` staging and any local secret into the image's build graph, with
the `context_ignore` denylist as its only protection. A consumed candy whose
sources cannot be expressed leaves a stage with no `COPY`, so the build fails naming the missing
path instead of being silently served the project. Source: `sdk/deploykit/candy_stage.go`
(`emitScratchStage`, `stageConsumed`, `stageSources`).

## Image-tag retention (`section.operations.retention.image`)

After `charly box build` (push runs excluded), charly prunes **tag rows** within each
`ai.opencharly.box` group, keeping the newest `retention.image` **distinct
images** and at most that same number of tags of each — except for rows the engine
refuses to date, which are never removed **however many tags their image wears**, so
the per-image cap binds datable rows only. A *distinct image* is a distinct image
ID — every tag pointing at one ID is one image, however many tags it wears — so with
`image: 3`, four images carrying one tag each lose the oldest, while one image
carrying six datable tags keeps three of them.

A local document whose `section:` cannot be read fails `charly box build` before it builds. A
prune that fails after the build — the engine refuses it, or the call to it fails — fails the
command with `box build: retention prune: <cause>`; the image is built, and `charly clean`
prunes what the build left once the cause is fixed.

**Which verb reclaims what.** The post-build pass cannot remove an image's LAST tag,
so it never reclaims a *distinct image* — only surplus tags of images that wear
several. `charly box build` holds the build-activity lock across its own prune, so
that prune always observes a live build and the last-tag guard always engages. The
distinct-image budget above is therefore enforced by `charly clean`, and a project
that only ever builds will accumulate distinct images past `retention.image` without any
surface reporting it.

**Tag rows, not "CalVer tags":** a row is exempted from removal only when it has
NEITHER a datable `ai.opencharly.version` label NOR a datable `:YYYY.DDD.HHMM` tag
(`retention.go`'s guard is an AND). A bed build has a datable label and the tag `<bed>-<calver>`,
which is not a bare `:YYYY.DDD.HHMM` tag, so it is a normal removal candidate rather than an excluded one.

**Preview before enabling it**, with the value you are considering rather than one you
have already committed to:

```bash
charly clean --keep 3 --images --dry-run   # what retention.image: 3 WOULD remove
```

`--keep` supplies the budget on the command line, so this answers the question while
`retention.image` is still absent — with the count unset, retention is disabled and a
plain `charly clean --dry-run` correctly shows nothing, which is not the preview you
want. The count that surprises people is **tag rows, not images**.

**Ordering is owned by `/charly-core:clean`**, which documents the retention engine
itself — the full comparator chain, which key decides which ordinal, and why the build
tag cannot serve as the image recency key. The two consequences that matter here:
**between distinct images**, the datable `ai.opencharly.version` label decides when the
two differ, and creation time decides when they tie — which is the usual case, because
that label is **declared, not derived from content**: it is the box's own `version:`,
else the highest candy `version:` across its whole candy set, else the base image's
(`sdk/deploykit/effective_version.go`). So DISTINCT images built from DIFFERENT trees
carry the SAME label until somebody bumps one of those fields, and creation time is
what actually orders them; **within one image's tag rows**, the
`:YYYY.DDD.HHMM` tag decides, because those rows share everything else. Do not carry
*"creation time, not the tag"* across to the tag budget — it is true of the first and
false of the second.

Images referenced by a running container are skipped, and removal runs without `-f` as a
backstop (`charly clean` owns the prune; never call the engine's prune directly).

What every pruning command keeps is the MACHINE's: the operations plugin's section of the local
(per-host) document, `section: {operations: {retention: …}}` (DESIGN D-STORE-16), never a
repository's `charly.yml`.

```yaml
# the local document (per-host charly.yml) — section.operations
section:
  operations:
    retention:
      image: 3     # newest distinct images per box, and at most 3 tags of each;
                   # absent disables
```

This stops the iterative-build tag accumulation that otherwise reclaims
nothing. Run it on demand (and clear a backlog) with `charly clean` — see
`/charly-core:clean` for the full retention surface (images + check runs + makepkg).
