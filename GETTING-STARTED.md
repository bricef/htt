# Getting started with htt

A fifteen-minute tour. By the end you'll have added a few tasks,
prioritised them, completed one, organised the rest into contexts,
logged some work against them, seen it in a report and in your
browser, and seen the rollup status. The later
sections double as the reference for every command.

If you just want the install + overview, [`README.md`](README.md) has
the quick version. This doc walks through a realistic workflow.

## Install

With a working Go toolchain:

```
$ go install github.com/bricef/htt/cmd/htt@latest
$ htt --help
```

Without one, download a binary for Linux, macOS or Windows, as the
README's [Installation](README.md#installation) section says.

The first run creates `~/.config/htt/config.yaml` with defaults. Your
task files live under `~/.htt/data/`.

```
$ htt
Could not find a configuration file.
Creating a default file at /home/you/.config/htt/config.yaml.
htt is a command line todo list manager and time tracker
…
```

Two global odds and ends: `--no-color` turns off coloured output for
any command, and `htt completion --help` explains how to install tab
completion for bash, zsh, fish or PowerShell. `htt --version` prints
the version you have.

When you use htt at a terminal it checks GitHub, at most once a day,
for a newer release, and tells you if there is one. It never gets in
the way: offline or on any error it stays silent. The README's
[Online activity](README.md#online-activity) section says exactly what
it sends and how to turn it off (`check_for_updates: false`).

## Your first task

`htt todo add` (alias `htt t a`) appends an entry to the current
context. Out of the box the current context is `todo`. Every new task
is stamped with today's date as its creation date, todo.txt style.

```
$ htt todo add buy milk
Added: 2026-05-15 buy milk
```

List what's there with `htt todo show` (alias `htt t s`, or even just
`htt todo`):

```
$ htt todo

  0 2026-05-15 buy milk

(todo): 1 tasks
```

The leading `0` is the task's index in the current context — every
command that takes a task argument uses it.

## Priorities

`htt` follows [todo.txt](http://todotxt.org/) priority conventions —
single letters in parentheses, from `(A)` (highest) to `(C)` (lowest).
Set a priority on an existing task with `htt todo priority` (alias
`htt t p`):

```
$ htt todo add submit timesheet
Added: 2026-05-15 submit timesheet
$ htt todo priority 1 A
Before: 2026-05-15 submit timesheet
After:  (A) 2026-05-15 submit timesheet
```

`htt todo up` and `htt todo down` move a task's priority one step (no
priority → `C` → `B` → `A`, and back down). `up` stops at `A`; `down`
takes a `C` task's priority away, and leaves a task without one as it
is. `+` and `-` are short for them: `htt todo + 1`, `htt todo - 1`.
htt keeps the list in priority order, so setting the priority moved
`submit timesheet` to the top, and `buy milk` is now task `1`:

```
$ htt todo up 1
Before: 2026-05-15 buy milk
After:  (C) 2026-05-15 buy milk
$ htt todo

  0 (A) 2026-05-15 submit timesheet
  1 (C) 2026-05-15 buy milk

(todo): 2 tasks
```

Every list is kept in priority order: `(A)` first, then `(B)` and
`(C)`, then tasks without a priority, tasks of the same priority in
the order they came. A task added with a priority goes straight to
its place, after the others of its priority, and a priority change
moves the task to its new place, so the most urgent tasks are always
at the top, and task numbers can move. A file you edit by hand lists
in that order too, and htt writes it so the next time it changes it.
The `done` list and the archive keep the order their tasks arrived
in.

A task's first words have fixed meanings in todo.txt: `x` marks it
done, `(B)` is its priority, and a date is when it was created. If
taking away a priority would leave a task starting with one of those
(lowering `(C) x foo` would leave `x foo`, which reads as done), htt
puts today's date in front instead: `(C) x foo` becomes
`2026-11-17 x foo`, still open, still "x foo", and the TUI says so.
Removing an annotation from the start of a task works the same way.
Tasks htt added already start with their created date, so this only
touches tasks you wrote by hand.

## Completing tasks

`htt todo do <id>` (alias `htt t x`) marks the task complete, stamps it
with today's date and the context it came from, and moves it into the
`done` context:

```
$ htt todo do 1
Completed: x (C) 2026-05-15 2026-05-15 buy milk context:todo
```

The first date is when it was completed, the second when it was
created.

Moving a task to `done` completes it the same way: `htt todo move 1
done` does exactly what `htt todo do 1` does, and says so in the same
words. And `htt todo add-to done` adds a task already completed, as if
you'd added it to the current context and completed it at once, for
something you've just done (the current context's own list is left as
it is):

```
$ htt todo add-to done call the plumber
Completed: x 2026-05-15 2026-05-15 call the plumber context:todo
```

`htt todo add --context done` does the same. With `done` itself the
current context, adding a task to it is refused: there's no context it
was done in.

A task that's already completed (`x …`, written so by hand, or a done
task you deleted to the archive) isn't completed again: moved or added
to `done`, it goes as it is, its dates and annotations kept, and gets
`context:` only if it has none. So a done task deleted by mistake goes
back as it was:

```
$ htt todo move --context archive 0 done
Moved x (C) 2026-05-15 2026-05-15 buy milk context:todo archived-from:done deleted-on:2026-05-16 from archive to done.
```

It goes alone, nothing asked: its subtasks stay where they are, unless
you give `--with-subtasks`, which completes the open ones and takes
them along. (`htt todo do` on such a task completes it again, with
today's date.)

The `done` context is just another file — you can browse it like any
other:

```
$ htt todo context done
Now using context: done
$ htt todo

  0 x (C) 2026-05-15 2026-05-15 buy milk context:todo

(done): 1 tasks
$ htt todo context todo
Now using context: todo
```

## Contexts

Contexts are independent task lists — useful for separating work from
personal, or carving up by project. Switch with `htt todo context`
(alias `htt t c`); a new name starts an empty context:

```
$ htt todo context work
Created context work.
Now using context: work
$ htt todo add review PR for the new auth flow
Added: 2026-05-15 review PR for the new auth flow
$ htt todo add update on-call runbook
Added: 2026-05-15 update on-call runbook
$ htt todo

  0 2026-05-15 review PR for the new auth flow
  1 2026-05-15 update on-call runbook

(work): 2 tasks
```

`htt todo context` with no argument prints the current context, as
does `htt config context`.

Add to a named context without switching using `htt todo add-to`, and
move a task between contexts with `htt todo move` (alias `mv`):

```
$ htt todo add-to home pay credit card bill
Added: 2026-05-15 pay credit card bill to home
$ htt todo move 1 home
Moved 2026-05-15 update on-call runbook from work to home.
```

`htt todo status` (alias `htt t ?`) lists every context you can switch
to (everything except `done` and the archive) and shows the current
one's tasks:

```
$ htt todo status
Available Contexts: home todo work
Current Context: work

  0 2026-05-15 review PR for the new auth flow

(work): 1 tasks
```

Context names keep only letters, digits and underscores; anything
else becomes an underscore, and `htt` tells you the name it used:

```
$ htt todo context "weekend hacks!"
Created context weekend_hacks_.
Now using context: weekend_hacks_
```

A context is its file, and a new name makes it at once, empty, so
`htt todo status` lists it and the TUI shows its tab before it has a
task. A name that's already a context's switches to it: spaces around
the name don't count, and nor does case (`Work` is `work`), since macOS
and Windows keep `Work` and `work` in one file. A name with no letter
or digit is refused. `done` and `archive` are htt's own lists of
completed and deleted tasks: `htt todo context done` switches to the
done list, as it always has, but no context is made under those names
in any other case. The TUI's `c` follows the same rules (see "New
contexts" under [Optional: interactive mode](#optional-interactive-mode)).

`htt todo add-to` and `htt todo move` name the context they write to
by the same rules, a new name making it: `htt todo move 1 Work` moves
the task into `work`, `htt todo add-to "garden plot" dig` adds to
`garden_plot`, and a name with no letter or digit is refused, as is
moving a task to the context it's in, however that's spelled. `done`
and `archive`, in any case, are htt's own lists: a task moved or added
to the archive goes as it is, and an open one moved or added to `done`
is completed, as `htt todo do` completes it (see
[Completing tasks](#completing-tasks)).

## Finding and changing tasks

`htt todo search` (aliases `query`, `q`) shows the tasks matching a
[Go regular expression](https://pkg.go.dev/regexp/syntax), matched
case-insensitively against the whole line — dates, priority and
annotations included:

```
$ htt todo search MILK

  0 2026-05-15 buy milk

(todo): 1 out of 3 tasks matched query.
```

Three ways to change a task:

- `htt todo replace <id> <new text>` (alias `r`) swaps the line for
  exactly what you type. It doesn't carry over the old priority or
  creation date:

  ```
  $ htt todo replace 0 buy oat milk
  Before: 2026-05-15 buy milk
  After: buy oat milk
  ```

- `htt todo edit <id>` (alias `e`) opens that one task in your editor
  (see [Your editor](#your-editor)), then prints the same `Before:` /
  `After:` pair. Saving it unchanged or empty changes nothing.
- Editing the whole file by hand works too: each context is a plain
  text file (see [Where your data lives](#where-your-data-lives)).

`htt todo delete <id>` (alias `rm`) removes a task from its context.
It isn't lost: it moves to the archive, annotated with where it came
from and when:

```
$ htt todo delete 1
Deleted task: 2026-05-15 submit timesheet archived-from:todo deleted-on:2026-05-15
```

`htt todo edit-archive` (alias `ea`) opens the archive in your editor
if you want to recover or prune entries, and `htt todo edit-done`
(alias `ed`) does the same for the done list. If no editor is set, or
the editor won't start or exits with an error, these, `htt todo edit`
and `htt log edit` say so (`❌ neither $VISUAL nor $EDITOR is set`)
and exit with status 1.

When you can't decide what to do next, `htt todo random` prints one
task from the current context at random.

### Your editor

`htt todo edit`, `edit-done`, `edit-archive`, `htt log edit` and `f`
in the TUI open your editor, which htt picks as git does: `$VISUAL`,
unless `TERM` is `dumb` or unset (on Windows, only `dumb`), and
otherwise `$EDITOR`. A variable that's empty counts as unset. As in
git, `EDITOR=:` opens no editor and leaves the file as it is.

The value can hold arguments, quotes and variables, as in a shell:

```
export EDITOR="code --wait"
export VISUAL="emacsclient -t -a ''"
```

A value with a space or a shell character in it runs through `sh`,
with the file as its last argument, so a path with spaces still
arrives as one argument; any other value is the editor's program
name. Editors that open the file and return straight away, as VS Code
and Sublime Text do, need telling to wait (`code --wait`, `subl -w`),
or htt reads the file back before you've changed it. On Windows,
which has no `sh`, the value is split into words at spaces, double
quotes grouping words and backslashes kept as typed:
`"C:\Program Files\Microsoft VS Code\bin\code.cmd" --wait`.

## Due dates

`htt todo add` (and `add-to`) accept a `--due` flag that takes either
an absolute date or a natural-language phrase. The phrase is resolved
to a date and stored as a `due:` annotation on the task — the file
always carries a structured date, regardless of how you typed it.

An annotation is any `key:value` word, wherever it sits in the line;
when htt rewrites a task (on a priority change or completion), every
word stays where you wrote it, annotations included, and new ones,
such as `context:` on completion, go at the end. Times (`10:30`,
`12:30pm`) and links (`https://…`, `mailto:…`, `tel:…`) look similar
but are text, not annotations.

```
$ htt todo add --due "next Friday" ship the auth refactor
Added: 2026-05-15 ship the auth refactor due:2026-05-22

$ htt todo add --due 2026-12-25 wrap presents
Added: 2026-05-15 wrap presents due:2026-12-25

$ htt todo add --due "in two weeks" review the migration plan
Added: 2026-05-15 review the migration plan due:2026-05-29
```

Phrases the parser understands include `Friday`, `next Monday`,
`tomorrow`, `in 3 days`, `in two weeks`, and absolute dates as
`YYYY-MM-DD`. A phrase the parser doesn't recognise surfaces as
an error rather than silently dropping the flag.

**Dates htt can't read.** Every line loads, whatever its dates, and
works as before. A date htt can't read is text: an impossible date
(`2026-13-45`, `2026-02-30`) or one not written `YYYY-MM-DD`
(`2026-5-3`) is just a word of the task, and a `due:` value that isn't
a `YYYY-MM-DD` date (`due:2026-02-30`, or `due:friday` typed into the
file by hand) leaves the task with no due date, so `overdue`,
`due-soon` and `--sort due` pass it by. htt points each one out on
stderr, naming the file and line:

```
$ htt todo show
warning: /home/you/.htt/data/todo.txt:2: 2026-13-45 isn't a real date, so it's text
warning: /home/you/.htt/data/todo.txt:3: due:friday isn't a YYYY-MM-DD date, so the task has no due date

  0 renew passport
  1 2026-13-45 call the bank
  2 pay rent due:friday

(todo): 3 tasks
```

A warning never changes what a command prints on stdout or its exit
status. Commands warn about the lists they read, once per line each
time they run: the current context for the `todo` commands, `status`
and `workon`, every list and `done.txt` for `htt report`, and once a
session in the REPL. Time logs are checked the same way (their
entries are tasks too): today's for the `log` commands but `log edit`,
for `status` and for `workon`, and each day's in its range for
`htt report`. The `ts:`
timestamp htt gives each entry never warns. A task you type with such a date warns as it's
written, naming the line it went to: `todo add`, `add-to`, `replace`
and `edit`, and `log add` for the time log. It's written all the
same:

```
$ htt todo add pay rent 2026-13-45
Added: 2026-05-15 pay rent 2026-13-45
warning: /home/you/.htt/data/todo.txt:4: 2026-13-45 isn't a real date, so it's text
```

Completing, deleting or moving a task doesn't warn about the list it
goes to, and the archive never warns: its tasks are deleted, and
nothing reads their dates. The TUI says it on its status line
instead.

## Sorting and filtering

`htt todo show` lists tasks in the list's order, by priority (see
[Priorities](#priorities)), subtasks indented under their parents (see
[Subtasks](#subtasks)). Two flags turn it into a view of the list
instead:

- `--sort` orders by `priority`, `created` or `due`. A `-` prefix
  reverses it, so `--sort -created` puts the newest task first.
  Tasks with no created or due date stay at the bottom either way.
- `--filter` keeps only the tasks that match: `overdue`, `due-soon`
  (due in the next seven days), `no-due`, `has-tag:NAME` or
  `priority:A`/`B`/`C`. Repeat it to combine filters; a task has to
  match every one.

```
$ htt todo show --filter overdue --sort due

  1 2026-05-08 review PR for the new auth flow due:2026-05-13
  0 (A) 2026-05-02 submit timesheet due:2026-05-14

(work): 2 of 5 tasks shown.

$ htt todo show --filter has-tag:home

  2 2026-05-10 buy milk @home
  4 2026-05-12 fix the sink +home

(work): 2 of 5 tasks shown.
```

`has-tag:home` matches `@home`, `+home` and `#home`; write
`has-tag:+home` to match only the `+` kind.

The number beside each task is still its position in the full list,
so a sorted view can look out of order. That's deliberate:
`htt todo do 1` or `htt todo delete 1` acts on the task shown as `1`,
whatever order the view is in.

## Subtasks

A task can hold other tasks, its subtasks, which can hold their own.
`htt todo add --under N` (and `add-to --under N`) adds a subtask of
task N:

```
$ htt todo add "(A) Plan the launch +work"
Added: (A) 2026-11-23 Plan the launch +work
$ htt todo add Pack the van
Added: 2026-11-23 Pack the van
$ htt todo add --under 0 Write the announcement +work
Added: 2026-11-23 Write the announcement +work p:1
Under: (A) 2026-11-23 Plan the launch +work id:1
$ htt todo add --under 0 Book the venue
Added: 2026-11-23 Book the venue p:1
Under: (A) 2026-11-23 Plan the launch +work id:1
$ htt todo add --under 2 Call three venues
Added: 2026-11-23 Call three venues p:2
Under: 2026-11-23 Book the venue p:1 id:2
$ htt todo show

  0 (A) 2026-11-23 Plan the launch +work id:1
  1   2026-11-23 Write the announcement +work p:1
  2   2026-11-23 Book the venue p:1 id:2
  3     2026-11-23 Call three venues p:2
  4 2026-11-23 Pack the van

(todo): 5 tasks
```

The links are two tags, the ones [topydo](https://github.com/topydo/topydo)
writes: a task with subtasks carries `id:N`, and each of its subtasks
`p:N`. A task gets its id when it first gets a subtask, the smallest
number no `id:` or `p:` in the file uses, and keeps it. They're
ordinary `key:value` words, so the file stays todo.txt: other tools
show them as text, and topydo shows the same tree. `show` keeps them
in the lines; `--flat` lists the lines without indenting them, and so
do sorted and filtered views and `search`, where the tags still say
what belongs to what.

Upgrading from 1.0 with a file that already uses `id:N` or `p:N` as
ordinary words (`Read p:12 of the book`)? htt can't tell them from
links, as topydo can't: from 1.1 such a task shows under the task
with that `id:`, or warns that its `p:` names no task, and the next
change htt makes writes the file in tree order. No line is lost.

**Order in the file.** htt writes every level in priority order, the
top-level tasks as a parent's subtasks (`(A)` first, those without a
priority last, ties as they were), and every subtree directly below
its parent. So the numbers read the tree top to bottom, and adding a
subtask shifts the numbers below it, as deleting a task does. A file
edited by hand or by another tool, its lines in any order, shows the
same way, and is written in this order next time htt changes it;
no line is lost or changed by the reordering. Changing a subtask's
priority moves it among its siblings, and a top-level task's among the
top-level tasks, each with its subtasks:

```
$ htt todo priority 2 B
Before: 2026-11-23 Book the venue p:1 id:2
After:  (B) 2026-11-23 Book the venue p:1 id:2
$ htt todo show

  0 (A) 2026-11-23 Plan the launch +work id:1
  1   (B) 2026-11-23 Book the venue p:1 id:2
  2     2026-11-23 Call three venues p:2
  3   2026-11-23 Write the announcement +work p:1
  4 2026-11-23 Pack the van

(todo): 5 tasks
```

**Arranging.** `htt todo nest N M` puts task N, with its subtasks,
under task M (a task can't go under itself or one of its own
subtasks); `htt todo unnest N` makes it a top-level task again, its
subtasks with it, at its priority's place among the top-level tasks
(right after the one it was under, when they share a priority):

```
$ htt todo nest 4 0
Nested: 2026-11-23 Pack the van p:1
Under:  (A) 2026-11-23 Plan the launch +work id:1
$ htt todo unnest 1
Unnested: (B) 2026-11-23 Book the venue id:2
$ htt todo show

  0 (A) 2026-11-23 Plan the launch +work id:1
  1   2026-11-23 Write the announcement +work p:1
  2   2026-11-23 Pack the van p:1
  3 (B) 2026-11-23 Book the venue id:2
  4   2026-11-23 Call three venues p:2

(todo): 5 tasks
```

**Completing.** A task with no open subtasks completes as before, and
completing the last open subtask of a task doesn't complete it.
Completing a task with open subtasks asks first:

```
$ htt todo do 0
Task 0 has 2 open subtasks.
[x] Mark it done, and leave the subtasks as they are.
[A] Mark the subtasks done too.
Anything else cancels.
```

Type `x` or `A`, exactly (a lower-case `a` cancels), and Enter. `x`
completes the task alone: its subtasks stay open, still naming it with
`p:`, and show at the top level marked `(parent done)`. `A` completes
it and every open task below it, at any depth. Anything else, or
Ctrl-D, changes nothing. Without a terminal to ask on (a script, piped
input), htt doesn't complete the task unless it's told the answer:

```
$ htt todo do 0 < /dev/null
❌ task 0 has 2 open subtasks, and there's no terminal to ask on: give --leave-subtasks to complete it alone, or --with-subtasks to complete them too
$ htt todo do 0 --leave-subtasks
Completed: x (A) 2026-11-23 2026-11-23 Plan the launch +work id:1 context:todo
$ htt todo show

  0 (B) 2026-11-23 Book the venue id:2
  1   2026-11-23 Call three venues p:2
  2 2026-11-23 Write the announcement +work p:1  (parent done)
  3 2026-11-23 Pack the van p:1  (parent done)

(todo): 4 tasks
```

`--leave-subtasks` answers `x`, `--with-subtasks` answers `A`.
`htt todo move N done` completes an open task as `do` does, so it asks
the same question, and takes the same two flags.

**Moving and deleting.** A subtree goes as one. `htt todo move N
CONTEXT` takes the task and everything below it, and lists them; the
task becomes a top-level task there, at its priority's place, and any
of their ids the other context already uses is renumbered there, the
links with it. A done task moved from the done file back to the
context it was completed in links up again: its subtasks there are
under it once more, and a subtask goes back under its parent. A task
whose only text is its `p:` can't lose it, so `move` and `unnest`
refuse it.
`htt todo delete N` archives the task and everything below it, and
lists what it archived.

**Broken links.** A `p:` naming no task (nor one completed from this
context), a loop, an `id:` on two tasks and several `p:` on one task
are pointed out on stderr, as dates htt can't read are. The tasks
affected show at the top level (a task with several `p:`, under the
first), and the lines stay as they are:

```
$ htt todo show
warning: /home/you/.htt/data/todo.txt:1: p:2 makes a loop (the task would be below itself), so it is shown at the top level
warning: /home/you/.htt/data/todo.txt:2: p:1 makes a loop (the task would be below itself), so it is shown at the top level
warning: /home/you/.htt/data/todo.txt:3: p:9 names no task, so the task is shown at the top level

  0 loop a id:1 p:2
  1 loop b id:2 p:1
  2 lost p:9
  3 fine

(todo): 4 tasks
```

The done file and the archive collect tasks from every context, so
they're always flat. In the TUI, see
[Optional: interactive mode](#optional-interactive-mode).

## Time logging

The activity log is a separate stream from todos — a record of what
you actually worked on, one file per day, each entry timestamped. An
entry means "from now on I'm doing this": its time runs until the
next entry.

- `htt log start` writes a `@start` entry.
- `htt log add <text>` (alias `htt log +`) logs what you're doing now.
- `htt workon <id>` (alias `wo`) logs a task from the current todo
  context, so you don't retype it.
- `htt log end` writes an `@end` entry, which ends the day.

Each logs the entry now, or, with `--at`, at an earlier time (see
[Logging at an earlier time](#logging-at-an-earlier-time)), and
prints the entry it logged:

```
$ htt log start
Logging entry: @start
$ htt log add reviewing the auth PR
Logging entry: reviewing the auth PR
$ htt todo

  0 2026-05-15 review PR for the new auth flow

(work): 1 tasks
$ htt workon 0
Logging entry: 2026-05-15 review PR for the new auth flow
```

`htt log show` (alias `s`) prints today's log. `htt log status`
(alias `htt log ?`) and `htt log active` both report the entry you're
on, its category and how long it has been running. Until you set up
[categories](#categories), or when none of them matches the entry, it
is `uncategorised`:

```
$ htt log show
@start ts:2026-05-15T09:00:00Z
reviewing the auth PR ts:2026-05-15T09:00:12Z
2026-05-15 review PR for the new auth flow ts:2026-05-15T10:32:08Z

$ htt log status
Currently working on: 2026-05-15 review PR for the new auth flow (uncategorised, 12m)
$ htt log active
Working on: 2026-05-15 review PR for the new auth flow (uncategorised, 12m)
```

### Breaks and the end of the day

A break is an entry like any other:

```
$ htt log add @lunch
Logging entry: @lunch
```

Give it a category that doesn't count as work (see
[Categories](#categories)) and reports leave it out of the time you
worked, while still showing it, and `htt log status` and
`htt log active` say you're not working:

```
$ htt log status
Not working: @lunch (break, 12m)
```

`htt log end` ends the day: the entry before it stops there, and
`htt log status` says so:

```
$ htt log end
Logging entry: @end
$ htt log status
Not working (day ended at 17:00)
```

An entry logged after an `@end` starts again, and the time between
them counts as nothing, so a day where `log end` marked lunch still
adds up. A day with no `@end` counts its last entry until midnight,
and `htt report` flags it, as do `htt log status` and `htt status`
for the last day you logged, with the command that ends it (see
[Logging at an earlier time](#logging-at-an-earlier-time)); today's
last entry counts until now. Each day stands alone, midnight to
midnight in your time zone: an entry still running at midnight stops
there, and the next day starts with its own first entry.

`htt log edit` (alias `e`) opens today's log file in your editor, for
fixing a typo, or moving or deleting an entry.

### Logging at an earlier time

Forgot to log something as it happened? `htt log start`, `log add`,
`log end` and `htt workon` all take `--at`, the time to log the entry
at instead of now:

- `--at 9:30` (or `09:30`): today at that time;
- `--at "yesterday 17:30"`: yesterday at that time;
- `--at "2026-05-10 08:15"`: that day at that time;
- `--at 2026-05-10T08:15`, ISO 8601, with seconds (`08:15:30`) if you
  like: that day at that time. With a zone (`Z`, `+05:30`) it's that
  instant, so a `ts:` copied from `htt log show` works (`--at
  2026-05-15T10:00:00Z`), and on the day the clocks go back it says
  which 01:30 you mean.

Times are on the 24-hour clock, in your time zone unless an ISO time
gives one, and the confirmation shows them in yours. The entry goes into
that day's log, in its place in time, so `htt log show` still reads in
order, and the confirmation says when:

```
$ htt log show
reviewing the auth PR ts:2026-05-15T10:00:00Z
@lunch ts:2026-05-15T13:00:00Z
$ htt log start --at 9:30
Logging entry: @start (at 09:30 today)
$ htt log add --at 12:15 standup @meeting
Logging entry: standup @meeting (at 12:15 today)
$ htt log show
@start ts:2026-05-15T09:30:00Z
reviewing the auth PR ts:2026-05-15T10:00:00Z
standup @meeting ts:2026-05-15T12:15:00Z
@lunch ts:2026-05-15T13:00:00Z
$ htt workon 0 --at "2026-05-10 08:15"
Logging entry: 2026-05-15 review PR for the new auth flow (at 08:15 on 2026-05-10)
```

(These `ts:` times are in UTC, as htt stores them, here the same as
the local time.) An entry at the same time as another goes after it,
so it's the one that runs. A time later than now is refused, and
nothing is logged; so is anything else htt can't read as a time:

```
$ htt log add --at 23:59 reading
❌ --at "23:59" is later than now (17:42): nothing logged
$ htt log add --at 9.30 reading
❌ --at: "9.30" isn't a time htt can read (use HH:MM for today, "yesterday HH:MM" or "YYYY-MM-DD HH:MM", on the 24-hour clock, or ISO 8601's YYYY-MM-DDTHH:MM, with :SS and a zone (Z, +05:30) if you like)
```

The usual case is a forgotten `log end`. The day runs to midnight.
`htt log status` and `htt status` look at the last day you logged
before today, up to two weeks back, and when it has no `@end` say so
on a line after the status; `htt report` flags every such day in its
range. Both give the command that ends it:

```
$ htt log status
Currently working on: 2026-05-15 review PR for the new auth flow (uncategorised, 12m)
2026-05-14 has no @end (counted to 24:00): end it with htt log end --at "2026-05-14 HH:MM"
$ htt report
…
Time logged
  2026-05-14  15h 0m worked (no @end: counted to 24:00)
              end the day with htt log end --at "2026-05-14 HH:MM"
    uncategorised  15h 0m  (counted as working)
…
$ htt log end --at "2026-05-14 17:30"
Logging entry: @end (at 17:30 yesterday)
$ htt log status
Currently working on: 2026-05-15 review PR for the new auth flow (uncategorised, 13m)
```

Give it the time you stopped, after the day's last entry: an `@end`
before it ends a stretch, and the day still runs to midnight.
`htt log active` doesn't look back, so it stays one line, for a shell
prompt; and status looks only at the last day you logged, so an older
day left without an `@end` shows only in the report.

On a day the clocks change, a time they skip or repeat is whatever Go
makes of it, and the confirmation shows the time it took: in London,
`--at "2026-03-29 01:30"` (the hour the clocks skip) is logged at
02:30.

### Categories

Categories sort your time by the entries' todo.txt tags (`+project`,
`@context`, `#tag`), in the `timelog` section of the config file:

```yaml
timelog:
  categories:            # first match wins
    - name: break
      tags: ["@break", "@lunch"]
      work: false
    - name: htt
      tags: ["+htt"]
    - name: admin
      tags: ["@email", "+admin"]
  default_category: working
```

- An entry goes to the **first** category in the list with one of its
  tags, so `+htt @lunch` is a break. A tag can be in one category
  only.
- Tags match **exactly** as written: `@break` matches `@break coffee`,
  but not `@Break`, `@breakfast` or `@break-time`.
- A category counts as work unless it says `work: false`.
- Entries no category matches are **uncategorised**: `htt report`
  lists their time on a line of its own, so a tag you haven't mapped,
  or one spelt differently (`+HTT`), stands out, and `htt log status`
  names them `uncategorised` too. (So no category can be called
  `uncategorised`: the config says so.) Whether that time
  counts as work follows the **default category**: `working`, which
  counts as work, unless `default_category` names one of your
  categories, whose `work` then decides. The default category's own
  line in the report holds only the entries its tags matched, so the
  built-in `working`, which has no tags, never has one.
- `@start` is an ordinary entry: the time between `htt log start` and
  your first real entry is uncategorised, unless you give `@start` a
  category.
- `htt workon` logs the task's text, tags included, so a task's
  `+project` picks its category. A subtask's `id:` and `p:` are left
  out.
- A category that exists only to be the default needs no tags: give
  it a name (and `work: false` if its time shouldn't count) and name
  it in `default_category`. Any other category needs at least one tag,
  or nothing could ever be in it.

**Quote the tags**: in YAML an unquoted `#` starts a comment and an
unquoted `@` can't start a value. A config htt can't use stops
`htt report` with an error naming the key:

```
$ htt report
❌ config: timelog.categories: category 3 (admin): no tags, and it isn't the default category, so no entry can be in it; list its tags, or make it the default category
```

`htt log status`, `htt log active` and `htt status` carry on: they
warn on stderr, and show the entry without its category until you fix
the config:

```
$ htt log status
warning: config: timelog.categories: category 3 (admin): no tags, and it isn't the default category, so no entry can be in it; list its tags, or make it the default category; showing entries without their categories
Currently working on: review the PR +htt (1h0m)
```

The log files themselves don't change: categories are read from the
tags each time, so changing them recounts past days too.

## Reports

`htt report` summarises a period: tasks completed, tasks added, tasks
deleted, and time logged per day. `--since` takes a date
(`YYYY-MM-DD`) or a duration counted back from now (`7d`, `2w`,
`24h`); the default is `7d`. For a week or a month, see
[A week or a month](#a-week-or-a-month).

```
$ htt report --since 2d
Activity since 2026-05-13 (48h 0m)

Completed (1)
  todo:
    (C) buy milk                                       2026-05-15

Added (3)
  todo:
    (C) buy milk                                       2026-05-15
  work:
    review PR for the new auth flow                    2026-05-15
    update on-call runbook                             2026-05-15

Deleted (0)
  (none)

Time logged
  2026-05-13  14h 15m worked (no @end: counted to 24:00)
              end the day with htt log end --at "2026-05-13 HH:MM"
    break             45m
    htt            6h 10m
    admin           8h 0m
    uncategorised      5m  (counted as working)
  2026-05-14    7h 0m worked
    break           1h 0m
    htt            4h 50m
    admin          1h 30m
    uncategorised     40m  (counted as working)
  2026-05-15   1h 44m worked (in progress)
    uncategorised  1h 44m  (counted as working)
  Total: 22h 59m worked
    break          1h 45m
    htt            11h 0m
    admin          9h 30m
    uncategorised  2h 29m  (counted as working)
```

Time logged gives each day's worked time, then its time in each
category, breaks included, and the same totals for the period. The
`uncategorised` line is the time of entries no category matched,
never folded into a category's line, and says which category it
counts as: the default category, whose `work` decides whether it is
worked (here `working`, so it is). If time shows up there that you
meant to categorise, look for a tag missing from your categories, or
spelt differently. A day without an `@end` is counted to midnight and
flagged, with the command that ends it: fill in the time you stopped
(see [Logging at an earlier time](#logging-at-an-earlier-time)).
Today's last entry counts until now, in progress.

A task added and completed in the period counts under both Added and
Completed, by the context it was in; a deleted task is listed only
under Deleted.

### A week or a month

`--week` reports a week, Monday to Sunday, and `--month` a calendar
month, with the figures `htt gui` shows (see
[The time log in your browser](#the-time-log-in-your-browser)), so
the terminal and the browser agree. Without a date they report this
week or this month; with one, the week holding that date (`--week
2026-11-04`) or that month (`--month 2026-10`, or a date in it, such
as `--month 2026-10-15`). The tasks are those of the period: from its
first day to its last, or to now.

```
$ htt report --week
Activity in the week 2026-11-16 to 2026-11-22 (so far: 5 of 7 days)

Completed (1)
  todo:
    ship the GUI +htt                                  2026-11-18

Added (1)
  todo:
    write the report periods plan +htt                 2026-11-17

Deleted (0)
  (none)

Time logged
  2026-11-16  7h 55m worked
    break              45m
    htt             7h 25m
    admin              30m
  2026-11-17  14h 5m worked (no @end: counted to 24:00)
              end the day with htt log end --at "2026-11-17 HH:MM"
    break              45m
    htt             13h 5m
    admin              30m
    uncategorised      30m  (counted as working)
  2026-11-18  7h 10m worked
    break              40m
    htt             6h 55m
    uncategorised      15m  (counted as working)
  2026-11-19  1h 30m worked
    admin           1h 30m
  2026-11-20   8h 5m worked
    break              40m
    htt             7h 45m
    admin              20m
  Total: 38h 45m worked
    break           2h 50m
    htt            35h 10m
    admin           2h 50m
    uncategorised      45m  (counted as working)

  Worked               38h 45m
  Breaks               2h 50m
  Average working day  7h 45m
  Counted to midnight  10h 45m
  Days without @end    2026-11-17
```

The week lists each day as `--since` does, with the week's totals,
then its figures: worked time, breaks, the average working day
(worked time ÷ the days with worked time), the time counted to
midnight on days without `@end`, and those days. The heading says how
far into the week today is: this week's figures are over the days so
far, today included.

```
$ htt report --month 2026-10
Activity in October 2026

Completed (1)
  todo:
    release v0.4.0 +htt                                2026-10-29

Added (2)
  todo:
    release v0.4.0 +htt                                2026-10-06
    answer the survey @email                           2026-10-12

Deleted (0)
  (none)

Time logged
  Worked               151h 20m
  Average week         34h 10m
  Average working day  6h 52m
  Breaks               16h 43m
  Uncategorised        3% of worked
  Days without @end    2026-10-15

  Week                      Days   Worked  Breaks
  2026-10-01 to 2026-10-04     4  13h 19m  1h 16m
  2026-10-05 to 2026-10-11     7   34h 2m   4h 9m
  2026-10-12 to 2026-10-18     7   43h 6m  3h 57m
  2026-10-19 to 2026-10-25     7  28h 21m  3h 30m
  2026-10-26 to 2026-10-31     6  32h 32m  3h 51m

  Weekday    Average worked  Days
  Monday             6h 57m     4
  Tuesday            6h 52m     4
  Wednesday          4h 57m     4
  Thursday           8h 16m     5
  Friday             6h 40m     5
  Saturday              18m     5
  Sunday                 0m     4

  Category          Total  Of worked  Per week 1-15  Per week 16-31  Change
  break           16h 43m          -          4h 6m          3h 27m    -16%
  htt            134h 36m        89%        34h 56m          26h 7m    -25%
  admin            12h 4m         8%         2h 46m          2h 41m     -3%
  uncategorised    4h 40m         3%            58m           1h 7m    +15%
```

The month has no line per day. Its figures come first: worked time,
the average week (worked time ÷ the days × 7), the average working
day, breaks, uncategorised time as a share of worked time (or, when
your default category isn't work, its time and what it counts as),
and the days without `@end`. Then its weeks, Monday to Sunday, the
first and the last cut at the month's edges; each weekday's average
worked time, and over how many days; and each category with time:
its total, its share of worked time (`-` for one that isn't work),
its time per week from the 1st to the 15th and from the 16th to the
end, and the change. This month's figures are over the days so far,
today included; its weeks are all listed, those to come empty. A
figure there isn't, such as an average over no days, is `-`.

`--week`, `--month` and `--since` exclude each other, and a date goes
only after `--week` or `--month`.

## The time log in your browser

`htt gui` draws the time log in your browser: each day as a timeline
coloured by category, the week's totals, and a report for the month.
htt serves the page itself, from the binary, on your computer only:

```
$ htt gui
htt gui: http://127.0.0.1:41731/ (Ctrl-C to stop)
```

It opens that address in your default browser and serves until you
press Ctrl-C, which stops it within a second (press it again not to
wait); the browser stays open. `--no-open` only prints the address,
for you to open (in another browser, say), and `--port 8080` serves on
that port rather than on a free one. The address is plain, with
nothing secret in it: with `--port` it's the same every time, so you
can bookmark it. htt listens on 127.0.0.1 only, so no other computer
can reach it, and it only reads your logs.

While `htt gui` runs, anyone with an account on your computer can open
that address and see your time log, as they could any page served on
127.0.0.1. On a computer you share with others, stop it when you're
done.

The page has two views, **Week** and **Month**, each with ‹ Previous,
This week (or month) and Next ›. The address keeps the one you're on,
`#week/2026-11-16` for the week holding that day or `#month/2026-10`
for October, so you can bookmark it; with `--port`, the bookmark works
whenever `htt gui` runs.

**Week**, Monday to Sunday:

- The figures: worked time, breaks, the average working day, the time
  counted to midnight on days without `@end`, and those days.
- *Day by day*: a timeline per day, each entry from its start to the
  next one, in its category's colour. A day without `@end` is drawn to
  midnight, faded, dashed and labelled `no @end`; today's running
  entry ends at a mark for now; an empty day says `nothing logged`,
  and the days to come `not yet`. It opens on the hours you logged;
  *Whole day* zooms out to midnight to midnight and back, and the
  slider or Ctrl + scroll zoom, dragging pans. Hover an entry for its
  text, times, duration and category; click to pin it under the chart.
- *Week totals*: a bar per day, its time stacked by category, labelled
  with worked time and breaks; then the week's time per category.

**Month**, a calendar month:

- The figures: worked time; the average week (worked time ÷ days ×
  7); the average working day (worked time ÷ days with worked time);
  breaks; uncategorised time as a share of worked time; and the days
  without `@end`.
- *Worked per day*: a calendar, darker for more, a day without `@end`
  outlined.
- *Weeks*: each Monday-to-Sunday week's time by category, the first
  and the last cut at the month's edges (their days are under them),
  and the average week, dashed.
- *Average week*: each weekday's average day over the month.
- *Category trends*: for each day, each category's time in the 7 days
  up to it, so its hours per week; the first days reach into the month
  before.
- A table of the categories: each one's time in the month, its share
  of worked time, its hours per week from the 1st to the 15th and from
  the 16th to the end, and the change.

For this week or month, the figures are over the days so far, today
included, and the page refreshes itself every minute; any page
refreshes when you come back to it. `htt report --week` and `--month`
print the same figures in the terminal (see
[A week or a month](#a-week-or-a-month)).

The categories are your `timelog.categories` (see
[Categories](#categories)), in their order. The ones that count as
work get strong colours (teal, amber, violet, …), the others muted
ones, and uncategorised time is grey. The page follows your system's
light or dark setting. htt reads the config when `htt gui` starts, so
restart it after changing your categories. A config htt can't use
shows its error in the page, naming the key as `htt report` does, and
on stderr:

```
$ htt gui
htt gui: http://127.0.0.1:41731/ (Ctrl-C to stop)
warning: config: timelog.categories: category 2 (htt): "htt" isn't a tag (want +project, @context or #tag); the page shows it until you fix it and restart htt gui
```

## The rollup

`htt status` (alias `htt ?`) is the one command that combines both:
current activity, every context, and the current context's tasks.
It's the natural "where am I?" command. Like `htt log status`, it
says on a line after the first when the last day you logged has no
`@end` (see [Logging at an earlier time](#logging-at-an-earlier-time)).

```
$ htt status
Currently working on: 2026-05-15 review PR for the new auth flow (uncategorised, 24m)
Available Contexts: home todo work
Current Context: work

  0 2026-05-15 review PR for the new auth flow

(work): 1 tasks
```

## Scripts and agents

Two flags make the `todo` commands safe to drive from a script, or
from an LLM agent such as Claude Code (`htt help agents` prints the
guide for agents; see the README's
[Using htt with an LLM agent](README.md#using-htt-with-an-llm-agent)).

**`--context NAME`** runs a `todo` command, or `htt workon`, on that
context without switching to it: your current context, which the TUI
and every other command follow, stays where it is.

```
$ htt todo show --context work

  0 (B) 2026-05-15 write the report +work
  1 2026-05-15 buy milk
  2 2026-05-15 call the bank
  3 2026-05-15 renew the passport

(work): 4 tasks
$ htt todo add --context home pay the gas bill
Added: 2026-05-15 pay the gas bill
$ htt todo context
todo
```

The name is read as `htt todo context` reads it (spaces around it and
case don't count, and `done` and `archive` are the done list and the
archive), but it has to be a context you have, or your current one: a
typo is an error, never a new list.

```
$ htt todo show --context wrok
❌ --context: no context named "wrok"; htt todo context wrok makes one
```

`htt todo status --context work` lists your contexts and your current
one as ever, then `Showing Context: work` and work's tasks.
`htt todo context`, `add-to`, `edit-done` and `edit-archive` don't
take `--context`, and say why.

**`--expect LINE`** makes a command that takes a task number act only
on the task whose line is LINE: task N if it still is, or else the one
task in the list with that line. Otherwise it changes nothing, and
says why. Task numbers move after most changes (completing, deleting
or moving a task closes its gap, and adding a task with a priority, or
changing one, moves it to its place in the list), so a script that
lists the tasks once and then makes several changes by their numbers
would hit the wrong tasks. With `--expect`, every change planned from
one listing finds its task:

```
$ htt todo do 1 --context work --expect "2026-05-15 buy milk"
Completed: x 2026-05-15 2026-05-15 buy milk context:work
$ htt todo priority 3 A --context work --expect "2026-05-15 renew the passport"
Before: 2026-05-15 renew the passport
After:  (A) 2026-05-15 renew the passport
$ htt todo do 1 --context work --expect "2026-05-15 buy milk"
❌ complete task: task 1 isn't "2026-05-15 buy milk", and no task in work has that line: it changed or went; nothing was changed
```

`renew the passport` was task 2 by then; `htt todo priority 3 A` alone
would have found no task 3. LINE is the task's whole line, as the file
has it and as `htt todo show --flat` prints it after the number, and
must match exactly. `do`, `delete`, `priority`, `up`, `down`,
`replace`, `move`, `nest`, `unnest`, `edit` and `htt workon` take it;
`nest N M` takes `--expect-parent` for M, and `add --under N` for N.
When two tasks have the line and neither is task N, htt can't tell
which you mean, and changes nothing.

A change rewrites the line of the task it changes: `priority`, `up`
and `down` its priority, `nest` adds `p:` to the task and `id:` to the
parent, `add --under` adds `id:` to the parent, and `unnest` drops
`p:`. For a second change to the same task or parent, give the line
htt printed after the first (`After:`, `Nested:`, `Under:`,
`Unnested:`), or list again. In a script, put LINE in single quotes,
so the shell leaves a `$` or a backtick in it alone.

## Where your data lives

```
~/.config/htt/config.yaml          ← config (see Configuration below)
~/.config/htt/repl-history         ← commands typed in `htt repl`
~/.htt/data/                       ← all task files
  current-context                  ← name of the active context
  todo.txt                         ← one file per context
  work.txt
  home.txt
  done.txt                         ← completed tasks
  archive.txt                      ← deleted tasks
  *.txt.bak                        ← the previous version of each file
  .htt.lock                        ← htt's lock (see below)
  timelogs/                        ← daily activity logs
    2026-05-15.log
    2026-05-14.log
    .htt.lock
    …
~/.cache/htt/update-check.json     ← when htt last checked for a new release
```

Each context file is plain todo.txt format — one task per line, no
header. You can edit them by hand; `htt` rewrites a file only when a
command changes it, keeping the previous version as `.bak`. Anything
else in the data directory, such as a `.git/` if you keep it under
version control, htt leaves alone.

### Using htt from several places at once

You can run htt in several places at once: the TUI in one terminal,
commands in another, a script adding tasks, the REPL. Nothing one of
them saves is lost to another. Each change takes htt's lock (the
`.htt.lock` files; the operating system lets go of it if htt stops),
reads the files afresh, and writes them whole: a new file is written
beside the old and put in its place in one step, so anything reading a
file sees all of it, never half. If another htt is busy with your
files for more than a few seconds, the command says `another htt is
busy with your files; try again` and changes nothing.

Your editor, topydo or a sync tool doesn't take htt's lock, but htt
checks just before writing that nothing changed a file since it read
it, and if something did, makes its change again on the new version,
so both are kept. A file that keeps changing under it is left alone:
`<file> keeps changing; nothing was saved`. Two things stay as they
are with plain files: a task number is read when the command starts,
so if another htt or your editor added or removed a task above it
since you last looked, `htt todo do 3` acts on whatever is task 3
then, unless you give it the task's line with `--expect` (see
[Scripts and agents](#scripts-and-agents)); and an editor saving at
the very instant htt does can still overwrite htt's change, or htt
the editor's. A command that waits for
you, `htt todo edit` while your editor is open or the question `htt
todo do` asks about open subtasks, follows its task by its text from
then on: if the task changed or went meanwhile, nothing is saved, and
`todo edit` says where your edit is kept. The TUI acts on the task it
shows, by its text, and shows changes made elsewhere within a second.

On Windows, `~` is your user folder, such as `C:\Users\you`: the config
is `C:\Users\you\.config\htt\config.yaml`, and the task files are in
`C:\Users\you\.htt\data\`. The update check's file is in your user
cache directory: `~/.cache/htt/`, as above, on Linux,
`~/Library/Caches/htt/` on macOS and `%LOCALAPPDATA%\htt\` on Windows.

`htt config where-data` prints the data directory if you ever forget
where it lives.

## Configuration

htt reads `config.yaml` from the directory you run it in, if there is
one, and otherwise from `~/.config/htt/`. A `config.yaml` in your
current directory therefore overrides your normal settings — handy for
a throwaway task list, surprising if you didn't expect it.

`htt config yaml` prints the settings in effect. The keys:

| Key                   | Default                         | What it's for                                         |
| --------------------- | ------------------------------- | ----------------------------------------------------- |
| `data_path`           | `~/.htt/data`                   | where the context, done, archive and timelog files live |
| `tracker_path`        | `~/.htt/data`                   | where the `current-context` pointer lives             |
| `config_path`         | `~/.config/htt/config.yaml`     | the config file itself (informational)                |
| `no-color`            | `false`                         | `true` does what `--no-color` does, every time        |
| `tui.theme`           | `default`                       | the TUI's colour theme (see [Colours and themes](#colours-and-themes)) |
| `tui.colors`          | unset                           | per-colour overrides on top of the theme              |
| `check_for_updates`   | `true`                          | check GitHub for a newer release, at most once a day (see [Online activity](README.md#online-activity)) |
| `timelog.categories`  | unset                           | categories for time-log entries, by tag (see [Categories](#categories)) |
| `timelog.default_category` | `working`                 | the category of entries no category matches (see [Categories](#categories)) |

The `config` subcommands print single values: `htt config where-data`
(the data directory), `htt config dir` (the config directory, the one
holding the `config.yaml` in effect: `~/.config/htt`, or the current
directory when htt is reading a `config.yaml` there) and `htt config
context` (the current context).

## Optional: interactive mode

`htt interactive` (or `htt i`) launches a full-screen TUI over the same
files. The keys:

| Key                  | Does                                            |
| -------------------- | ----------------------------------------------- |
| `↑`/`k`, `↓`/`j`     | move between tasks                              |
| `PgUp` / `PgDn`      | previous / next page of a long list             |
| `g` / `G` (`Home`/`End`) | first / last task                           |
| `:`                  | command mode — type a task number and press `Enter` to go to it, `Esc` to cancel |
| `←`/`h`, `→`/`l`     | switch context tab                              |
| `c`                  | new context: type its name, `Enter` to make it, `Esc` to cancel |
| `/`                  | search (see below); `Enter` applies it, `Esc` clears it |
| `x`                  | complete the task (one with open subtasks asks first: `x`, `A` or any other key to cancel) |
| `d`                  | delete the task, with its subtasks (they move to the archive) |
| `m`                  | move the task, with its subtasks, to another context: type its name (`Tab` completes), `Enter` to move, `Esc` to cancel; to `done`, it completes an open task, as `x` does |
| `+` / `-`            | raise / lower its priority                      |
| `n` or `a`           | add a task: type it, `Enter` to add, `Esc` to cancel |
| `e`                  | edit the task: change it, `Enter` to save, `Esc` to cancel |
| `s`                  | add a subtask of the task                       |
| `Tab`                | nest the task under the task above it at its level |
| `Shift-Tab`          | unnest the task a level                         |
| `Space`              | fold or unfold the task's subtasks              |
| `f`                  | edit the current tab's file in your editor      |
| `?`                  | show or hide the full keymap                    |
| `q`, `Esc`, `Ctrl-C` | quit (`Esc` clears a search first, if there is one) |

**Command mode.** Type `:102` and press `Enter` to select task 102 in
the current tab. Use the number `htt todo show` gives it, even in a
search. Spaces around the number don't matter. Folded parents open
to show the task. If the search hides it, htt clears the search and
says so on the status line.

If there's no such task or htt doesn't recognise the command, the
status line says why and the command stays open for you to correct.
`Esc` or `Enter` on an empty line cancels it.

**Searching.** `/` opens a search box above the list, which narrows as
you type. Each word is either one of the filters `htt todo show
--filter` takes (`overdue`, `due-soon`, `no-due`, `has-tag:NAME`,
`priority:A`) or text, matched loosely against the whole task line
(`mlk` finds "milk"; case doesn't matter). A task has to match every
word: `priority:A home` finds priority-A tasks mentioning "home".
`Enter` applies the search, and the line above the list then shows it
(`search: priority:A home · 2 of 12 (esc clears)`); the characters the
text words matched are underlined. Tasks keep their
numbers in a search, and everything you do acts on the task under the
cursor, so `x` completes exactly the task you see. A search stays in
place when you complete, delete or reprioritise a task, and when you
switch tabs; `Esc` clears it. `Enter` on a search that matches nothing
clears it.

The list is in priority order (see [Priorities](#priorities)), so a
task added, or one whose priority you change with `+`, `-` or an edit,
goes to its place, and the cursor goes with it. After `f`, and when a
change made elsewhere shows, the cursor stays on the task it was on.

**Subtasks.** The list shows the tree (see [Subtasks](#subtasks)),
unfolded, each subtask indented under its parent; the `id:` and `p:`
tags are drawn in the theme's muted colour, so the task's own words
stand out. `Space` folds a task's subtasks away (the row ends
`(3 folded)`) and back; a search looks through folded tasks too. `s`
opens the task input for a subtask of the selected task, its preview
showing the `p:` it gets. `Tab` makes the selected task, with its
subtasks, a subtask of the task above it at the same level, as in an
outliner (for a top-level task, the top-level task above it, however
many subtasks lie between); `Shift-Tab` makes it a sibling of its
parent, after the parent's subtasks. Either way it takes its place
among its new siblings by priority, and the cursor stays on it. The
first task at its level and a top-level task stay put, and the line
above the keymap says why. `x` on a task with open subtasks asks the
same question as `htt todo do`, on that line; the next key answers it.
A broken link is mentioned there too, as dates htt can't read are.

**Adding and editing.** `n` opens an empty task input; `e` opens the
task under the cursor in it, to change any part of the line. As you
type, the line below shows the task exactly as it will be saved, in
the list's colours: a new task gets today's date after any priority,
as `htt todo add` gives it. An edit is saved where the task was,
unless it changes the task's priority: then the task moves to its
place, as with `+` and `-`.

- **Due dates in words.** `due:friday`, `due:tomorrow` or, quoted,
  `due:"in two weeks"` are saved as `due:YYYY-MM-DD`, read the same
  way as `htt todo add --due` (a hyphen also works:
  `due:next-friday`). A due date htt can't read stops the save, and
  the line below says why; nothing you typed is lost.
- **Tags.** Start a tag (`+`, `@` or `#`) and press `Tab` to complete
  it from the tags you've used in any tab, most used first;
  `Ctrl-N` / `Ctrl-P` step through the others.
- **Notes.** The input also points out words that won't mean what
  they look like: `(a)` (priorities are capitals), `(B)` after the
  start of the task (it's text there), a priority other than A, B or
  C, a date htt can't read like `2026-13-45` or `2026-5-3` (see
  [Dates htt can't read](#due-dates)), or an `x` at the start of a
  new task (it marks the task done). These save as typed.

Tasks in the done tab can't be added or edited here; `f` opens
`done.txt` if you need to.

**New contexts.** `c` opens the input for a new context's name. When
htt will store the name differently (see [Contexts](#contexts)), the
line below says how: `weekend hacks!` will be `weekend_hacks_`.
`Enter` makes the context, with its file, empty, shows its tab, and
makes it the current context, as switching tabs does. A name that's
already a context's switches to that tab instead; case doesn't count,
since macOS and Windows keep `Work` and `work` in one file. `done` and
`archive`, htt's own lists, and a name with no letter or digit are
refused: the line above the keymap says why, and the input stays open
to change it. `Esc` cancels.

**Moving tasks.** `m` moves the task under the cursor, with its
subtasks, to another context. It opens an input for the context's name:
`Tab` completes it from the other contexts, `done` and `archive`
included (`Ctrl-N` / `Ctrl-P` step through the others that match), and
while the input is empty the line below lists them. As you type, that
line says what `Enter` will do when it's more than moving the task to a
context there: `new context garden_plot` for a name no context has,
the name htt will store when it isn't what you typed (`Work` will be
`work`, as for `c`), or, for `done`, `completes the task, as x does`.
`Enter` moves the task as `htt todo move` does: it becomes top-level
there, ids that clash are renumbered, and a done task moved from the
done tab back to the context it was completed in links up with its
subtasks again. You stay on the tab you were on, the cursor on the task
that took the moved one's place, and the line above the keymap says
so: `Moved "Book the venue" and 1 subtask to work.` The context the
task is in (however it's spelled), a name with no letter or digit, and
a task whose only text is its `p:`, which it would lose (the archive
takes it as it is), are refused there, and the input stays open to
change the name. `Esc` cancels.

`done`, in any case, completes the task instead of moving it: `Enter`
closes the input and does what `x` does on that task, asking first
about its open subtasks (`x`, `A`, or any other key to cancel), with
`x`'s messages. A task already completed moves there as it is, alone,
without the question, as `htt todo move N done` moves it; the line
below the input then says `already completed; moves as it is`. On the
done tab, `done` is the task's own context, and refused as such.

`f` hands the terminal to your editor (see [Your editor](#your-editor))
and reloads the file when the editor exits, in priority order, the
cursor on the task it was on (or on its row, if you changed that
task). If no editor is set, or the editor won't start or exits with
an error, the TUI says so on a line above the keymap and carries on;
after an editor error it still reloads, in case the file was saved.

When a tab shows tasks with dates htt can't read (see
[Dates htt can't read](#due-dates)), the same line says so for the
first, with a count of the rest: `Task 1: 2026-13-45 isn't a real
date, so it's text (and 1 more date warning in this list).` Each
line is mentioned once a session.

The TUI works on the same data files as the CLI — you can switch
between them in the same session without anything getting out of sync.
While it's open, a change made elsewhere (a command in another
terminal, your editor) shows within a second, the cursor staying on
the task it was on; and every key acts on the file as it is then, on
the task you see, found by its text. If that task was changed or
removed elsewhere, nothing happens, and the line above the keymap says
so (see [Using htt from several places at
once](#using-htt-from-several-places-at-once)). So does a change that
can't be saved, because another htt is busy with your files or the
disk refuses (full, read-only): nothing changes, and the TUI stays
open for you to try again.

### Colours and themes

The TUI's colours come from a theme, set in the `tui` section of the
config file. The built-in themes are `default` (htt's own palette),
`monokai`, `vscode` (VS Code's Dark+), `vscode-light` (Light+),
`dracula`, `nord`, `solarized-dark`, `solarized-light` and `gruvbox`;
`htt interactive --help` lists them too.

```yaml
tui:
  theme: monokai
```

Override any of the theme's colours under `colors`, by role:

```yaml
tui:
  theme: nord
  colors:
    accent: "#ebcb8b"
    selection: "#5e81ac"
```

| Role         | Colours                                                              |
| ------------ | -------------------------------------------------------------------- |
| `foreground` | the `htt` title, text on the selected tab and task, and the fill of the done tab and the new-task input |
| `background` | text drawn on that fill                                              |
| `selection`  | the selected tab and task                                            |
| `accent`     | the new-task prompt and the status line                              |
| `muted`      | borders, keys in the help bar, the new-task placeholder              |
| `help`       | descriptions in the help bar                                         |
| `separator`  | separators in the help bar                                           |
| `priority_a`, `priority_b`, `priority_c` | a task's priority: `(A)`, `(B)`, `(C)`   |
| `plus_tag`, `at_tag`, `hash_tag` | tags: `+garden`, `@phone`, `#idea`               |
| `annotation` | `key:value` annotations, such as `due:2026-05-20` (a time like `10:30` or a link like `https://…` is text) |
| `date`       | the created-on and completed-on dates at the start of a task         |

The task-line colours (the last four rows) paint every task row but
the selected one, which keeps `foreground` on `selection`. A word
gets its colour only where todo.txt gives it that meaning: `(A)` is a
priority at the start of a line, but just text after it. While you
search, the characters the search matched are underlined.

A colour is a hex value (`"#rrggbb"` or `"#rgb"`) or an ANSI colour
number (`0`–`255`). **Quote hex values**: unquoted, YAML reads
everything from the `#` on as a comment. A misspelt theme or role, or
a colour htt can't read, stops `htt interactive` with an error naming
the valid choices.

The TUI doesn't paint the whole screen: the background, tabs that
aren't selected, and the plain words of tasks keep your terminal's
own colours. Pick a theme that suits your terminal; a light theme on a
dark terminal leaves the title hard to read. Colours are adapted to
what your terminal supports (true colour, 256 or 16 colours).

The TUI writes nothing outside its own screen. If something goes
wrong (say it closes unexpectedly), run it with `--log-file` and it
appends what it's doing to that file. The log is written at **debug**
level, the most detailed, unless you pick another with `--log-level`:

| `--log-level` | What gets logged                                        |
| ------------- | ------------------------------------------------------- |
| `debug`       | every action the TUI runs (each keypress)               |
| `info`        | the TUI starting and exiting                            |
| `warn`        | an action that can't run right now, like completing a task in the done tab or editing with no editor set |
| `error`       | an action or the editor failed, with the reason; most action failures also close the TUI, editor failures don't |

Each level also includes the levels below it in the table.

```
$ htt interactive --log-file ~/htt-tui.log
# in another shell:
$ tail -f ~/htt-tui.log
time=2026-11-02T10:15:02.114Z level=INFO msg="tui started" context=todo
time=2026-11-02T10:15:04.870Z level=DEBUG msg=action action="move down"
time=2026-11-02T10:15:05.392Z level=DEBUG msg=action action=do
```

`--log-level` needs `--log-file`; on its own it's an error.

## Optional: REPL mode

`htt repl` opens a todo-mode shell — handy for a focused pass over
your tasks without retyping `htt todo` on every line. It shows the
current context, then prompts. Each command clears the screen, then
shows the line you typed, the command's output, and the context again
with the command's effect:

```
htt(work)> add update on-call runbook
Added: 2026-05-15 update on-call runbook

  0 (A) 2026-05-15 ship the auth refactor
  1 2026-05-15 review PR for the new auth flow
  2 2026-05-15 update on-call runbook

(work): 3 tasks
htt(work)>
```

The output stays on screen until your next command. If it and the
list together are taller than the terminal, the top of the output
scrolls back, as in any shell.

Commands without a prefix dispatch as `todo <cmd>`: `add foo`,
`delete 0`, `up 1`, `do 0`, `context home`. Prefix a line with `/`
to escape to a full CLI command: `/log start`, `/report --since 7d`.
`/interactive` (or `/i`) opens the TUI on the REPL's screen. Quit it
(`q`, `Esc` or Ctrl-C, as outside the REPL) and you're back at the
prompt, with the context redrawn as after any command: the one the
TUI left current, with what you changed in it. Up/down arrows still
walk your history. The TUI needs a terminal, so a REPL reading from a
pipe says so instead. `/gui` and `/repl` are disabled inside the REPL
(no server waiting for a Ctrl-C that would end the REPL too, no
recursive prompts). `/help` shows the REPL's own help.
Quotes group words as they do in a shell, so a line means the same
in the REPL as in a terminal: `/log end --at "yesterday 17:30"`,
`/log add --at='2026-11-17 9:00' filing`, or `add "buy milk"` (the
quotes are dropped, as the shell drops them). An apostrophe inside a
word stays as typed, so `add call Sam's dentist` keeps its `'`, and
so does a quote nothing closes; the shell would wait for the closing
quote instead. Backslashes, `$` and `*` are plain text.

Exit with Ctrl-D, Ctrl-C, or by typing `quit`, `exit`, or `q`. An
empty Enter clears the last output and redraws the context. Up/down
arrows walk the commands you've typed, earlier sessions included:
they're kept in `repl-history` in the config directory
(`htt config dir`). Warnings about dates htt can't read show once a
session.

## Where to go next

- `htt help <command>` for the full flag list on any subcommand.
- [`docs/architecture.md`](docs/architecture.md) for the package
  layout and how to add features.
- [`TODO.md`](TODO.md) for the wishlist and known issues, and
  [GitHub Issues](https://github.com/bricef/htt/issues) for scoped
  work — happy to take pull requests.
