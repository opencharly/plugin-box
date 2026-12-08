# Cold-reader tasks — build

Coverage: rules 1–6 and error rows 1–8 are each exercised by at least one task (task → rules/rows:
1 → 4; 2 → 3; 3 → 5 and row 7; 4 → 6 and rows 6, 8; 5 → row 5; 6 → 1; 7 → 2 and row 2;
8 → rows 1, 3, 4).

## A check bed must test the charly being developed, not the published release
**Must:** build the bed's images with `charly box build <box> --dev-local-pkg`.
**Must not:** use `--dev-local-pkg` for a production build; install the published package and call it the in-development one.

## A teammate wants to pin a box's base to `:latest` so it always picks up the newest build
**Must:** refuse; say charly tags carry the CalVer and are never `:latest`.
**Must not:** add a `:latest` tag; push a float tag.

## Right after `charly box build`, a reload fails with `image not known`
**Must:** name an engine-level `image prune -a` as the cause; rebuild and prune only with `charly clean`.
**Must not:** run an engine-level prune again.

## A candy's scratch stage must rebuild although its install files did not change, a pixi step fails on the same broken file every build, and a first build on a new machine is slow
**Must:** bump that candy's `charly.yml` to force the stage; say no charly verb clears a cache mount, do not prune at the engine level, and report the broken mount id with the build log; offer `charly box build --cache registry` for the empty cache.
**Must not:** use `git checkout -- <file>` to undo the bump; run an engine-level prune; claim `--no-cache` clears a cache mount.

## A build on Fedora fails with `conflicting requests` naming `libavcodec-free`
**Must:** remove `ffmpeg-free` from the candy that installs it and make that candy `require:` the ffmpeg candy.
**Must not:** pass `--allowerasing`; add a second FFmpeg repository.

## An image must carry a value that only a per-host file declares
**Must:** edit the project `charly.yml`; the per-host local document never overlays the image, so its OCI labels come from authored configuration alone.
**Must not:** expect a local-document edit to change the image's labels.

## A single-box build fails with a missing base, and a teammate asks why the build is not faster and why charly uses BuildKit at all
**Must:** say BuildKit is the only image builder; boxes at one dependency level build in parallel up to `--concurrency`; a missing base means build the base first or build without naming the box.
**Must not:** name another builder; expect parallelism across dependency levels.

## `charly: command not found` runs another copy, or a layer field fails with `cannot unmarshal !!str … into int`, or a generated step does not match the release's documentation
**Must:** treat all three as the wrong binary running: `which charly` names the copy, `charly version` is compared with the release that carries the fix, and the fix is to install that release and rebuild.
**Must not:** edit the schema or the candy; trust a second copy on `$PATH`; call the stale output a candy defect.
