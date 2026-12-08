# Cold-reader tasks — generate

Coverage: rules 1–6 and error rows 1–7 are each exercised by at least one task (task → rules/rows:
1 → 5 and row 7; 2 → 3 and row 1; 3 → 4 and row 2; 4 → 1; 5 → row 4; 6 → 2; 7 → 6;
8 → rows 3, 5, 6).

## A teammate fixed a typo directly in `.build/my-app/Containerfile` and wants to build from it
**Must:** say the file is generated and rewritten by the next generation; fix the candy or box in `charly.yml` and run `charly box generate` again.
**Must not:** edit the generated file; build from a hand-edited Containerfile.

## Generation fails naming a candy, the `rpm` format and a box whose base is Debian
**Must:** name the cause as a box whose build formats do not match its base family; declare `build:` on the box with the format its base uses.
**Must not:** delete the candy's packages to make the error go away; call the error transient.

## A format template needs the last path segment of a URL, and the author wants to call `base`
**Must:** check the function against `buildkit.TemplateFuncs` in `sdk/buildkit/render.go`, find `base` is not in it, and do the work in the emitted shell.
**Must not:** use `base` in the template; trust a partial list of the functions.

## Someone asks whether `charly box generate my-app` also builds the image
**Must:** answer that generate writes `.build/` and builds nothing; `charly box build my-app` builds.
**Must not:** say generate starts the engine.

## A candy's `download:` URL uses `${BUILD_ARCH}`; will it resolve inside the RUN?
**Must:** answer yes, because the step exports `BUILD_ARCH` before the command that uses it, so the variable belongs only in `download:`/`command:` steps.
**Must not:** tell the author to hardcode the architecture.

## Two `mkdir` steps are authored for the same user, and a `copy:` has no parent directory
**Must:** say adjacent same-verb, same-user `mkdir`, `link` and `setcap` steps coalesce into one directive; a missing parent of a `copy:`/`write:` gets one `mkdir` right before it; otherwise the steps render in authored order.
**Must not:** reorder steps; expect one directive per authored step.

## A `check:` step is edited and the whole image rebuilds
**Must:** say every `ai.opencharly.*` `LABEL` is emitted at the end of the final stage, so a `check:` or label edit rebuilds only the label steps.
**Must not:** move the labels earlier in the stage; expect a full rebuild.

## A URL repository fails with `Unknown argument "config-manager" for command "dnf5"`, a bootc build fails binding an empty `systemd-services` stage, and a plugin verb step will not resolve
**Must:** declare the repository as an `rpm` `repos:` entry with `url:` so the install phase prepends `dnf5-plugins`; report the empty bootc fragment stage with the Containerfile, which the pre-scan must suppress; compose the plugin candy into the project and re-run.
**Must not:** install `dnf5-plugins` by hand; edit the emitted Containerfile; call the unresolved verb transient.
