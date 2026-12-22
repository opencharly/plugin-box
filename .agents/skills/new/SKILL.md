---
name: new
description: |-
  Starting a project, a candy or a box with `charly box new project|candy|box`. Load before creating any of them, instead of writing the first file by hand.
---

# new — start a project, a candy or a box

## When to load

Before you create a charly project, or add a candy or a box to one.

## Rules

1. **Start with the command, then edit the file it wrote.** The file has the form a load accepts, so the
   first `charly box validate` finds only what you change. A file written by hand starts without that.
2. **Create in the order the names are used:** the project, then its candies, then the box that requires
   them. The commands do not check that a candy named in `--candy` or a source named in `--base` exists.
3. **Replace every placeholder.** A new project names `repo: example/my-project` and
   `image_registry: ghcr.io/example`; a new candy or box has a `TODO` description, and a new candy
   installs `jq` and checks it, because a candy without content is an error. Left in place, a
   placeholder is built and published as if you meant it.
4. **A name is defined once in the whole project**, across `box/` and `candy/`: lower-case letters, digits
   and hyphens. A second node of the same name is an error of the next load, not of `box new`.

## The procedure

1. Create the project. Its directory is relative to where you type the command:

   ```sh
   charly box new project shop
   ```

   In `shop/charly.yml`, set `repo:` to your repository, `<owner>/<name>`, and `image_registry:` to where
   your boxes are published.
2. Add a candy, then write its real description, packages and checks into `candy/my-svc/charly.yml`
   (`/charly-image:layer`):

   ```sh
   charly -C shop box new candy my-svc
   ```

3. Add the box. `--base` names a source node; `--candy` names the candies, separated by commas:

   ```sh
   charly -C shop box new box my-app --base arch-image --candy my-svc
   ```

4. Check the project (`/charly-build:validate`):

   ```sh
   charly -C shop box validate
   ```

A candy and a box go to the root of the project you stand in, from any directory below it; `-C <dir>`
names another project. Each command prints the file it wrote; with `--format json` it prints
`{"created": "<path>"}`.

## When it goes wrong

| Symptom | Cause | The ONE action |
|---|---|---|
| `no project in <directory>` | No `charly.yml` with `repo:` there or above it | Go to the project, or name it with `-C <dir>`; if there is none, `charly box new project <dir>` |
| `missing flags: --base` | A box starts from a source node | Pass the name of one, such as `--base arch-image` — a node's name, not an image reference |
| `… already exists at <path>` | `box new` found the directory it would write: `candy/<name>/` for a candy, `box/<name>/` for a box. Nothing was written | Edit that file, or take another name |
| The next load does not find a candy or a source the box names | It does not exist yet, or the name is misspelled | Create it, or correct `require:` or `from:` in the box's file |

## References

This skill has no reference files. What a candy can hold: `/charly-image:layer`. How boxes and candies
make a project: `/charly-image:image`.
