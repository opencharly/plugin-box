---
name: reconcile
description: |-
  Moving a project's repository references to the newest releases with `charly box reconcile`. Load before updating a pin, instead of editing the tag by hand.
---

# reconcile — move references to the newest release

## When to load

Before you update the tag of an `import:`, a `plugin:` or a `require:` entry, for one repository or for all.

## Rules

1. **Let the command move a CalVer tag, `v<year>.<day>.<time>`; do not edit it by hand.** It asks each
   repository's host for the newest release when you run it, and moves every older reference to it, in every
   document of the project. A description or a comment that mentions a tag stays as it is.
2. **Everything else you change yourself.** A branch such as `main`, `latest`, any other tag, a commit and an
   image reference are never moved, however old they are. To go from `main` to a release, write that
   release's tag in the document; from then on the command keeps it up to date.
3. **It changes the documents of this project only.** What an imported project names is that project's own;
   run the command there, release it, then run it here to move your import.
4. **After an error, no file has changed**, not even for the repositories that were fine.

## The procedure

1. Print what would change, for the whole project or for the repositories you name:

   ```sh
   charly box reconcile --emit
   charly box reconcile --emit opencharly/distro-arch
   ```

2. Run the same command without `--emit`. It prints the diff of what it changed.
3. Check the project, because a newer release may ask for something else (`/charly-build:validate`). If it
   does, adapt the document, or take the change back with `git`:

   ```sh
   charly box validate
   ```

A repository is named `<owner>/<name>` on GitHub and `<host>/<owner>/<name>` on any other host. With
`--format json`, also beside `--emit`, the command prints `{"move": [...]}` in place of the diff: one entry for
each reference it moves, with its `file`, `line`, `repo`, `tag` and `release`. An empty list means that no
CalVer tag is out of date. The exit status is 0 in both cases.

## When it goes wrong

| Symptom | Cause | The ONE action |
|---|---|---|
| `no reference of the project names <repository> at a CalVer tag` | The name is misspelled, or the project names the repository at a branch, `latest`, another tag or a commit | Correct the name, or write the release's tag in the document (rule 2) |
| `the document <file>: …` | That document cannot be read, so nobody knows what it refers to | Correct the document; the command refuses until every one can be read |
| `CHARLY_REPO_OVERRIDE replaces <repository> with <directory>` | The variable makes charly read the repository from a directory, which has no release | Run the command without that repository in the variable, or name other repositories |
| `the newest release of <repository>: …` | Its host did not answer or refused access, or the repository has no CalVer release | Restore the access; or name the other repositories, so that this one is not asked for |
| `<file>:<line>:<column>: '<reference>' does not stand there in quotes` | The document changed while the command ran, or the reference is written with a YAML alias (`*name`) or as block text (`\|`, `>`) | Run it again; if it says the same, write the reference itself at that place, in quotes |

## References

This skill has no reference files. What a repository reference looks like, and what a project imports:
`/charly-image:image`.
