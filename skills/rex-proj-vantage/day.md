# The day

The two jobs of the `rex-proj-vantage` skill that need more than what `proj` prints: `write-log` and `standup`.

## Write the log

The log is `log.md` in the project's folder, beside its `README.md`, also when the checkpoint is in a subfolder. It has a heading for each year, month and day, all newest first, and an **entry** for each result under its day. The checkpoint adds entries to it too.

```markdown
# Log

## 2027

### January

#### 2027-01-01

- **Ruled out Redis.** A worker that crashes loses its job, and the setting that would keep it makes each write three times slower. Measured with `bench/queue.sh`.
- **Got the first worker running.** It takes one job at a time from the `jobs` table (4e1c9a2). Retries are still open.
```

An entry starts with the result, in one bold sentence that can be read alone: the standup uses that sentence by itself. After it comes what helps the user when they come back months later: why, the exact commit, file, command, address or number, and what is still open. Take each from the commits and files, never from memory. Two or three sentences are plenty.

**What gets an entry** is a result that the user would bring up when asked what they did that day, or would want to find a month later: something made, launched, published, redesigned, decided, ruled out, or finished with other people. A day can have one or twenty. Say what is different now, with a number where one tells more, such as how many issues were opened. Small steps towards one result are one entry together.

**What is too minor for an entry:**

- upkeep: a badge, a setting, a cleanup, a renamed folder, a small change to a tool's rules
- a repair of something that broke the same day
- a part of a result that has an entry already, such as one more recipe on a page that is new that day

When unsure, leave it out. Do not list what you left out: the user can ask for it.

**The time** is today, or whatever the user names, in any words: a day, a date, a week, a month, a range, "since the release". Work out its first and last day, in local time, from today's date:

- A weekday is the last one that is over. "Last week" is the Monday to Sunday before this week, and "this week" is Monday until today. A date without a year is the last one that is over.
- For an event, such as a release, find its date in the commits, the tags or the notes.
- When the words fit two different times, take the likelier one. Name the dates above the entries, so that the user can correct them.

For more than one day, do steps 1 and 2 once for the whole time, and put each entry under the day its result was reached. That is the date of the work, never the date it is written.

The commands below are for the week of 2026-12-21: put the first and the last day in their place, the same date twice for one day.

1. **Find the day's sessions.** They are the transcripts that changed since the first day began, and a transcript's file name is its session ID. One that also went on later is among them, so the times in step 2 decide what belongs to the time asked for:

   ```sh
   find -H "${CLAUDE_CONFIG_DIR:-$HOME/.claude}/projects" -maxdepth 2 \
     -name '*.jsonl' -newermt '2026-12-21 00:00:00'
   ```

   A session belongs to each project whose `README.md` has its ID, in the block at the top or under Sessions.

   Claude Code deletes old transcripts, after 30 days unless the user's settings say otherwise. For a time that far back, say that the log comes from commits and notes alone.

2. **Read what got done.** For each session of a project, read what it said in that time. Timestamps are in UTC, so the start and the end are converted first, and each text is printed with its local date. A long transcript is read this way too, never whole. Put its path in place of `FILE`:

   ```sh
   first=2026-12-21 last=2026-12-27
   from=$(/bin/date -j -f '%F %T' "$first 00:00:00" +%s)
   to=$(/bin/date -j -v+1d -f '%F %T' "$last 00:00:00" +%s)
   jq -rR --arg from "$(/bin/date -u -r "$from" +%FT%T)" \
     --arg to "$(/bin/date -u -r "$to" +%FT%T)" \
     'fromjson? | select(.type == "assistant" and .timestamp >= $from and .timestamp < $to)
     | (.timestamp[:19] + "Z" | fromdate | strflocaltime("%F")) as $day
     | .message.content[]? | select(.type == "text") | "\($day) \(.text)"' "FILE"
   ```

   macOS has `jq` since version 15. Where it is missing, leave the sessions out and go on with the commits and the notes, and say above the entries that installing it, from https://jqlang.org, adds what the sessions said.

   Then go through the user's commits of that time, in each repository that those sessions worked in:

   ```sh
   me=$(git var GIT_AUTHOR_IDENT | grep -o '<.*>') &&
     me=$(git check-mailmap "$me" | grep -o '<.*>') &&
     git log --mailmap --since='2026-12-21 00:00:00' --until='2026-12-27 23:59:59' --author="$me"
   ```

   Where a repository is on GitHub, go through their issues and pull requests too. `updated:` has the first day alone, since one that changed again later would be missing otherwise. Where `gh` is missing or not signed in, leave these out, and say so above the entries:

   ```sh
   gh issue list --state all --search 'involves:@me updated:2026-12-21..*'
   gh pr list --state all --search 'involves:@me updated:2026-12-21..*'
   ```

   Commits, issues and pull requests show results that no session mentions, and most of them are parts of an entry or too minor for one. Where one session served several projects, give each project its own part. What was discussed and not done is no work done: leave it out, or say "decided" when it ended in a decision.

3. **Show the entries, and ask.** List only their bold sentences, under the title of their project, and leave out how you found them. Leave out what the log already says. Work that belongs to no project comes last, by the same rule, under a title you suggest for a project of its own. End with one question: whether to save them.

4. **On a yes, add them** to each `log.md`, in full. Read the file again right before you write, and put each entry in with an edit at its place: another session may be adding to it too, and writing the whole file again would lose what it added. Add below the entries that a day already has, and add the headings of a year, month or day that are missing, in their place among the others. Change nothing that is there. Make the file where there is none, and leave `README.md` alone.

Done when each result that gets an entry has one, or the user said no to it.

## Write the standup

It covers the last workday and today so far: on a Monday, everything since Friday.

`proj standup` prints it from the notes, for those days. `--since` takes another first day, and `--category` keeps to one category. From what it prints:

- **Done**: all of it. Where a project has sessions of those dates and no entry, find out what got done as `write-log` does, and write nothing.
- **Next**: the first step or two of each project.
- **In the way**: from its open questions, only what stops the work or waits on a person. One that stops nothing stays out.

Write it as the user would say it, in the first person, short enough to read out loud, without project numbers, session IDs and paths. Start with what matters most to the people who hear it, and leave out a part that is empty. When it covers more than one category, give each its own heading, so that the user can paste one without the others.

Below it, apart from what gets pasted, name what you worked out yourself because no log said it.
