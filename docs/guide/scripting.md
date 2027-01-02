---
title: Scripting
weight: 4
description: Find what you already tried, list what nobody checked, and use proj in your own scripts.
---

`proj list --paths` prints the folder of each project, and your notes in there are plain text. So a script can ask all your projects the same question. With `-0`, each folder ends the way `xargs -0` expects, so spaces in a title are no problem.

For your next steps, your log, your standup and your open questions, you don't need a script: see [Your notes](commands.md#your-notes).

These all work in zsh, bash and fish. The results are from made-up projects.

If a project in your workspace is a link to a folder somewhere else, `grep` and `find` skip it unless you tell them not to. That's what `-O` and `-H` are for. `-O` is only in the `grep` that comes with macOS, so the scripts call `/usr/bin/grep`.

## Find out if you already tried something

You're about to try Redis, and you have a feeling you've been here before. You have, twice:

```text
/Users/you/projects/research/P-001 Postgres as a queue/01-decisions-and-dead-ends.md:- Redis with BRPOP: a worker that crashes loses its job.
/Users/you/projects/work/x_Archived/P-002 Rate limits/01-decisions-and-dead-ends.md:- Redis for the counters: one more server to run, for one number.
```

```sh
proj list --paths -0 \
  | xargs -0 /usr/bin/grep -rOi --include='01-*.md' redis
```

This searches your archived projects too.

With the [`/rex-proj-vantage` skill](skill.md#was-this-tried-already), Claude does this search by itself before it proposes something.

## List what nobody checked

In a checkpoint, the agent marks what it didn't test as `UNTESTED`, and what it only assumed as `ASSUMED`.

```sh
proj list --no-archived --paths -0 \
  | xargs -0 /usr/bin/grep -rOE --include='02-*.md' 'UNTESTED|ASSUMED'
```

## Keep deadlines

You can add [properties of your own](files.md#the-properties-of-a-project) to a project. Ex: put `due: 2027-01-15` at the top of its `README.md`, between the two lines of `---`. To list your deadlines, the first one first:

```sh
proj list --no-archived --paths -0 \
  | xargs -0 -I% find -H % -maxdepth 2 -name README.md \
    -exec awk '/^due:/ {print $2, FILENAME}' {} + | sort
```

## List what you finished this month

```sh
proj list --paths -0 \
  | xargs -0 /usr/bin/grep -rOl --include=README.md \
    "^finished:.*$(date +%Y-%m)"
```

## Find the projects you forgot

To list each `README.md` that hasn't changed in 30 days:

```sh
proj list --no-archived --paths -0 \
  | xargs -0 -I% find -H % -maxdepth 2 -name README.md -mtime +30
```

## Ask your own question

Every checkpoint has the same files with the same headings. This is where the answers are:

| Your question                          | File                            | Look for                   |
| -------------------------------------- | ------------------------------- | -------------------------- |
| Did I already try this?                | `01-decisions-and-dead-ends.md` | `## Dead Ends`             |
| What did I decide?                     | `01-decisions-and-dead-ends.md` | `## Settled Decisions`     |
| What did nobody check?                 | `02-working-state.md`           | `UNTESTED` and `ASSUMED`   |
| Which questions are still open?        | `03-next-steps.md`              | `## Open Questions`        |
| What did I finish this month?          | `README.md`                     | `finished:`, at the top    |

The files are in the project's folder, or in a subfolder named `checkpoint` if the folder has files of yours. A small checkpoint is only a `README.md`.

## Back up your projects

```sh
proj list --no-archived --paths -0 \
  | tar -czf ~/projects.tgz --null -T -
```

To back up the archived ones too, leave out `--no-archived`.

## Go to a project's folder

```sh
cd "$(proj list --paths work/26)"
```

If you have categories, always name the category too, as in `work/26`. Another category can have a project 26 as well.

This works only if one project matches. For the ways to name a project, see [How to say which project you mean](commands.md#how-to-say-which-project-you-mean).

## Start from your own template

You start every project with the same plan. `proj new` prints the folder it made, so you can copy the plan into it:

```sh
cp ~/templates/plan.md \
  "$(proj new --category personal Trip to Lisbon)/"
```

If you have no categories, leave out `--category personal`.

For the template of a checkpoint, see [Templates](templates.md).

## Make a project for each open issue

You have ten open issues on GitHub, and you want a project for each one. In the repository, run:

```sh
gh issue list --json title --jq '.[].title' \
  | tr '\n' '\0' \
  | xargs -0 -n1 proj new --reuse --category work --
```

You can run this every morning, and it makes projects only for the new issues. With `--reuse`, `proj new` makes nothing if the category already has a project with that title, archived ones included. It prints that project's folder instead.

`proj new` always makes projects in your [workspace](workspace.md), never in the folder you're in. Nothing is added to the repository.

<details>
<summary>When you have no categories, and when an issue is missing</summary>

An issue with a `/` in its title is skipped, with an error. [`gh`](https://cli.github.com) lists 30 issues unless you add `--limit`.

If you have categories, `proj new` asks which one to use. A script can't answer that, so name the category with `--category`. If you have none, leave that out.

</details>

## Show a long job on the board

A session starts a script that runs for an hour. To see on the board that the script is still running, put `proj worker run` in front of it:

```sh
proj worker run --title 'nightly build' -- ./build.sh
```

For more context, see [Workers](workers.md).
