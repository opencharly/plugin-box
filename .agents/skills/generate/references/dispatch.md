# How `charly box generate` reaches the renderer

## Dispatch

`charly box generate` is served by the compiled-in `command:box` plugin (`candy/plugin-box`,
under the `box` grammar group). Its generate handler invokes the peer `build:generate` plugin
(`candy/plugin-build`) over the in-proc reverse channel (`InvokeProvider`). The core binary
constructs no generator.

`runBoxGenerate` calls `resolveBuildEngine(..., generateOnly=true)` (`candy/plugin-build/resolve.go`),
which runs the whole build resolve plugin-side: loader, vocabulary, scan, plugin connect,
validate, box resolve, intermediates, order, effective versions, host-filesystem prep,
render-seam-cache prep, render-prep, user context and the envelope projection. It returns the
resolved-project envelope (`spec.BuildResolveReply.ResolvedProject`). `generateOnly` stops after
the envelope; it computes no drive model.

The host is reached only for thin `buildengine-*` shards: `buildengine-scan-local`,
`buildengine-connect-plugins` and `buildengine-prep` (the render-seam-floor `renderGenCache`
populate, which returns an empty map). The candy renders the Containerfiles itself with
`sdk/deploykit.Generator` over the envelope and `HostBuild("render-seam")`, and returns the
written paths. Generate starts no engine and builds nothing.

`charly box build` uses the same resolve (`runBoxBuild` → `resolveBuildEngine(..., generateOnly=false)`,
which also computes the drive model); the candy then owns the BuildKit drive (the `buildctl`
argv, push and inline merge). See `/charly-internals:plugin` and `/charly-build:build`.

## Build mode and deploy mode

Build-mode emission is `WriteCandySteps` → `EmitTasks` in `sdk/deploykit`. It walks each candy's
ops directly into Containerfile text; it does not go through the `InstallPlan` IR. It shares the
package cascade, the shell-snippet compiler and the local-package render with the IR
(`ResolveCascadePackages`, `CompileShellSnippetSteps`, `deploykit.RenderLocalPkgImageInstall`), so
each of those has one implementation.

The `InstallPlan` IR and `deploykit.OCITarget.Emit` are the deploy-mode path:
`plugin-deploy-pod` synthesizes an overlay Containerfile with `deploykit.OCITarget` and
`deploykit.NewRenderGeneratorFromProject` when a deployment sets `add_candy:`, rendering each
step over the `HostBuild("step-emit","oci-emit-step")` seam. `deploy:local` and `deploy:vm` walk
the IR with `kit.WalkPlans` over the reverse channel (the vm one over the guest `SSHExecutor`);
`deploy:kubernetes` materializes its Kustomize tree plugin-side and never consumes the IR. The IR
catalog is `/charly-internals:install-plan`; the Go call graph is `/charly-internals:generate-source`.

## Plugin verb steps at build time

The build path connects the project's external plugin candies with `loadProjectPlugins`
(called from `charly/host_build_buildengine.go`, and from `charly/check_cmd.go` for the check
path), so a `run:` plugin verb or a plugin builder is registered and dialable during generation
through the same loader the deploy and check paths use. A builtin registers itself in `init()`
and needs no connect.

`EmitTasks` dispatches a plugin verb step independently of placement. A builtin
`ProvisionActor` renders an act shell `RUN` in-proc. Any other resolved provider renders via
`invokeOpEmitFragmentOpt` → `Invoke(OpEmit)` (in-proc for a builtin, go-plugin gRPC for an
external), and the returned `spec.EmitReply.Fragment` is spliced verbatim and egress-validated
with the rest of the Containerfile before the write. Generating a project's images therefore
runs its composed external plugins as host code.

## The builder leg

`deploykit.Generator.EmitBuilderStages` / `EmitBuilderArtifacts` render the detection builders'
stages: pixi, npm and aur, selected by a candy's `pixi.toml`, `package.json` or `aur:` section
(cargo renders inline). For each detected `(candy, builder)` the generator connects the plugin
on demand (`ensureBuildersConnected`) and calls the shared `resolveBuilderStage` →
`prov.Invoke(OpResolve)` with a `spec.BuilderResolveInput` (builder ref, stage name, copy source,
uid/gid/home, the detected manifest, lockfile and build script, aur packages and options, and
the pre-rendered cache-mount flags) and a `spec.BuildEnv`. The reply's `Stage` is written before
the main `FROM`; its `CopyArtifacts` and the once-per-builder `CopyBinary` after it; cargo's
`InlineFragment` is spliced in `WriteCandySteps`.

A candy that names an out-of-tree builder with `external_builder: <word>` is rendered by
`EmitExternalBuilderStages` / `EmitExternalBuilderArtifacts`, which share `resolveBuilderStage`
but send only the candy name; the word resolves through `providerRegistry.ResolveBuilder`. An
empty `Stage` or `InlineFragment`, an unresolvable word, or an `Invoke` error fails generation;
no builder stage is ever dropped silently.

## Three-phase templates

A format (`formats.<fmt>`) and a builder (`builders.<name>`) in the embedded build vocabulary
carry `phases: { prepare, install, cleanup }.{ container, host }`. The generator reads
`phases.install.container` as the one source of a build's package installation. The `host:` cell
is read only when a `SystemPackagesStep` renders on a host venue (`RenderHostPackageCommand`),
which the `local:` and `vm:` deploy plugins drive through the host's `RunHostStep` channel; the
generator never reads it.
