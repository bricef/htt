# htt for agents and scripts

htt keeps the user's todo lists and time log as todo.txt files, and
the `htt` command reads and changes them. This guide is for an LLM
agent or a script using that command; `htt help agents` prints it.

## The files

`htt config where-data` prints the data directory. In it, each
`NAME.txt` is a context, a list: `todo.txt`, `work.txt`, …
(`htt todo status` lists them, and the user's current context).
`done.txt` holds completed tasks, each with `context:NAME`;
`archive.txt` deleted ones; `timelogs/YYYY-MM-DD.log` the time log, a
file a day. The rest is htt's own.

A line is a task:

```
x (A) 2026-12-05 2026-12-01 call the bank +money @phone due:2026-12-10 context:work
```

`x` first: done. `(A)`: the priority; htt sets `A` (highest) to `C`,
and a task with none ranks below `C`. Dates are `YYYY-MM-DD`: a done
task's completion date, then the creation date. `+project`, `@context`
and `#tag` are tags; a `key:value` word is an annotation. A parent
task has `id:N` and each of its subtasks `p:N`; htt keeps subtasks
right below their parent.

## Reading

Reading is always safe: htt replaces a file whole, in one step. Read
the files, or list a context:

```
htt todo show --flat --context work
```

Each task is its number, a space, and its line exactly as in the file.
Without `--flat`, subtasks are indented two spaces a level, and a task
whose parent is done ends `  (parent done)`. Take task numbers from
this listing, not from the file. `--context done` and `--context
archive` list those. The time log: `htt log show` (today),
`htt report --since 7d`, `htt report --week`, `htt report --month`.

## Changing

Change tasks only through htt, never by editing the files: htt locks
them, keeps the `id:`/`p:` links and the order, and checks each task
is the one meant.

- **Always give `--context NAME`**, so you neither depend on nor change
  the user's current context. Never run `htt todo context NAME`: it
  switches the user's context (and makes one if it's new). A name that
  isn't a context's is an error.
- **Always give `--expect LINE` with a task number**: the task's whole
  line as the listing showed it. Numbers shift after most changes;
  with `--expect`, htt finds the task by its line, or refuses, changing
  nothing. So all the changes planned from one listing can use its
  numbers.

```
htt todo add --context work -- "(B) call the bank +money due:2026-12-10"
htt todo add --context work --under N --expect-parent "LINE" -- "draft the letter"
htt todo do --context work --expect "LINE" --leave-subtasks N
htt todo priority --context work --expect "LINE" N B
htt todo up --context work --expect "LINE" N
htt todo down --context work --expect "LINE" N
htt todo replace --context work --expect "LINE" N -- "(B) 2026-12-01 the whole new line"
htt todo move --context work --expect "LINE" N home
htt todo nest --context work --expect "LINE" --expect-parent "PARENT LINE" N M
htt todo unnest --context work --expect "LINE" N
htt todo delete --context work --expect "LINE" N
htt workon --context work --expect "LINE" N
```

Quote each line, and put `--` before a task's text, so a word starting
with `-` isn't a flag. `add` dates the task, and `--due` takes a date
or a phrase (`--due friday`). `replace` writes exactly the text given,
so keep the priority and date. `delete` archives the task and its
subtasks; `move` takes them along, and makes its target if no context
has that name, so check the name in `htt todo status` first.

Nothing may wait for a person. `do` on a task with open subtasks needs
`--leave-subtasks` (complete it alone) or `--with-subtasks` (them
too). Use `replace`, not `edit`; don't run `edit`, `edit-done`,
`edit-archive`, `htt log edit`, `htt repl`, `htt interactive` or
`htt gui`.

## Errors

A failing command exits non-zero, prints `❌` and why on stderr, and
changes nothing.

- `another htt is busy with your files; try again`, or `… keeps
  changing`: wait a moment, then run it again.
- `task N isn't "LINE", and no task in work has that line`: the list
  changed since you read it. Read it again before going on.
- `… 2 tasks in work have that line …`: ask the user which one.
- `no context named "X"`: ask the user; don't make the context.

A `warning:` line on stderr is about the files; the command still ran.

## Reviewing with the user

1. Read everything: `htt todo status`, then `htt todo show --flat
   --context NAME` for each context, and `htt report` for what was
   done and logged lately.
2. Propose a numbered list of changes, each with its context, task
   number and line, and wait for the user's approval.
3. Apply only the approved changes, one command each, with `--context`
   and `--expect`, using your first listing's numbers and lines.
4. Show the result: `htt todo show --context NAME` for each context
   you changed.
