# plugin-box

The `box` command: writes the files of a new project, candy or box, and checks a project and the
plugins it uses. A box is a container image. A candy is a part that boxes are made of: packages, files and
the checks that prove they work.

## What it provides

- `charly box new project|candy|box` — writes the files of a new project, candy or box.
- `charly box validate` — checks the project and prints every plugin it uses: from which repository,
  at which version, and who asked for it. A declared plugin that nothing uses is an error,
  unless it serves a command.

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
you left. Then check the project with `charly -C shop box validate`.

Full reference: https://opencharly.ai/reference/plugin/github-com-opencharly-plugin-box/plugin-box/

## OpenCharly

**The hive coding tool for you and your agents.**

- Documentation: https://opencharly.ai
- Development happens in the [opencharly/opencharly](https://github.com/opencharly/opencharly) umbrella: its README is the development setup, its `AGENTS.md` is the rulebook.
- Issues: file them in this repository, through the org issue form.
