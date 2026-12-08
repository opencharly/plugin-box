---
name: load
description: |-
  When a locally-built image must reach the NESTED podman store inside a running pod (a candybox running its own containers). `charly box load <target> <image>` — the container twin of `charly vm cp-box`.
---

# load — deliver an image into a pod's nested store

## When to load

Before you need an image inside a pod that runs its own rootless podman (a candybox composing
`container-nesting`), so the workload there can start it from a store that is genuinely separate
from the host's. This skill is `/charly-build:load`; the family overview is `/charly-image:image`,
and on a VM venue the twin verb is `charly vm cp-box` (`/charly-vm:vm`).

## Rules that never bend

1. **The target pod composes `nested-podman-socket`.** That composition
   (`/charly-distros:nested-podman-socket`) serves the nested podman's API socket at uid 1000 and
   declares the named volume at `/run/user/1000` that makes it possible; without it the verb
   reports that the venue serves no socket and names the path it tried.
2. **`<target>` is the running deploy, never the box.** `<image>` is either an explicit local ref,
   used exactly as authored — naming a tag IS the choice — or a bare box name, which resolves to
   the newest local BUILD and refuses an image older than it.
3. **The transfer is never trusted on the load exit code.** `podman load` can exit 0 on a
   truncated stream, registering an image whose overlay layers are incomplete. So the idempotency
   skip fires only for a present ref that is verified intact, the image is probed after a load,
   and on the overlay-corruption signature it is dropped and re-streamed once — a second failure
   is a hard error, never a broken image shipped silently.
4. **The stream is `save | load` with no intermediate tarball.** Nothing touches disk, which
   matters because a multi-GB image does not fit in a size-limited `/tmp`.
5. **The socket is `/run/user/1000/podman/podman.sock`.** `--socket <path>` overrides it,
   `--as <stable-ref>` tags the image in the venue store, and `--instance <n>` names the deploy
   when the target runs several.
6. **On a VM venue the verb is `charly vm cp-box`.** Both are bindings of one shared delivery
   path.

## The procedure

1. Confirm the target pod composes `nested-podman-socket` (`/charly-distros:nested-podman-socket`).
2. Deliver the image:

   ```sh
   charly box load <target> <image>
   charly box load <target> <image> --as <stable-ref>
   charly box load <target> <image> --socket <path>
   charly box load <target> <image> --instance <n>
   ```

3. Read the stage line — it distinguishes a transfer from a skip:

   ```
   box load: streaming localhost/my-image:latest into venue storage (save | load)...
   box load: localhost/my-image:latest is now in venue storage (verified intact)
   box load: venue already has localhost/my-image:latest (verified intact) — skipping transfer
   ```

4. Prove it with the R10 bed `check-boxload-pod` — a `disposable: true` deploy in the project's
   own `charly.yml` that delivers a host image and asserts, THROUGH the socket, that the image is
   there; a plain in-container `podman images` would pass even if the image went to the wrong
   store.

A registry pull is no escape when the image is private or was never pushed, and binding the
host's podman socket into the pod dissolves the nesting boundary — its containers would land in
the HOST store. Local delivery through this verb is the charly-native path.

## When it goes wrong

| Symptom | Cause | The ONE action |
|---|---|---|
| The verb reports the venue serves no socket and names the path it tried | The target pod does not compose `nested-podman-socket` | Compose it and redeploy the pod (`/charly-distros:nested-podman-socket`) |
| A `podman run` inside the pod fails with `…/storage/overlay/<hash>: no such file` | A truncated stream registered an image with incomplete layers, and the load exit code was trusted | Re-run `charly box load` — it probes and re-streams once; a second failure is a hard error, so inspect the stream rather than retrying blind |
| The verb refuses an image as older than the newest local build | A bare box name resolves strictly to the newest build | Name the exact local ref, or rebuild |
| A delivered image is invisible to the workload | It landed in the host store, because the host socket was bound into the pod, instead of the nested store | Compose `nested-podman-socket`; assert through the socket, never with an in-container `podman images` |

## References

- `/charly-distros:nested-podman-socket` — the socket-serving candy and the volume that makes it
  possible.
- `/charly-vm:vm` — the VM-venue twin, `charly vm cp-box`.
- `/charly-check:check` — the R10 bed shape `check-boxload-pod` is authored with.
- Siblings: `/charly-build:build`, `/charly-build:pull`, `/charly-build:inspect`.
