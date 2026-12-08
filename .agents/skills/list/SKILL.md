---
name: list
description: |-
  List components from charly.yml and filesystem — `charly box list`, enumerating images, layers, build targets, services, routes, volumes, aliases.
---

# list — enumerate the project's boxes, candies and build targets

## When to load

Before you need a name — which boxes a project defines, which candies it scans, the order it
builds in, or which candies carry a service, a route, a mount or an alias — and before a script
iterates them. This skill is `/charly-build:list`; the family overview is `/charly-image:image`.

## Rules that never bend

1. **`boxes` and `candies` differ in extent.** `boxes` prints the enabled boxes `charly.yml`
   defines; `candies` prints every candy the project scans, annotating a remote candy with its
   repo path and any non-working status rung in brackets.
2. **`targets` is dependency-ordered**, with an auto-intermediate flagged `[auto]` — feed it to a
   build loop directly.
3. **`services` lists the candies that trigger an init system** (supervisord/systemd) or declare a
   port relay, never a field named `service:`.
4. **`routes`, `volumes` and `aliases` print one row per declaration**, tab-separated: route
   `candy host=… port=…`, mount `candy mount path`, alias `candy name command`.
5. **`tags` reads the container store, not `charly.yml`** — the locally stored charly-labeled
   image tags, newest first, optionally narrowed to one box; it is the rollback discovery for
   `charly update --tag`.
6. **The project is resolved from the working directory.** Override with `-C <dir>`,
   `--dir <dir>` or `CHARLY_PROJECT_DIR=<dir>`.

## The procedure

1. List the boxes, then the candies:

   ```sh
   charly box list boxes
   charly box list candies
   ```

2. Take the dependency-ordered build targets:

   ```sh
   charly box list targets
   ```

3. Filter by declaration:

   ```sh
   charly box list services
   charly box list routes
   charly box list volumes
   charly box list aliases
   ```

4. Find a tag to roll back to:

   ```sh
   charly box list tags
   charly box list tags <box>
   ```

## When it goes wrong

| Symptom | Cause | The ONE action |
|---|---|---|
| `list tags` prints nothing | No charly-built image tag is stored locally | Build the box first (`/charly-build:build`); only charly's CalVer tags are listed |
| The output names a different project | `charly.yml` and `candy/` were resolved from another directory | Re-run with `-C <dir>`, `--dir <dir>` or `CHARLY_PROJECT_DIR=<dir>` |
| A candy is missing from `list candies` | The directory is not scanned by the project's `discover:` | Add it to the project's `discover:` set or place the candy under `candy/` |
| `list services` shows no entry for a service you expect | The candy declares its service through an init system or a port relay, and neither is set | Author the service on that candy (`/charly-image:layer`) |

## References

- `/charly-image:image` — the family overview, `charly.yml` composition and project-directory
  resolution.
- `/charly-image:layer` — the layer fields the property filters read.
- `/charly-build:inspect` — the resolved configuration of one of the enumerated images.
- `/charly-build:build` — build the enumerated targets.
- Siblings: `/charly-build:generate`, `/charly-build:merge`, `/charly-build:new`,
  `/charly-build:pull`, `/charly-build:validate`.
