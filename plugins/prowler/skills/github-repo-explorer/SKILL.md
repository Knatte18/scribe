---
name: github-repo-explorer
description: Search code across GitHub repos, browse a repo's file tree, and read files via the gh CLI, without cloning
argument-hint: "<owner/repo>... [path | search term] [question]"
---

# GitHub Repo Explorer Skill

This skill needs `gh`, installed and logged in (`gh auth status`).
When it is not, report that and stop.
For long work in one repository, use a local clone instead.

## Before you start

- Print the scripts' directory before you start a subagent, which does not have `${CLAUDE_SKILL_DIR}`:
  `(cd "${CLAUDE_SKILL_DIR}/../../scripts" && pwd)`
  Write it out in place of `<scripts>` below: the shell keeps no variables between calls.
- Before you read many files, load `prowler:distill-subagent` and follow its rules.

## Choose the script

- To find a term, a symbol or a dependency, in one repository or many: search.
- To learn how a repository is laid out: list the tree, then read the files that matter.
- When the request fits both, search: it shows where the term is.

## Search

`bash "<scripts>/github-code-search.sh" <query> <owner/repo> [<owner/repo>...]`

- Each line of output is `<owner>/<repo>`, the path and a snippet, separated by tabs.
  The snippet may be empty.
- Give at most 10 repositories in one call: GitHub allows 10 code searches a minute.
- Write no `repo:` in the query; the script adds it.

## List the tree

- The whole repository, or everything under one path: `bash "<scripts>/github-tree.sh" <owner/repo> [path]`
- One directory, without its subdirectories: `bash "<scripts>/github-tree.sh" --children <owner/repo> [path]`
  A directory ends in a slash.
- The script fails when the list passes 1000 entries.
  Give a path, use `--children`, or raise the limit with `--max-entries N`, written before the repository's name.

## Read a file

`bash "<scripts>/github-read.sh" <owner/repo> <path>` prints one file from the default branch.

## Check the exit code

Check the exit code of every call, and report a failure with the line on stderr.
A failed call prints nothing on stdout, which otherwise looks like no hits or an empty file.

## Read the arguments

- The repositories come first, each as `<owner>/<repo>`.
- With two such names, the second is a path in the first repository,
  unless the request compares or searches several, such as "which of these".
  A name that ends in a slash is always a path.
- With one repository, the rest is a path when the request asks what is there, such as "list" or "what's in",
  and otherwise a search term or a question.
- With several repositories, the rest is a search term or a question.
