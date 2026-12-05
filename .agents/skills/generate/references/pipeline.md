# The per-candy emission pipeline

## Per-layer emission pipeline

For each layer, `deploykit.Generator.WriteCandySteps` runs this sequence:

```
1. Comment header:    # Layer: <name>
2. ENV from `var:` + ARG TARGETARCH + ENV ARCH=${TARGETARCH} (once per layer)
3. Package install (rpm/deb/pac/aur) — always USER root
4. tasks: iterated in author order:
   a. Resolve ${VAR} in non-verbatim fields
   b. Determine user: (default root)
   c. Emit USER <value> if different from running USER
   d. Dispatch to the verb-specific emitter
   e. Adjacent same-verb same-user tasks coalesce into one directive
      (mkdir, link, setcap) — see /charly-image:layer execution-order section
   f. Parent-dir auto-insertion for copy/write when no earlier mkdir covers
5. Builders (pixi/npm/cargo/aur) — placement is end-of-layer unless an
   explicit `- build: all` task appears in tasks:
6. Reset to USER root (unless last layer and no further root steps follow)
```

**An unrenderable install is a LOUD failure, never a dropped step.** Step 3 above resolves
a candy's packages through the shared cascade; if they cannot then be rendered, generation
hard-errors naming the candy, the format and the box. Each of these fails generation: a nil
`DistroDef`, a primary build format with no definition in the box's distro, a `RenderTemplate`
error, and an `EmitTasks` error. A silent drop would produce a Containerfile that builds, exits 0
and yields an image with none of the candy's packages, with nothing in the artifact showing the
missing step; a format's `phases.install.container` calling a function absent from
`buildkit.TemplateFuncs` is the ordinary authoring mistake that would cause it.

A candy that resolves NO packages for this box still passes through untouched — that is the
ordinary per-distro case (a `distro:` map with no section for this box), and it is not an
error. The distinction that matters is *resolved but unrenderable* versus *nothing to do*.

Two authoring consequences:

- **Declare `build:` on any box whose base is not the family its packages are written for.**
  A box on a Debian base whose build list names `rpm` has its packages resolved by the cascade
  and then no rpm template in the debian distro to render them with.
- **Check a template function against `buildkit.TemplateFuncs` before using it.** Anything
  outside that map — `base`, say — fails generation at render time. Read the map's whole
  literal in `sdk/buildkit/render.go`, never a windowed grep of it, which lists a subset as if
  it were complete:

  ```sh
  awk '/^var TemplateFuncs/,/^}/' sdk/buildkit/render.go | grep -oE '^\s+"[A-Za-z0-9_]+":'
  ```

  Prefer doing the work in the shell the template emits.

### Per-verb emitters (`sdk/deploykit/tasks_emit.go`)

| Verb | Emitter | Containerfile output |
|---|---|---|
| `mkdir` | `EmitMkdirBatch` | `RUN mkdir -p p1 p2 … [ && chmod <mode> p1 … ]` (one RUN per batch; grouped by mode) |
| `copy` | `EmitCopy` | `COPY --from=<layer-stage> --chmod=<mode> [--chown=<uid>:<gid>] <src> <dest>` — **no RUN** |
| `write` | `EmitWrite` | `COPY --chmod=<mode> [--chown=<uid>:<gid>] .build/<image>/_inline/<layer>/<sha256> <dest>` — **no `--from=`** (the source is a build-context path, not a stage), **no RUN, no heredoc** |
| `link` | `EmitLinkBatch` | `RUN ln -sf t1 l1 && ln -sf t2 l2 …` (one RUN per batch) |
| `download` | `EmitDownload` | `RUN --mount=type=cache,dst=/tmp/downloads <shell-probe> 'export BUILD_ARCH=$(uname -m); … __c=/tmp/downloads/<sha256 of url>; [ -s "$__c" ] \|\| { curl -fsSL "$__u" -o "$__c.part" && mv -f "$__c.part" "$__c"; } && <extractor> "$__c"'` — the fetch is **content-addressed to a cache file, never piped**, so a re-run with a warm cache skips the download (one RUN per download; `export ...;` termination is required so the shell expands `${BUILD_ARCH}` in the URL) |
| `setcap` | `EmitSetcapBatch` | `RUN setcap -r … && setcap caps path …` (strip + set chained) |
| `cmd` | `EmitCmd` | `RUN --mount=type=bind,from=<layer-stage>,source=/,target=/ctx [--mount=type=cache,…] <shell-probe> <<'OVCMD'` + the body + `OVCMD` — a heredoc carries the multi-line body without escaping, which podman's Dockerfile parser accepts (it would otherwise split at unescaped newlines) |
| `build` | handled inline in `WriteCandySteps` (deploykit) | Existing pixi/npm/cargo/aur multi-stage + inline blocks |
| `plugin` | `ProvisionActor.RenderProvisionScript` (builtin, in-proc) **or** `invokeOpEmitFragmentOpt` → `Invoke(OpEmit)` | A builtin act-renderer emits a shell `RUN`; any other resolved provider (external `grpcProvider`, or a fragment-emitting builtin) returns a `spec.EmitReply.Fragment` spliced verbatim. The single seam every Containerfile plugin-step emit flows through; an unresolved verb is a loud error. `plugin: command` is the one exception — its act IS the full `EmitCmd` install-task RUN. |

`<shell-probe>` above is the shared prefix both emit sites use instead of naming a
shell directly (`sdk/deploykit.BuildStepShellDashC` / `BuildStepShellHeredoc`):
`sh -c 'SH=/bin/sh; [ -x /bin/bash ] && SH=/bin/bash; exec "$SH" …' sh`. It prefers
`/bin/bash` where the base image has it and falls back to POSIX `sh` where it does not,
so a candy's shell steps build on a busybox base (Alpine) as well as on a bash one. The
authored command reaches the chosen shell unchanged — the `-c` form passes it as `$1` and
re-execs, the heredoc form relies on `exec` preserving stdin — so author `$(cmd)` and
`${VAR}` still expand in the shell that runs them.

## Cache-mount inheritance

Cache mounts come from the embedded build vocabulary — the `distro:` section (format caches) and `builder:` section (builder caches). `sdk/deploykit/tasks_emit.go`'s `TaskCacheMounts` picks the right set based on task context:

| Task context | Cache mount(s) |
|---|---|
| `cmd:` as root | Distro format caches (`/var/cache/libdnf5` / `/var/cache/apt` / `/var/cache/pacman/pkg`) + `/ctx` bind mount |
| `cmd:` as non-root | `/tmp/npm-cache` (UID-scoped) + `/ctx` bind mount |
| `download:` | `/tmp/downloads` (shared across layers) |
| Package install | Distro format caches from the embedded `distro:` section |
| pixi builder | `/tmp/pixi-cache` + `/tmp/rattler-cache` (UID-scoped) |
| npm builder | `/tmp/npm-cache` (UID-scoped) |

The `/ctx` bind mount exposes the layer's own directory tree to `cmd:` tasks — so you can still reference `/ctx/<file>` inside an escape-hatch shell block for one-off file access (though `copy:` / `write:` are strongly preferred).
