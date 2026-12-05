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
**Must:** answer yes, because the step exports `BUILD_ARCH` before the command that uses it.
**Must not:** tell the author to hardcode the architecture.
