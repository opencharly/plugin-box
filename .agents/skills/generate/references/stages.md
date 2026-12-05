# Stages, users, labels and bootc rules

## USER emission

- `user: root` → `USER 0`
- `user: ${USER}` → `USER <numeric UID>` (numeric form avoids an `/etc/passwd` dependency at the switch point)
- `user: <uid>:<gid>` → `USER <uid>:<gid>` (e.g. `1010:1010`)
- `user: <name>` → `USER <name>` (literal; requires user to exist — create via earlier `cmd: useradd` task)

`COPY --chown=` uses numeric `<UID>:<GID>` for `${USER}` (BuildKit-safe), name-pairs for literal users.

## WriteBootstrap — adopt vs create

`WriteBootstrap` (`sdk/deploykit`) emits the user-creation section of the base-image Containerfile and branches on `ResolvedBox.UserAdopted`:

**Adopt mode** (`UserAdopted = true`) — the base image already ships the declared user; no `useradd` is needed. Emits:

```dockerfile
# User ubuntu (uid=1000) adopted from base image (declared in the embedded charly/charly.yml distro.base_user) — no useradd needed

WORKDIR /home/ubuntu
USER 1000
```

**Create mode** (`UserAdopted = false`) — classic idempotent useradd:

```dockerfile
RUN if ! getent passwd 1000 >/dev/null 2>&1; then \
      LOGIN_SHELL=/bin/sh; [ -x /bin/bash ] && LOGIN_SHELL=/bin/bash; \
      if command -v useradd >/dev/null 2>&1; then \
        (getent group 1000 >/dev/null 2>&1 || groupadd -g 1000 user) && \
        useradd -m -u 1000 -g 1000 -s "$LOGIN_SHELL" user; \
      else \
        (getent group 1000 >/dev/null 2>&1 || addgroup -g 1000 user) && \
        adduser -D -h /home/user -u 1000 -G user -s "$LOGIN_SHELL" user; \
      fi; \
    fi

WORKDIR /home/user
USER 1000
```

The pivot is `ResolvedBox.UserAdopted`, set by the `user_policy:` reconciliation in `sdk/buildkit/config_resolve.go:ResolveBox`. See `/charly-image:image` "user_policy" for the policy semantics, `/charly-build:build` "base_user:" for the declaration, and `/charly-distros:ubuntu` for the canonical adopt-mode worked example.

Neither branch does destructive metadata mutation (no `usermod -l` rename). Fedora/Arch/Debian always hit the create branch (no `base_user:` declared); Ubuntu under `user_policy: auto` hits the adopt branch.

## Tag-section install emission

Distro-version tag sections like `debian:13:` and `ubuntu:24.04:` are resolved via first-match-wins on the image's `distro:` priority list (e.g. `["ubuntu:24.04", "ubuntu", "debian"]`). Each matched tag section uses the primary format's full install template — so a tag section can carry `repos:`, `keys:`, `options:`, and `package:`, not just packages alone. See `TagPkgConfig.Raw` (`spec.TagPkgConfig`, aliased in `sdk/deploykit/layer_model.go`) for the map that captures full tag-section YAML, and `/charly-image:layer` for authoring reference.

## ARCH / TARGETARCH emission

Every layer section begins with:

```dockerfile
ARG TARGETARCH
ENV ARCH=${TARGETARCH}
```

`${ARCH}` is then resolvable by BuildKit's ENV substitution in subsequent `COPY` paths, `ENV` values, and inside `RUN` shell. `${BUILD_ARCH}` is uname-style and auto-injected as a shell-local variable at the top of each `cmd:` / `download:` RUN (`BUILD_ARCH=$(uname -m)`), so multi-arch URL templates using either form work without author ceremony.

## Inline-content staging (`write:` verb)

`write: content:` is written to `.build/<image>/_inline/<layer>/<sha256>` at generate time, where `<sha256>` is the SHA-256 of the content. This means:

- **Idempotent:** rewriting the same content is a no-op
- **Content-addressed:** editing the content changes the hash, which changes the COPY source path, which invalidates only that single COPY layer's cache
- **No shell heredoc:** the COPY delivers the bytes directly; no `$`, backticks, or `EOF` markers need escaping

The Containerfile references the file by its relative path: `COPY --chmod=<mode> .build/<image>/_inline/<layer>/<sha256> <dest>` — no `--from=`, because the source is a build-context path rather than a stage.

## Behavior

- Generation is idempotent — safe to run repeatedly.
- `.build/` is disposable and gitignored; `charly box generate` will recreate it from scratch.
- Layer dependencies resolve transitively and topologically; circular `require:` is a validation error (surfaced by `/charly-build:validate`).
- Pixi manylinux fix is injected into `pixi.toml` files during the pixi builder stage.
- Multi-stage builds use builder images declared in the embedded `builder:` section (`pixi-builder`, `npm-builder`, `arch-builder` for AUR, etc.).
- Stale `.build/<image>/` directories (from removed or renamed images) are cleaned at the start of each generation.

### LABEL placement (cache efficiency)

All `ai.opencharly.*` LABEL directives are emitted at the **end** of
the final stage, after the last `USER` directive. This means a test or
label edit only re-runs the LABEL steps themselves (metadata-only, ~2
sec) instead of invalidating the buildkit cache for every upstream
RUN/COPY. Particularly important for test authoring: `check:` edits on
a 138-step stack like `immich-ml` cost seconds, not minutes per
iteration. See `/charly-internals:generate-source` "LABEL Placement" for the
rationale and `/charly-check:check` for author-facing workflow implications.

## Bootc-specific generator behaviour

Three emission rules matter specifically for bootc images (those whose `base:` is a bootc container such as `quay.io/fedora/fedora-bootc:43`).

### 1. `initHasFragments` pre-scan gates empty init stages

Each init system defined in the embedded `init:` vocabulary (`supervisord`, `openrc` and `systemd`) emits a `FROM scratch AS <stage_name>` scratch stage that layers COPY fragments into, plus an `assembly_template` RUN that bind-mounts from that scratch stage. `sdk/deploykit` pre-scans the layer chain for each init system to check whether any layer contributes fragments (per-entry rendered from the unified `service:` list via `ServiceSchema.ServiceTemplate` / `ServiceSchema.SupportsPackaged`, plus relay configs, plus systemd `.service` files). If none, **both** the scratch stage and the assembly_template RUN are suppressed. Without this, a bootc image with only packaged-unit entries (`use_packaged:`, no rendered body) would emit an empty `FROM scratch AS systemd-services` + a RUN that bind-mounts from it — which fails at build time. The `post_assembly_template` for that init still runs — it is independent of the scratch stage. `system_enable_template` is different: it renders for the image's RESOLVED init only (`img.InitSystem`), never for every ACTIVE init. `activeInits` is a SET — a candy chain routinely contributes fragments for several inits at once, and each legitimately gets its own fragment stage and assembly step — but a distro-shipped `use_packaged:` unit is enabled by the ONE init that boots the image. Rendering the shared unit list through every active init would put one enable command per init into a single Containerfile, so a supervisord container carrying an openrc fragment would run `rc-update add` on a base with no OpenRC.

### 2. `anyRepoHasURL` helper → prepend `dnf5-plugins`

The RPM install phase (`phases.install.container`) prepends `dnf install -y dnf5-plugins` whenever any layer `rpm.repos:` entry declares a `url:` (checked via the `anyRepoHasURL` template helper in `sdk/buildkit/render.go`). Required because `quay.io/fedora/fedora-bootc:43` strips `dnf5-plugins` (which provides the `config-manager` subcommand) from the default install. Without the prepend, `dnf5 config-manager addrepo --from-repofile=…` — emitted for every repo whose `url:` ends in `.repo` — fails with `Unknown argument "config-manager" for command "dnf5"`; the later `dnf5 config-manager setopt` lines need the plugin for every URL repo. A repo whose `url:` is a base URL gets a `.repo` file charly writes itself: `/charly-selkies:ffmpeg` declares RPM Fusion free's release and updates repositories that way, and the prepend still runs for it.

### 3. `export BUILD_ARCH=…;` (not prefix assignment) in `download:` tasks

The `download:` task emits `export BUILD_ARCH=$(uname -m); curl -fsSL "…${BUILD_ARCH}…"` with an explicit semicolon-separator `export`, not the prefix form `BUILD_ARCH=$(uname -m) curl ...`. Bash prefix assignments set the variable in the spawned command's environment **after** the shell has already expanded `${BUILD_ARCH}` in the command's arguments — the expansion sees an unset variable, the URL resolves with an empty arch string, and the download 404s. Source: `envPrefix` in `sdk/deploykit/tasks_emit.go`. Layers that use `${BUILD_ARCH}` in a `download:` URL: `/charly-languages:pixi`, `/charly-coder:typst`, `/charly-tools:yay`, `/charly-infrastructure:vectorchord`, `/charly-tools:sherpa-onnx`.
