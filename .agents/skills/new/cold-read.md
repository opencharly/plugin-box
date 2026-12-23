# Cold-reader tasks — new

Coverage: 1 → rules 1 and 3; 2 → rule 2 and row 4; 3 → rule 3; 4 → rule 4 and row 3; 5 → row 2;
6 → row 1; 7 → step 3.

## You are to set up a brand-new charly project in the directory `shop`
**Must:** `charly box new project shop`; set `repo:` and `image_registry:` in `shop/charly.yml`; check with `charly -C shop box validate`.
**Must not:** write the first `charly.yml` by hand.

## A box is to use two candies, `web` and `db`, and only `web` exists
**Must:** `charly box new candy db` first, then `charly box new box <name> --base <source> --candy web,db`.
**Must not:** expect `box new box` to report the missing candy.

## You created a candy for an SSH server and are about to build
**Must:** replace the `TODO` description and the placeholder package `jq` with its check in `candy/<name>/charly.yml`.
**Must not:** leave `jq` in, or delete the package and leave the candy with nothing but a check.

## The project has a candy named `web`, and you want a box named `web`
**Must:** take another name for the box: a name is defined once in the project.
**Must not:** rely on the two files being in different directories, or on `box new` refusing it.

## `charly box new box my-app` answers `missing flags: --base`
**Must:** pass `--base` with the name of a source node, such as `arch.arch-image`.
**Must not:** pass an image reference such as `quay.io/archlinux/archlinux`.

## `charly box new candy my-svc` answers `no project in /home/me`
**Must:** go to the project or name it with `-C <dir>`.
**Must not:** write `candy/my-svc/charly.yml` in the current directory by hand.

## You created the project `shop` and want to add its first box
**Must:** import a project with a source in `shop/charly.yml`, or write a source there, and pass its name to `--base`, `<import>.<source>` for an imported one.
**Must not:** expect a new project to have a source, or `box new box` to report that the name does not exist.
