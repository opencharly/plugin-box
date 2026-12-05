# The embedded build vocabulary and the build flow

## Build Config (the embedded build vocabulary)

Containerfile generation is driven by the build vocabulary (`distro:` / `builder:` / `init:` /
`resource:`). The DEFAULT vocabulary is EMBEDDED in the `charly` binary (`charly/charly.yml`,
`//go:embed` — the single embedded default config, plain node-form YAML parsed by the
same unified loader as any project `charly.yml`) and
merged as the lowest-priority base — a project needs
no build vocabulary of its own. A project EXTENDS or OVERRIDES it by declaring its own
`distro:`/`builder:`/`init:`/`resource:` entries inline in `charly.yml` or in an imported
vocabulary file (project-wins; the former `defaults.format_config:` field is gone).

The embedded `charly/charly.yml`'s build vocabulary has three top-level sections:

- **`distro:`** — Per-distro bootstrap commands (package manager setup, cache mounts, repo management), optional `base_user:` declaration (what uid-1000 account the upstream base image ships), and package format templates (how `rpm:`, `pac:`, `deb:` sections in charly.yml become `RUN` steps). Each format has `install`, `repos`, `copr`, `modules`, and `options` templates.
- **`builder:`** — Multi-stage builder patterns (pixi, npm, cargo, aur). Each builder has `build_stage` and `copy_stage` templates that generate the appropriate `FROM builder AS ...` and `COPY --from=...` steps.
- **`init:`** — Init system definitions (supervisord, systemd) including detection rules, fragment templates, entrypoint commands, and service management commands. Optional — images can omit this if they don't need an init system.
- **`resource:`** — Host-resource arbitration vocabulary: maps an arbitration token (the name a VM claimant uses in `requires_exclusive:`, a POD bed in `requires_shared:` — REFCOUNTED, many concurrent claimants — and a holder in `preemptible.holds:`) to an optional hardware selector. A `gpu:` selector (`resource: {nvidia-gpu: {gpu: {vendor: "0x10de"}}}`) lets `charly vm create` AUTO-ALLOCATE the matching PCI `<hostdev>` for a GPU-requiring VM (detect → persist into the per-host `instance.yml` → inject) — or FAIL HARD when no matching card is present. The selector lives in YAML, never hardcoded in Go: adding a resource is a config edit. Optional + additive (configs without it load unchanged). See `/charly-internals:disposable` "shared axis" and "resource-arbitration axis", `/charly-vm:vm` "GPU passthrough", `/charly-core:deploy` `requires_exclusive` / `requires_shared`.

All sections use Go `text/template` syntax with access to layer config data. Source: `sdk/buildkit/format_config.go` (the distro/builder type aliases, including `DistroDef = spec.ResolvedDistro` with its `BaseUser`), `sdk/buildkit/init_config.go` (`InitConfig = spec.InitConfig`), `sdk/buildkit/render.go` (`RenderTemplate` — the former `charly/format_config.go`/`init_config.go`/`format_template.go` are DELETED, K-wave 2).

### `base_user:` — declaring a pre-existing base-image account

`base_user:` handles upstream base images that ship a pre-existing uid-1000 account (e.g. Ubuntu 24.04's `ubuntu:ubuntu`). Declare it under the distro when the upstream base image ships a uid-1000 account; leave it out otherwise.

```yaml
distro:
  ubuntu:
    inherits: debian
    base_user:
      name: ubuntu
      uid: 1000
      gid: 1000
      home: /home/ubuntu
    # ... bootstrap inherited from debian
```

All four fields (`name`, `uid`, `gid`, `home`) are required when the block is present. Inherited across distro inheritance chains — if the child has no `base_user:` but the parent does, the child inherits it (see `ResolveInherits` in `spec/spec/distro_config_methods.go`).

Consumed by the `user_policy:` reconciliation in `sdk/buildkit/config_resolve.go:ResolveBox` — see `/charly-image:image` "user_policy" for the three-value policy (`auto` / `adopt` / `create`) and the decision matrix.

No `base_user:` is declared for Fedora, Arch, or Debian (their canonical base images ship no pre-existing uid-1000 account). Add one in your project's `charly.yml` build-vocabulary override if you're basing on a distro-cloud variant that DOES ship one (e.g. `debian:13-cloud`).

### `version:` — the canonical distro version (for VM per-version reach)

Each distro may declare a canonical `version:` (`distro.debian.version: "13"`, `distro.ubuntu.version: "24.04"`, `distro.fedora.version: "43"`; arch/cachyos are rolling and omit it). It is the single source for synthesizing the most-specific-first tag chain `[<distro>:<version>, <distro>]` on a target that carries only a bare distro name — a `target: vm` deploy, where no image-authored `distro:` tag supplies the version. `syntheticVmBox` + the `distroTagChain` helper consume it so a VM deploy of an ubuntu guest reaches per-version `distro:` sections (e.g. `ubuntu-24.04`) exactly like an image build does. Inherited child-wins via `resolveInherits` (cachyos inherits arch → stays version-less). Image builds carry the version in their own `charly.yml` `distro:` tags and don't need it. See `/charly-image:layer` "Package Surface" and `/charly-internals:install-plan`.

### The `builder:` name in two places

`builder:` appears in both the embedded build vocabulary (top-level section) and `charly.yml` (the per-image map). They share the name on purpose — both maps key on the same slot (the build-type name, e.g. `pixi`, `npm`, `cargo`, `aur`):

- the embedded build vocabulary's `builder.pixi` — **definition**: detection rules, stage template, cache mounts for the pixi builder.
- `charly.yml` `builder.pixi` — **selection**: which image (e.g. `fedora-builder`) to use as the pixi builder for this image.

An image's effective builder map resolves as: `box.builder[type]` → `base_box.builder[type]` → `""`. Self-references (a builder image pointing at itself) are filtered automatically.

### Why one file, not three

The embedded build vocabulary was unified from three former files (`distro.yml` + `builder.yml` + `init.yml`) because they were always resolved together through the same `format_config:` ref. One file → one loader (`LoadBuildConfigForBox`) → three in-memory configs (`DistroConfig` / `BuilderConfig` / `InitConfig`) — the internal split is preserved, only the YAML surface is unified. The `init:` section is optional (absent = no init system); `distro:` and `builder:` are required.

## Containerfile Generation

`charly box build` runs `charly box generate` internally. You can also run it standalone to inspect generated Containerfiles:

```bash
charly box generate                          # Write .build/ (Containerfiles)
charly box generate --tag v1.0.0             # Override CalVer tag
cat .build/my-image/Containerfile    # Inspect generated output
```

## Build Flow

1. Run `charly box generate` internally (produces Containerfiles in `.build/`)
2. Resolve runtime config (there is no build-engine selection: BuildKit is the builder)
3. Resolve image build order (dependency ordering, grouped by level)
4. Filter to requested images (and their base dependencies)
5. For each level: build images in parallel (up to `--concurrency` at once)
6. After all builds: `charly box merge --all` (if `merge.auto` enabled, skipped for `--push`)
