---
name: pull
description: |-
  Fetch an image from its registry into local container storage so deploy-mode commands can read its OCI labels — `charly box pull`, the ErrImageNotLocal error, fetching by short name / fully-qualified ref / @github.com remote ref.
---

# pull — fetch an image into local storage

## When to load

Before a deploy-mode command reports that an image is not available locally, on a fresh host, or
when you need an image's OCI labels in local storage without starting anything. This skill is
`/charly-build:pull`; the family overview is `/charly-image:image`, and rolling a RUNNING service
to a new image is `/charly-core:charly-update`.

## Rules that never bend

1. **Pull-only.** It fetches the image into the local engine's storage; it never starts,
   configures or restarts a service — that is `charly update`'s job.
2. **Three input forms.** A short name (`jupyter`) resolves `<registry>/<name>:<tag>` through
   `charly.yml` and needs a project directory; a fully-qualified ref
   (`ghcr.io/opencharly/jupyter:2026.108.56`) is pulled as-is from anywhere; an `@github.com/...`
   ref downloads and caches the repo, reads its `charly.yml`, then pulls the registry ref
   declared there.
3. **`@github.com/...` refs are accepted ONLY here.** Deploy-mode commands (`charly shell`,
   `charly start`, `charly config`, `charly alias add`, …) reject them with a message pointing at
   this verb.
4. **`--tag` applies to a short name only**; a fully-qualified or remote ref embeds its own tag.
5. **Idempotent.** A second pull with the image already local is a no-op — the engine's pull is
   layer-aware.
6. **The engine is the run engine from `ResolveRuntime`** (`engine.run`, default `auto`: podman
   then docker; `containerd` is opt-in and never auto-detected).
7. **On success it prints the resolved ref**, one line to stderr.
8. **Deploy-mode commands read OCI labels**, not `charly.yml` alone; an image absent from local
   storage makes that read fail, and the CLI renders the recommendation
   `Run 'charly box pull X' to fetch it first` — the same for every deploy-mode command.

## The procedure

1. Pull by short name inside a project, optionally at a tag:

   ```sh
   charly box pull jupyter
   charly box pull jupyter --tag 2026.108.1
   ```

2. Pull a fully-qualified ref from any directory:

   ```sh
   charly box pull ghcr.io/opencharly/jupyter:2026.108.56
   ```

3. Pull the image a remote project declares (the tag defaults to the repo's latest git tag):

   ```sh
   charly box pull @github.com/opencharly/charly/jupyter:2026.108.56
   charly box pull @github.com/opencharly/charly/jupyter
   ```

4. On a fresh host, then configure and start:

   ```sh
   charly box pull jupyter
   charly config jupyter
   charly start jupyter
   ```

   A short name resolves `charly.yml` from the working directory; override with `-C <dir>`,
   `--dir <dir>` or `CHARLY_PROJECT_DIR=<dir>`. Fully-qualified and `@github.com/...` refs need
   no project directory.

`pull` is the prerequisite; `update` is the refresh: pull once to seed local storage, then
`charly update <image>` every time you bump the version.

## When it goes wrong

| Symptom | Cause | The ONE action |
|---|---|---|
| `Error: image "X" is not available locally. Run 'charly box pull X' to fetch it first` | A deploy-mode command needed OCI labels and the image is absent | Run the command it printed |
| A deploy-mode command rejects an `@github.com/...` ref | Those refs are accepted only by `charly box pull` | Pull the ref, then name the image by its short name |
| `charly box pull jupyter` cannot resolve a registry and tag | A short name is resolved through `charly.yml` | Run it in the project (`-C` / `--dir` / `CHARLY_PROJECT_DIR`), or pass a fully-qualified ref |
| `--tag` appears to have no effect | The ref carries its own tag | Use a short name when `--tag` should apply |
| Podman pulled although containerd is running | `containerd` is opt-in and never auto-detected | Set `engine.run: containerd` |

## References

- `/charly-image:image` — the family overview and project-directory resolution.
- `/charly-build:inspect` — print the resolved ref from `charly.yml` without pulling.
- `/charly-core:charly-update` — pulls, seeds and restarts a running service.
- `/charly-core:deploy` — the `charly.yml` overlay applied on top of the labels `pull`
  materializes.
- `/charly-internals:go` — the `ErrImageNotLocal` / `EnsureImage` seam and its source locations.
- Siblings: `/charly-build:build`, `/charly-build:list`, `/charly-build:validate`.
