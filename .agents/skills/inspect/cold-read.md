# Cold-reader tasks — inspect

Coverage: rules 1–6 and error rows 1–4 are each exercised by at least one task (task → rules/rows:
1 → 1,3; 2 → 1,2 and row 2; 3 → 4; 4 → 6 and row 3; 5 → 5 and row 4; 6 → row 1).

## A script needs every exposed port of an image, one per line
**Must:** run `charly box inspect <image> --format ports`; say the values are the authored `charly.yml` ports collected from all candies, not a running deployment's published mapping (that is `charly status`).
**Must not:** parse the whole JSON with an ad-hoc tool when `--format` prints one entry per line; substitute `charly status` output.

## Someone wants the host path behind a volume, and one volume shows no host
**Must:** run `charly box inspect <image> --format bind_mounts`; say it reads the per-host deploy overlay, its rows are `name`/`host`/`type`, and the container path lives in the image's layer label; declare the missing backing with `charly config --bind <volume>`.
**Must not:** claim `bind_mounts` comes from `charly.yml` like the other formats; expect a container path in its rows; edit an authored file to fake a host.

## A disabled image must be inspected without enabling it
**Must:** pass `--include-disabled`.
**Must not:** flip `enabled:` in the authored config.

## `charly box inspect` reports a different project's image
**Must:** name the working directory as the resolver and re-run with `-C <dir>`, `--dir <dir>` or `CHARLY_PROJECT_DIR=<dir>`.
**Must not:** edit a file in place to compensate.

## A teammate expects a base's builder to appear for a type the image does not declare
**Must:** explain that `builder` resolves image → base while `builds` lists only the capabilities the image itself declares, so nothing is inherited; declare `build:` for the type on the image or a base.
**Must not:** say `builds` is inherited from the base.

## `charly box inspect <image> --format foo` prints nothing
**Must:** say `foo` is not a field of the resolved JSON and print the whole config to read the real name.
**Must not:** conclude the image is broken.
