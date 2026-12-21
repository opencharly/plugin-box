---
name: reconcile
description: |-
  Moving the CalVer tags of a project's repository references to their newest releases with `charly box reconcile`. Load before running it, before writing a tag by hand, and when a reference does not move.
---

# reconcile — move CalVer tags to the newest releases

## When to load

Before you move the tags a project's `plugin:`, `import:` or `require:` entries write, and when a tag you
expected to move stands.

## Rules

1. **Only a CalVer tag moves** (D-REF-5). A rev, a branch, `latest`, any other tag and an image reference stand
   as their author wrote them. To follow a branch, write the branch; nothing has to be reconciled then.
2. **The target is the newest release the repository's host lists when the command runs**, so it needs the
   network. Two runs give the same result only while no release lands between them.
3. **A run ends the evidence gathered before it.** A check run or a build log describes the project at the tags
   it ran with. Reconcile first, then produce the evidence.
4. **One project per run:** its `charly.yml` and the YAML files under `box/` and `candy/`. A submodule is another
   project; reach it with `-C <path>`.
5. **All or nothing.** Every host is asked before the first file is written. A host that cannot be asked fails the
   command, naming the repository and the file.

## The procedure

1. See the diff and write nothing:

   ```sh
   charly box reconcile --dry-run
   ```

2. Move the tags. The command prints the same diff, one `-` and one `+` line per reference with its file and line:

   ```sh
   charly box reconcile
   ```

3. Validate the project and run its checks again on the new tags:

   ```sh
   charly box validate
   ```

## When it goes wrong

| Symptom | Cause | The ONE action |
|---|---|---|
| A reference does not move | It names a rev, a branch, `latest` or a tag that is not CalVer | Leave it, or write the CalVer tag you mean |
| `the newest release of <repository>: …` | The host cannot be reached, or the repository has no release | Fix the access or the reference, then run it again; no file was written |
| A tag moved further than the change you wanted | A newer release exists than the one you had in mind | Write that tag by hand; the command always takes the newest |
| A submodule's tags are untouched | It is another project | `charly -C <path> box reconcile` |

## References

This skill has no reference files. How a reference is written and resolved: `/charly-image:image`.
