---
name: validate
description: |-
  Checking a project with `charly box validate`: whether its documents load, which plugins it uses, from which repository and at which version. Load before a build or a push, after editing a `charly.yml`, and when a plugin runs at a version you did not expect.
---

# validate — check a project and see its plugins

## When to load

After you edit a `charly.yml`, before you build or push, and whenever you have to know which version of
a plugin a project runs.

## Rules

1. **Core checks, this command prints.** Core loads the project first. A document that is wrong is an error
   that names it, and no report is printed.
2. **The report has one block for each plugin:**

   ```
   http  github.com/opencharly/plugin-http@3f1c0a9d2b4e6f8091a2b3c4d5e6f708192a3b4c (v2026.342.1731)  run=binary  used=true
     provides: verb:http
     via: the project > http
     via: the project > check > http
   ```

   The first line has the plugin's word, its repository at the revision that runs, with the tags the
   documents write, and how it runs: `binary` is a process of its own, `in_process` the copy inside charly.
   `provides:` lists the words it serves. Each `via:` is one way it came in, and ends in the plugin itself:
   `the project > http` is the entry `http` in the project's own `plugin:`, and `the project > check > http` the
   entry `http` in the `plugin:` of the plugin `check`, which the project declares. `built in: no declaration names
   it` stands there when no entry does; the copy that came with charly runs then.
3. **`(override <path>)` in place of a revision** means `CHARLY_REPO_OVERRIDE` is set for that
   repository: the files at that path run, not a release.
4. **A plugin the project declares and nothing uses is an error**, printed after the report. A plugin that
   serves a command (`provides: subcommand:…`) is the exception: typing the command uses it, so `used=false` is no
   error there.

## The procedure

1. Check the project of the current directory, or name another one:

   ```sh
   charly box validate
   charly -C <directory> box validate
   ```

2. Read the exit status: 0 means the project is valid. The report goes to stdout, an error to stderr.
   A program reads the same report with `--format json`: an object whose `plugin` lists one entry for each
   plugin, with `word`, `repo`, `rev` and `tag`, or `override`, then `via`, `provide`, `used` and `run`. It is
   printed for an unused plugin too, with exit status 1.
3. Look for the plugin you care about, and read its revision and its `via:` lines.

## When it goes wrong

| Symptom | Cause | The ONE action |
|---|---|---|
| `nothing uses <plugin>, so delete it from the plugin: of the project` | The project's `plugin:` has an entry it does not need | Delete that entry |
| An error that names a file and a field, and no report | The document does not match the schema | Correct the field it names; an old document: `/charly-build:migrate` |
| A plugin runs at another version than you expect | A `via:` line shows who asked for it | Write the version you want in the project's own `plugin:`, which goes before every other |
| `(override <path>)` stands where you expect a version | `CHARLY_REPO_OVERRIDE` names that repository | Unset it |
| `core, which computes the plugin closure, cannot be reached` | The plugin was started without charly | Run it as `charly box validate` |

## References

This skill has no reference files. How a project names its plugins: `/charly-image:image`.
