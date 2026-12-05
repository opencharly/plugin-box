# Build architecture: dispatch and emission

`charly box build` generates Containerfiles from `charly.yml` and the candy definitions, then
builds the boxes in dependency order with **BuildKit**, charly's only image builder. Boxes at
the same dependency level build in parallel, up to `--concurrency` at once.

## Mode purity

`charly box build` reads the project `charly.yml` only. `LoadConfig` in
`charly/loader_threaded.go` reads the PROJECT document and never merges the per-host local
document's overlay (there is no `MergeDeployOverlay` on this path), so OCI labels are baked from
authored configuration and never from local deploy-time overrides. `/charly-internals:go`
"Mode purity" states the invariant.

## Dispatch

- `BuildCmd.Run` computes the build tag, holds the build-activity retention lock, and dispatches
  through the compiled-in `build:box` plugin (`candy/plugin-build`) over the reverse channel. On
  return it runs the retention prune on the host. The host constructs no generator.
- The plugin's `runBoxBuild` → `resolveBuildEngine` (`candy/plugin-build/resolve.go`) runs the
  whole resolve on the plugin side: loader, vocabulary, scan, connect, validate, box resolve,
  intermediates, order, effective versions, host-filesystem prep, render-seam cache prep,
  render prep, user context, envelope projection and the drive model. It returns
  `spec.BuildResolveReply`: the resolved-project envelope and a serializable drive model (engine
  and platform, build order, per-image descriptors, resolved tunables), with no Containerfile
  content.
- The plugin **owns the BuildKit drive**: the build-order loop, the per-image build lock, the
  `buildctl` argv, the store bridge, push and the inline-merge gate. It imports only the sdk
  module.
- It reaches the host only for thin `buildengine-*` shards an sdk-only candy cannot hold:
  `buildengine-scan-local` (the local candy scan), `buildengine-connect-plugins` (registry
  plugin connect) and `buildengine-prep`. `buildengine-prep` stores a candy-scan-only generator
  for the render seam's reverse-channel consumers and returns an empty map. The host-filesystem
  prep runs on the plugin side (`runHostFSPrep` in `candy/plugin-build/host_prep.go`).
- The render drive is `sdk/deploykit.Generator`, driven by the candy over the envelope and
  `HostBuild("render-seam")` for the host-coupled render seams. `bake_plugin:` binaries are baked
  inline through `deploykit.EmitBakedPlugins`.
- `charly box generate` takes the same route: `build:generate` → `runBoxGenerate` →
  `resolveBuildEngine(..., generateOnly=true)`. `generateOnly` is a plugin-side parameter; the
  call returns after the envelope projection, the candy renders the `.build/` tree through
  `deploykit.Generator` and returns the written Containerfile paths. No engine runs.
- Other verbs (`charly box inspect`, `charly check`, …) fetch the resolved-project envelope
  through `InvokeProvider("build","project",OpResolve)`, the `build:project` word.

`/charly-internals:plugin` covers the `build` provider class and the reverse channel;
`/charly-build:generate` covers generation.

## Emission

- The build-mode Containerfile render is `sdk/deploykit.Generator.Generate` /
  `generateContainerfile`, driven by `candy/plugin-build` over the envelope and
  `HostBuild("render-seam")`. It drives `WriteCandySteps` → `EmitTasks` and walks each candy's
  operations directly into Containerfile text; it does not use the `InstallPlan` IR. It shares
  the package-cascade, shell-snippet and localpkg compiler helpers with the IR.
- The pod-overlay deploy path reaches `deploykit.Generator.EmitTasks` directly: the candy
  `plugin-deploy-pod` builds a `deploykit.OCITarget` and renders through
  `deploykit.NewRenderGeneratorFromProject`, with the per-step fragment over the
  `HostBuild("step-emit","oci-emit-step")` seam. `charly/` cannot hold a shim for it, because
  import purity (P16) keeps `charly/` from importing the sdk.
- The `InstallPlan` IR and `deploykit.OCITarget.Emit` are the deploy-mode path used by
  `charly deploy add`. The external `deploy:local` (`candy/plugin-deploy-local`) and `deploy:vm`
  (`candy/plugin-deploy-vm`) plugins walk the IR through `kit.WalkPlans` over the reverse
  channel, the VM one over the guest `SSHExecutor`. `deploy:kubernetes` (`candy/plugin-kube`)
  does not use the IR: it materializes its Kustomize tree on the plugin side
  (`materializeKustomize`, reaching `candy/plugin-k8sgen` over `verb:k8sgen` / `OpEmit`).
  `/charly-internals:install-plan` covers the IR and `/charly-internals:generate-source` the call
  graph.

## Three-phase templates

The embedded build vocabulary's format and builder definitions split each install operation
into `phases.{prepare, install, cleanup}.{container, host}`: three phases in two venues.
Build-mode emission reads the `container` cell and local deploys read `host`; the
`(install, container)` cell is the single source of truth for build-mode package installation.
`/charly-image:layer` "Service Declaration" describes the same split for init systems
(`init.<name>.service_schema`).
