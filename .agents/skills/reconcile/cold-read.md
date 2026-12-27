# Cold-reader tasks — reconcile

Coverage: 1 → rule 1 and steps 1 to 3; 2 → rule 2 and row 1; 3 → rule 3; 4 → rule 4 and row 4; 5 → row 3;
6 → the paragraph after step 3; 7 → rule 1.

## The project imports `opencharly/distro-arch` at an old CalVer tag, and only that one is to be updated
**Must:** `charly box reconcile --emit opencharly/distro-arch`, then the same without `--emit`, then `charly box validate`.
**Must not:** edit the tag by hand, or run the command without the name.

## A plugin stands at `main`, and you want its newest release instead
**Must:** write the release's tag in the document, because the command moves no branch.
**Must not:** expect `charly box reconcile` to replace `main`.

## An imported project names an old release of a plugin
**Must:** run the command in the imported project, release it, then run it here to move the import.
**Must not:** expect it to change from here.

## The command names one repository whose host refuses access, and ten others are out of date
**Must:** restore the access, or name the other ten; know that no file has changed yet.
**Must not:** look for half-changed files.

## The command answers `CHARLY_REPO_OVERRIDE replaces opencharly/plugin-box with /src/plugin-box`
**Must:** run it without that repository in the variable, or name other repositories.
**Must not:** delete the reference or the directory.

## A script has to know whether a release is newer than the project's tags, and may change nothing
**Must:** `charly box reconcile --emit --format json`, and read whether `move` is empty.
**Must not:** judge by the exit status, which is 0 either way.

## A description mentions `v2026.300.0100` of a repository that has a newer release
**Must:** know that the description stays as it is.
**Must not:** expect the command to change it, or change it back afterwards.

## Results — a fresh reader, 2026-12-27

A fresh reader given only this skill and `README.md` answered all seven tasks before seeing this list:

| Task | Result | What the reader answered |
|---|---|---|
| 1 | pass | `charly box reconcile --emit opencharly/distro-arch`, then the same without `--emit`, then `box validate`; a description that mentions a tag stays |
| 2 | pass | the command moves no branch; write the release's tag in the document, and the command keeps it current |
| 3 | pass | run it in the imported project, release, then run it here |
| 4 | pass | the error names the repository and no file has changed; restore the access, or name the other repositories |
| 5 | pass | run it without that repository in the variable, or name other repositories |
| 6 | pass | `--emit --format json`, read the `move` list; the exit status is 0 either way |
| 7 | pass | the description stays as written |

Nothing changed in the answer. The reader named two spots it looked for in the rules and found in the procedure and the table: which command shows the newest release when moving from a branch (`README.md`, "Later, see which repositories have a newer release": `charly box reconcile --emit`), and how to leave one repository out of `CHARLY_REPO_OVERRIDE` (this skill, "When it goes wrong").
