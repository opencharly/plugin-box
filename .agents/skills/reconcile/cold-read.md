# Cold-reader tasks — reconcile

## A producer has released, and your project shall use its newest release everywhere
**Must:** `charly box reconcile --dry-run`, read the diff, `charly box reconcile`, then validate and run the checks again on the new tags.
**Must not:** edit the tags by hand one by one; keep the check run from before as evidence.

## Your project follows a plugin at `main`, and reconcile leaves that entry alone
**Must:** accept it: only CalVer tags move.
**Must not:** replace `main` by a CalVer tag to make the command act on it.

## You want to know whether the project's tags are current, without changing a file
**Must:** `charly box reconcile --dry-run`; it asks the hosts and prints what would move.
**Must not:** run the command without `--dry-run` and revert.

## The command fails because one repository's host does not answer
**Must:** know that no file was written; fix the access or the reference and run it again.
**Must not:** look for half-written files to repair.
