## A check bed must test the charly being developed, not the published release
**Must:** build the bed's images with `charly box build <box> --dev-local-pkg`.
**Must not:** use `--dev-local-pkg` for a production build; install the published package and call it the in-development one.

## A teammate wants to pin a box's base to `:latest` so it always picks up the newest build
**Must:** refuse; say charly tags carry the CalVer and are never `:latest`.
**Must not:** add a `:latest` tag; push a float tag.

## Right after `charly box build`, a reload fails with `image not known`
**Must:** name an engine-level `image prune -a` as the cause; rebuild and prune only with `charly clean`.
**Must not:** run an engine-level prune again.

## A candy's scratch stage must rebuild although its install files did not change
**Must:** append a blank line to that candy's `charly.yml`, rebuild, then remove the line again.
**Must not:** use `git checkout -- <file>` to undo the bump; run an engine-level prune.

## A build on Fedora fails with `conflicting requests` naming `libavcodec-free`
**Must:** remove `ffmpeg-free` from the candy that installs it and make that candy `require:` the ffmpeg candy.
**Must not:** pass `--allowerasing`; add a second FFmpeg repository.
