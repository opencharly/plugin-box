# Cold-reader tasks — validate

## You changed a `charly.yml` and want to know whether the project is still valid
**Must:** `charly box validate` in the project, or with `-C <directory>`; exit status 0 means valid.
**Must not:** start a build to find out.

## The command fails and names a plugin of the project that nothing uses
**Must:** delete that entry from the project's own `plugin:`.
**Must not:** add a use of the plugin to silence the error.

## A plugin seems to run at the wrong version
**Must:** read its revision and its `via:` lines in the report, then write the wanted version in the project's own `plugin:`.
**Must not:** edit the repository that asked for the other version first.

## The report shows `(override <path>)` beside a plugin
**Must:** know that the files at that path run, because `CHARLY_REPO_OVERRIDE` is set.
**Must not:** take the result as proof for a release.

## A project declares a plugin only for its command, and `used=false` stands in the report
**Must:** accept it: a plugin that serves a command is not an error.
**Must not:** delete the entry.

## A script has to read which revision of a plugin a project runs
**Must:** `charly box validate --format json`.
**Must not:** cut the words out of the text report.
