# plugin-box

The `box` command: builds a box, writes the files of a new project, candy or box, checks a project and the
plugins it uses, and moves its repository references to the newest releases. A box is a candy with `from:`; building it makes a container image. A
candy is a part that boxes are made of: packages, files and the checks that prove they work.

## What it provides

- `charly box build <box>` — builds the box, after the box it starts from, and prints its form and digest.
  When charly's store has it already, it builds nothing. `--form disk` asks for a disk instead; charly builds no disk, and it builds no box
  that has a `check:` or `harness_check:` step, because it cannot run one. It takes no `--emit`, and only the
  name of a box of the project.
- `charly box new project|candy|box` — writes the files of a new project, candy or box.
- `charly box validate` — checks the project and prints every plugin it uses: from which repository,
  at which version, and who asked for it. A declared plugin that nothing uses is an error,
  unless it serves a command.
- `charly box reconcile [<repository>…]` — moves each repository reference at an older CalVer tag, such as
  `v2026.300.0100`, to the newest release, and prints the diff. `--emit` prints the same diff and changes
  no file.

Every one of them prints its result as JSON with `--format json`.

## Use it

```bash
charly box new project shop
charly -C shop box new candy my-candy
```

A box starts from a source: an image from a registry. A new project has none. Add these four entries to
`shop/charly.yml`: the source, the operating system in it, and the two programs that can run its services:

```yaml
arch-image:
  source: {description: Arch Linux from its own registry., oci: quay.io/archlinux/archlinux, os: arch}
arch:
  os:
    description: Arch Linux.
    family: arch
    package_manager: pacman
    init: {container: supervisord, system: systemd}
supervisord:
  init: {description: Runs the services of a container., format: supervisord}
systemd:
  init: {description: Runs the services of a machine., format: systemd}
```

Then name the source with `--base`:

```bash
charly -C shop box new box my-box --base arch-image --candy my-candy
```

If `shop` imports the source from another project instead, its name starts with the name of that import: with an
import called `distro`, `--base distro.arch-image`.

The box's name and `--base` are required. `--candy` is optional and takes several candies, separated by commas.

The new files carry placeholders: the repository and the registry in `shop/charly.yml`, the `TODO`
descriptions, and the package `jq` in the candy. Replace them: no check reports one
you left. Then check the project and build the box:

```bash
charly -C shop box validate
charly -C shop box build my-box
```

Later, see which repositories have a newer release, then move one of them, or all:

```bash
charly -C shop box reconcile --emit
charly -C shop box reconcile opencharly/distro-arch
charly -C shop box reconcile
```

Full reference: https://opencharly.ai/reference/plugin/github-com-opencharly-plugin-box/plugin-box/

## OpenCharly

**The hive coding tool for you and your agents.**

- Documentation: https://opencharly.ai
- Development happens in the [opencharly/opencharly](https://github.com/opencharly/opencharly) umbrella: its README is the development setup, its `AGENTS.md` is the rulebook.
- Issues: file them in this repository, through the org issue form.
