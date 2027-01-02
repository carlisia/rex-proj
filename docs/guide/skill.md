---
title: The skills
weight: 9
description: Ask Claude what you decided, did and left open, and save a checkpoint of your work.
---

rex-proj comes with two optional skills for Claude Code, and one command [installs them](#install-the-skill):

- **`/rex-proj-vantage`** answers questions about your projects: what you tried, what you did, and what's next. You can type it, and Claude also uses it without being asked.
- **`/rex-proj-checkpoint`** saves where your work stands, so that a fresh session can continue it. It only runs when you ask for it.

## Ask about your projects

Your projects have what you decided, what you ruled out, what you did and what's left. With `/rex-proj-vantage`, Claude looks there for you.

### Was this tried already?

This is the one that Claude does by itself. You're working on something else, and you ask for a cache:

```text
> The product page is slow. Can you add a cache in front of it?

Before I suggest Redis: you ruled it out in research/P-001 Postgres as a queue,
because a worker that crashes loses its job. That doesn't matter for a cache,
where a lost entry is only read again. So Redis still fits here. Should I go on?
```

Claude looks before it proposes an approach, a library or a fix, in your archived projects too. It names the project, so you can check.

### What am I working on?

Ask it in your own words, in any session:

```text
> What am I working on?

Active:
- research/P-001 Postgres as a queue
  1. Find out if the queue shares the orders database
  2. Add the answer to queue-comparison.md
- work/P-003 Passkey recovery
  1. Ask for a second passkey at the third sign-in

Waiting: work/P-004 Sign-in audit
Active, with no next steps: home/P-002 Garden shed
```

### Log your day, and write your standup

At the end of the day, type `/rex-proj-vantage write-log`. Claude works out what got done from your sessions and your commits, and shows it to you before it writes anything:

```text
> /rex-proj-vantage write-log

2027-01-01

research/P-001 Postgres as a queue
- Ruled out Redis.
- Got the first worker running.

Should I save these to the log?
```

Once you say yes, it adds them to the project's [`log.md`](templates.md#logmd). The next morning, `/rex-proj-vantage standup` gives you something to paste:

```text
> /rex-proj-vantage standup work

Done: I wrote the texts for the second passkey.
Next: asking for a second passkey at the third sign-in.
In the way: I need to know if legal has to approve the texts.
```

### Everything you can type

| Input                                  | What you get                                                                      |
| -------------------------------------- | --------------------------------------------------------------------------------- |
| `/rex-proj-vantage list`               | Your projects with their status. `list work` and `list what is waiting` work too  |
| `/rex-proj-vantage next`               | The next steps of your active projects                                            |
| `/rex-proj-vantage questions`          | The open questions of your active and waiting projects                            |
| `/rex-proj-vantage log last week`      | What got done last week, from your logs                                           |
| `/rex-proj-vantage write-log yesterday` | What got done yesterday, added to your logs once you say yes                      |
| `/rex-proj-vantage standup`            | What you did since the last workday, what's next, and what's in the way           |
| `/rex-proj-vantage` and a question     | An answer from your notes, as in `/rex-proj-vantage why did we drop Redis`         |

To keep the first six to one category, add its name: `/rex-proj-vantage standup work`.

You don't have to type the name of the skill. Claude also uses it when you say "what did I do last week", "what's next", "what's still open", "I need a standup" or "log my day". And it makes, opens, moves or archives a project if you ask for that.

## Save a checkpoint

`proj record` links a session to a project. The [`/rex-proj-checkpoint` skill](https://github.com/carlisia/rex-proj/blob/main/skills/rex-proj-checkpoint/SKILL.md) also has the session write a **checkpoint** first, so that `proj open --fresh` can continue the work in a fresh session. It goes in the project's folder, as five files:

| File                            | What it has                                                                                              |
| ------------------------------- | -------------------------------------------------------------------------------------------------------- |
| `README.md`                     | Why the work started, its status, what to do next, your instructions, and the sessions that worked on it |
| `01-decisions-and-dead-ends.md` | What was settled and why, and what was tried and ruled out                                               |
| `02-working-state.md`           | How things stand, each item marked as verified, untested or assumed                                      |
| `03-next-steps.md`              | The steps that remain, the open questions, and a prompt for a fresh session                              |
| `log.md`                        | What got done, day by day                                                                                |

An `artifacts/` folder has the scripts and drafts that exist in the chat alone, if there are any.

### Use it

Type it in the session you want to keep:

| Input                                     | What the session does                                                                |
| ----------------------------------------- | ------------------------------------------------------------------------------------ |
| `/rex-proj-checkpoint`                    | Uses the project that covers this work, or creates one                               |
| `/rex-proj-checkpoint 26`                 | Uses project 26; title words and paths work too                                      |
| `/rex-proj-checkpoint work/26`            | Uses project 26 of the category `work`                                               |
| `/rex-proj-checkpoint work/`              | Uses the project in `work` that covers this work, or creates one there               |
| `/rex-proj-checkpoint side projects/nvim` | Uses the project in `side projects` with `nvim` in its title, without quotes         |
| `/rex-proj-checkpoint 26 the parser bug`  | The same as `/rex-proj-checkpoint 26`, with the checkpoint focused on the parser bug |
| `/rex-proj-checkpoint 26 minimal`         | The same, with `README.md` and `log.md` alone                                        |

If it isn't clear which project you mean, the session asks before it writes anything. In Rex, the session's tab takes the name of the project's folder.

Run it again to update the checkpoint. It keeps the sections you added, and a `README.md` with your own notes stays as it is, apart from the [properties](files.md#the-properties-of-a-project) at its top.

It only runs when you type it, or when you answer `s` as the board asks about closing its tab.

<details>
<summary>Which project and which folder it uses</summary>

- **If the work has nothing to do with the checkpoint that a project has,** it gets a project of its own, unless you say that it belongs in that project.
- **If a category doesn't exist,** the session makes no folder. It names the categories there are, and asks.
- **If the folder has other files and no checkpoint,** the checkpoint goes into a subfolder named `checkpoint`, and the next checkpoint updates it there. `log.md` stays in the project's folder. A subfolder named for a time, as earlier versions made it, keeps working.
- **A checkpoint is known by its section Sessions,** which lists session IDs: each line has the date, what got done that day and the whole ID.
- **If the folder that `REXPROJ` names isn't there,** the session stops and says so.

</details>

### What a rewrite keeps

When a checkpoint is updated, it keeps each of your decisions, your dead ends and your standing instructions. A decision that no longer holds moves to Dead Ends, with what replaced it. An instruction that you withdrew moves to Settled Decisions. Only you delete one, by hand.

`proj` checks this, and names each one that is missing after the update, in full. But it compares only the words. **If a sentence has the same words with a different meaning, you get no warning.**

<details>
<summary>How the two are compared</summary>

What is compared is called an **entry**: each list item of `01-decisions-and-dead-ends.md`, and each list item under `## Standing Instructions` in the checkpoint's `README.md`, with everything indented under it. An instruction that is written in any other way is not checked, and `proj` says so when a `README.md` gave no entry.

1. Before the update, the skill runs `proj checkpoint begin PATH`, which keeps a copy of the entries.
2. After the update, it runs `proj record PATH`, which names each entry that no file of the folder has any more, with the file and the heading that it was under.
3. Each later `proj record` names them again, until they are back or the next checkpoint begins. That one names those that are still missing once more.

An entry counts as still there when one list item, paragraph or table row has 70% of its words, or two of them together have 95%. So an entry that was reworded, moved or split in two isn't named.

The copies are in `proj/checkpoints` in your cache folder (`~/Library/Caches` on macOS), one file for each folder with a checkpoint, and only you can read them. Nothing of them is written among your projects. A second `proj checkpoint begin` before the `proj record` keeps the first copy, and says which session began it and when. If you rename the folder or move it to another category in between, there is no copy under its new path, and `proj record` says that nothing was compared.

</details>

## Install the skill

The skills run the `proj` command, so [install rex-proj](install.md) and set `REXPROJ` first. Then install both for all your sessions:

```sh
proj skill setup
```

If you want only one of them, name it:

```sh
proj skill setup rex-proj-vantage
```

To see what is installed, run `proj skill status`. Each skill has its own line, and `current` means that it's up to date:

```text
current      rex-proj-checkpoint  /Users/you/.claude/skills/rex-proj-checkpoint
missing      rex-proj-vantage     /Users/you/.claude/skills/rex-proj-vantage
```

To uninstall both, run `proj skill uninstall`, or add the name of one. A skill goes with any changes that you made to it.

<details>
<summary>If a skill of that name is there already</summary>

`proj skill setup` replaces only what rex-proj installed. For anything else, it changes nothing in that place, tells you, and goes on with the other skill.

- **A file of yours:** `proj skill setup NAME --force` installs the skill of rex-proj there, and keeps your text in a file beside it.
- **A symbolic link,** as to a copy in a repository of yours: it's never replaced, with `--force` neither. If you want the skill of rex-proj there, delete the link yourself first.

</details>

## Keep it up to date

The skills are built into the program, and a new version can bring new ones. `proj update` updates each skill that you have installed, and tells you how to install one that you don't have. It never installs one by itself.

If you update rex-proj in another way, such as `go install`, run `proj skill setup` afterwards.

**If a skill may have changes of yours,** both commands keep that text in a file beside the new one, and tell you its name.

## Read it first

You can read all of it before you install anything:

```sh
proj skill show rex-proj-checkpoint
proj skill show rex-proj-vantage
proj skill show rex-proj-vantage/day
```

The last one has the steps for the log and the standup, which Claude prints when it needs them.

In both skills, the section "What this skill does on your computer" lists every command that it runs, what it reads, where it writes and what it never does. In short:

- **`/rex-proj-checkpoint`** writes the checkpoint in your workspace, and links the session to the project.
- **`/rex-proj-vantage`** reads your projects. For the log and the standup, it also reads your Claude Code sessions and your commits of those days, and your issues and pull requests if you use GitHub's `gh` command. It writes only the log entries that you said yes to, and it makes, opens or moves a project only if you ask for that.

Neither of them gives itself any permissions, so Claude asks you before a command whenever your settings say so. That matters most [when your notes have text from other people](files.md#when-your-notes-have-text-from-other-people).

If you don't want to be asked each time, allow only the commands that read your projects: `Bash(proj list *)`, `Bash(proj next *)`, `Bash(proj log *)`, `Bash(proj standup *)`, `Bash(proj questions *)` and `Bash(proj categories *)`. Don't allow `Bash(proj *)`, because `proj worker run` starts any command that you put after it.

<details>
<summary>Why they are in no plugin marketplace</summary>

The skills are a part of the program: `proj skill setup` installs the ones that match the rex-proj you have. A marketplace would serve them from the repository, apart from the program, and the two could then disagree.

</details>
