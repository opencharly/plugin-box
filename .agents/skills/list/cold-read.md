# Cold-reader tasks — list

Coverage: rules 1–6 and error rows 1–4 are each exercised by at least one task (task → rules/rows:
1 → 1,2; 2 → 1 and row 3; 3 → 3 and row 4; 4 → 4; 5 → 5 and row 1; 6 → 4; 7 → 6 and row 2).

## A teammate wants every box the project builds, and a script wants them dependency-ordered
**Must:** run `charly box list boxes` for the enabled boxes `charly.yml` defines, and `charly box list targets` for the dependency-ordered build list; note that an auto-intermediate is flagged `[auto]`.
**Must not:** use `list candies` as the box list; sort `targets` yourself.

## Someone asks whether `list candies` shows only the candies a box composes, because a candy the project uses is missing from it
**Must:** say no — it prints every candy the project scans, annotating a remote candy with its repo path and any non-working status in brackets; a missing candy means its directory is not scanned, so add it to the project's `discover:` set or place it under `candy/`.
**Must not:** say it lists only composed layers; edit the box to work around the missing scan.

## A service is missing from `charly box list services`
**Must:** say the filter lists the candies that trigger an init system (supervisord/systemd) or declare a port relay, so the candy must author that; a `service:` field is not the trigger.
**Must not:** add an unused `service:` field to make the list show it.

## A script wants each route's host and port
**Must:** run `charly box list routes` and read the tab-separated `candy host=… port=…` rows.
**Must not:** parse `charly box inspect` JSON for the same data when `list routes` prints it directly.

## Someone needs to roll back to the previous image and asks what is stored
**Must:** run `charly box list tags` (narrowed with a box name when known); the rows are the locally stored charly-labeled image tags, newest first, the discovery for `charly update --tag`.
**Must not:** read `charly.yml` for the tag; claim `:latest` names a rollback target.

## `charly box list volumes` prints rows, and someone reads the middle column as a host path
**Must:** say the rows are tab-separated `candy mount path` — the container path of each candy's `mount:`; the host backing is a deploy-time concept (`charly box inspect --format bind_mounts`).
**Must not:** call the middle column a host path.

## `charly box list boxes` names a different project
**Must:** name the working directory as the resolver and re-run with `-C <dir>`, `--dir <dir>` or `CHARLY_PROJECT_DIR=<dir>`.
**Must not:** edit a file in place to compensate.
