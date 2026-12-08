---
name: inspect
description: |-
  Image inspection showing resolved configuration as JSON — `charly box inspect`, viewing image configuration, querying image metadata.
---

# inspect — an image's resolved configuration as JSON

## When to load

Before you read an image's resolved configuration — its base, candy order, ports, platforms,
registry, tags, builder map or declared volumes — or when a script needs one field of it. This
skill is `/charly-build:inspect`; the family overview is `/charly-image:image`.

## Rules that never bend

1. **Inspect reads the build-mode envelope only.** Every `--format` value (`ports`, `volumes`,
   `candy`, `base`, `builder`, …) is derived from `charly.yml`, never from a running deployment,
   so the output is the authored image and not a host's state.
2. **`--format bind_mounts` is the one exception, and it is display-only.** It reads the per-host
   deploy overlay that `charly config --bind <volume>` writes, prints `name`/`host`/`type` per
   row, and never feeds an OCI label or build-mode state; the container path lives in the image's
   layer label.
3. **A list or map `--format` prints one entry per line**, so its output composes in a script.
4. **`--include-disabled` inspects an `enabled: false` image** without flipping authored config.
5. **`builder` resolves image → base; `builds` is declared, not inherited.** `builder` maps a
   build type to the builder image the chain declares for it; `builds` lists only the builder
   capabilities the image itself declares.
6. **The project is resolved from the working directory.** Override with `-C <dir>`,
   `--dir <dir>` or `CHARLY_PROJECT_DIR=<dir>`.

## The procedure

1. Enumerate first when you do not know the name: `charly box list boxes` (`/charly-build:list`).
2. Print the whole resolved configuration:

   ```sh
   charly box inspect fedora
   ```

3. Take one field for a script:

   ```sh
   charly box inspect jupyter --format endpoints
   charly box inspect sway-browser-vnc --format base
   charly box inspect arch --format builder
   charly box inspect fedora-builder --format builds
   ```

4. Inspect a disabled image: `charly box inspect <image> --include-disabled`.

   The JSON carries `name`, `base`, `candy`, `ports`, `platforms`, `registry`, `tags`,
   `builder`, `builds`, `volumes`, `distro` and `build`; `candy` is the ordered list of layers
   applied, and `ports` collects every candy's exposed port.

## When it goes wrong

| Symptom | Cause | The ONE action |
|---|---|---|
| `--format <name>` prints nothing | `<name>` is not a field of the resolved JSON | Print the whole config and read the field's real name from the list above |
| A `bind_mounts` row has an empty `host` | No deploy-time backing is declared for that volume | Declare it with `charly config --bind <volume>` (`/charly-core:charly-config`) |
| The output names a different project | `charly.yml` was resolved from another directory | Re-run with `-C <dir>`, `--dir <dir>` or `CHARLY_PROJECT_DIR=<dir>` |
| `builder` has no entry for a type the image needs | Builders resolve image → base, and the chain declares none for that type | Declare `build:` for the type on the image or a base (`/charly-build:build`) |

## References

- `/charly-image:image` — the family overview and `charly.yml` composition.
- `/charly-image:layer` — the layer fields the output reflects.
- `/charly-build:list` — enumerate images before inspecting one.
- `/charly-build:validate` — validate before relying on the resolved configuration.
- Siblings: `/charly-build:build`, `/charly-build:generate`, `/charly-build:merge`,
  `/charly-build:new`, `/charly-build:pull`.
