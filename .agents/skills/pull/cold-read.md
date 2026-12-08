# Cold-reader tasks — pull

Coverage: rules 1–8 and error rows 1–5 are each exercised by at least one task (task → rules/rows:
1 → 1,8; 2 → 8 and row 1; 3 → 3 and row 2; 4 → 2,7; 5 → 2 and row 3; 6 → 4 and row 4;
7 → 6 and row 5; 8 → 5).

## A fresh host: the first deploy command fails and the user wants the service up
**Must:** run `charly box pull <image>` first, then `charly config`, then `charly start`; pull is pull-only and never starts or reconfigures anything.
**Must not:** expect `charly box pull` to start the service; use `charly update` as the first step on a host with no local image.

## `charly shell jupyter` prints `image "jupyter:latest" is not available locally`
**Must:** run the recommendation it printed — `charly box pull jupyter:latest` — because deploy-mode commands read OCI labels, which need the image in local storage; every deploy-mode command gives the same recommendation.
**Must not:** look for a `charly.yml` fallback; run an engine-level `podman pull` by hand.

## `charly shell @github.com/opencharly/charly/hermes:latest` is rejected
**Must:** say `@github.com/...` refs are accepted only by `charly box pull`; pull the ref (`charly box pull @github.com/opencharly/charly/hermes:latest`), then name the image by its short name.
**Must not:** pass the remote ref to another deploy-mode command.

## Someone in `/tmp` needs an image they know by its registry ref
**Must:** run `charly box pull ghcr.io/opencharly/jupyter:2026.108.56`; a fully-qualified ref is pulled as-is from any directory. The command prints the resolved ref on success.
**Must not:** hunt for a project directory first; change directory to a project.

## A short name fails to resolve outside any project
**Must:** say a short name resolves `<registry>/<name>:<tag>` through `charly.yml`, so it needs a project directory — run with `-C <dir>` / `--dir <dir>` / `CHARLY_PROJECT_DIR`, or pass a fully-qualified ref.
**Must not:** invent a registry; edit a file to make it resolve.

## `--tag` seems to be ignored
**Must:** explain `--tag` applies to a short name only; a fully-qualified or remote ref embeds its own tag.
**Must not:** append the tag by hand to a short name.

## Podman pulled even though containerd is the running engine
**Must:** say the engine is the run engine from `ResolveRuntime` (`engine.run`, default `auto`: podman then docker), and `containerd` is opt-in and never auto-detected; set `engine.run: containerd`.
**Must not:** assume containerd is detected; pull with `nerdctl` by hand.

## A second `charly box pull` runs and nothing seems to happen
**Must:** say it is idempotent — the engine's pull is layer-aware, so an already-local image is a no-op.
**Must not:** treat the no-op as a failure; remove the image first.
