# plugin-box

The `box` command: writes the files of a new project, candy or box, and checks a project and the
plugins it uses.

## What it provides

- `charly box new project|candy|box` — writes the files of a new project, candy or box.
- `charly box validate` — checks the project and prints every plugin it uses: from which repository,
  at which version, and who asked for it. A declared plugin that nothing uses is an error,
  unless it serves a command.

Each prints its result as JSON with `--format json`.

## Use it

```bash
charly box new project shop
charly -C shop box new candy my-candy
```

A box starts from a source: one of the project, or one of a project it imports. A new project has neither,
so add the import or the source to `shop/charly.yml`. Then name it with `--base`, here `arch-image` of the
import `arch`:

```bash
charly -C shop box new box my-box --base arch.arch-image --candy my-candy
```

The new files carry placeholders: the repository and the registry in `shop/charly.yml`, the `TODO`
descriptions, and the package `jq` in the candy. Replace them: no check reports one
you left. Then check the project with `charly -C shop box validate`.

Full reference: https://opencharly.ai/reference/plugin/github-com-opencharly-plugin-box/plugin-box/

## OpenCharly

**The hive coding tool for you and your agents.**

- Documentation: https://opencharly.ai
- Development happens in the [opencharly/opencharly](https://github.com/opencharly/opencharly) umbrella: its README is the development setup, its `AGENTS.md` is the rulebook.
- Issues: file them in this repository, through the org issue form.
