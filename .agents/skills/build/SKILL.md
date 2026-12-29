---
name: build
description: |-
  Building a box with `charly box build`: what it makes, what it prints, and why it builds again or does not. Load before building a box, and when a build fails or gives an image you did not expect.
---

# build — make the image of a box

## When to load

Before you build a box of a project, and when a build fails or its image is not the one you expect.

## Rules

1. **Name the box as the project names it**: `web`, or `arch.workstation` for the box `workstation` of the
   import `arch`. A box is a candy with `from:`; a candy without it cannot be built.
2. **The box it starts from is built first.** You never build it yourself.
3. **charly decides whether there is anything to do.** The digest stands for everything the box is made of. When
   charly's store has that digest, the command prints the same line and builds nothing. There is no flag that
   builds anyway: what you change in the box, its candies or their files changes the digest.
4. **It prints one line**: the box, the form and the digest.

   ```
   web  image  sha256:4c305f36c6571970a80daabc906a9dc5400832ff0df8e1a6dfed482265510559
   ```

## The procedure

1. Check the project first (`/charly-build:validate`): `charly box validate`.
2. Build:

   ```sh
   charly box build web
   ```

   `--form disk` asks for a disk for a virtual machine in place of an image. The command takes no `--emit`, and
   no remote node name such as `<repo>@<tag>:<name>`: only a box as the project names it.
3. Read the exit status: 0 means the artifact is in the store. The line goes to stdout, an error to stderr. With
   `--format json` a program reads `{"artifact":{"form":"image","digest":"sha256:…"}}`.

## When it goes wrong

| Symptom | Cause | The ONE action |
|---|---|---|
| `<name> has no from:, so it is no box` | It is a candy | Build a box that has it in its `require:` |
| `the build failed:` and lines of output | A command of the build ended with an error | Read the last lines; correct the candy whose step or package they name |
| `core builds no disk yet` | This charly has no build of that form | Build the image; this charly makes no disk |
| `the check "…" runs on the box's artifact …` | A candy of the box has a `check:` or `harness_check:` step, and this charly cannot run one, so it builds no such box | Keep the check: such a box cannot be built with this charly (opencharly/charly#1894) |

## References

This skill has no reference files. What a box and a candy say: `/charly-image:layer` and `/charly-image:image`.
