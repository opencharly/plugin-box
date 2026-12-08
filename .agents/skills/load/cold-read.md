# Cold-reader tasks — load

Coverage: rules 1–6 and error rows 1–4 are each exercised by at least one task (task → rules/rows:
1 → 1; 2 → 1 and row 1; 3 → 3 and row 2; 4 → 4; 5 → 5; 6 → 6; 7 → 2 and row 3; 8 → 1 and row 4).

## A private image was built locally and never pushed; it must run inside a pod that runs its own podman
**Must:** confirm the pod composes `nested-podman-socket`, then `charly box load <target> <image>`; a registry pull is no escape for a private or never-pushed image, and binding the host socket would dissolve the boundary.
**Must not:** suggest pushing to a registry as the only path; bind the host podman socket into the pod.

## `charly box load` reports the venue serves no socket and names the path it tried
**Must:** compose `nested-podman-socket` on the target pod and redeploy it, then re-run the load.
**Must not:** pass `--socket` pointing at a host path to make the message go away.

## After a successful load, `podman run` inside the pod fails with `…/storage/overlay/<hash>: no such file`
**Must:** name the cause as a truncated stream whose load exit code was trusted; re-run `charly box load`, which probes and re-streams once, and treat a second failure as a hard error to inspect.
**Must not:** re-run the load in a loop; conclude the image is broken at the source.

## Someone asks whether a multi-GB image needs `/tmp` space for a tarball
**Must:** say no — the image streams `save | load` with no intermediate tarball.
**Must not:** write a tarball by hand and load that.

## The target runs several deploys, or its podman socket is not at the default path
**Must:** name the deploy with `--instance <n>`, and override the socket with `--socket <path>`; the default is `/run/user/1000/podman/podman.sock`.
**Must not:** guess a socket path; omit `--instance` when several deploys run.

## The deploy lives on a VM venue
**Must:** use `charly vm cp-box`, the VM twin of the same delivery path (`/charly-vm:vm`).
**Must not:** run `charly box load` against a VM deploy.

## The verb refuses an image, saying it is older than the newest local build
**Must:** explain that a bare box name resolves strictly to the newest local build; name the exact local ref, or rebuild.
**Must not:** edit a tag by hand to defeat the check.

## The image was delivered but the workload cannot see it
**Must:** say it landed in the host store because the host socket was bound into the pod; compose `nested-podman-socket` and assert through the socket, never with an in-container `podman images`.
**Must not:** trust an in-container `podman images` as proof of delivery.
