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
task has `id:N` and each of its subtasks `p:N`. htt keeps each list in
priority order, `(A)` first, tasks without a priority last, tasks of a
priority in the order they came, and subtasks right below their
parent, ordered among themselves the same way; `done` and `archive`
keep the order their tasks arrived in.

## Reading

Reading is always safe: htt replaces a file whole, in one step. Read
the files, or list a context:

```
htt todo show --flat --no-color --context work
```

After a blank line, each task is a line of its own: spaces, its
number, a space, and then its line exactly as in the file; a count
line ends the listing. Without `--flat`, subtasks are indented two
spaces a level, and a task whose parent is done ends `  (parent
done)`, which isn't part of its line, so take lines from the `--flat`
listing. `--no-color` keeps colour codes out even when htt thinks
it's on a terminal. Take task numbers from this listing, not from the
file. `--context done` and `--context archive` list those. The time log: `htt log show` (today),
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
  line as the listing showed it. Numbers shift after most changes:
  completing, deleting or moving a task closes its gap, and adding a
  task with a priority, or changing one, moves it to its place,
  renumbering the tasks it passes. With `--expect`, htt finds the task
  by its line, or refuses, changing nothing. So the changes planned
  from one listing can use its numbers and lines, with one exception:
  a change rewrites the line of the task it changes (`priority`, `up`
  and `down` its priority; `nest` adds `p:` to the task and `id:` to
  the parent; `add --under` adds `id:` to the parent; `unnest` drops
  `p:`). For a second change to the same task or parent, use the line
  htt printed after the first (`After:`, `Nested:`, `Under:`,
  `Unnested:`), or list again.

```
htt todo add --context work -- '(B) call the bank +money due:2026-12-10'
htt todo add --context work --under N --expect-parent 'LINE' -- 'draft the letter'
htt todo do --context work --expect 'LINE' --leave-subtasks N
htt todo priority --context work --expect 'LINE' N B
htt todo up --context work --expect 'LINE' N
htt todo down --context work --expect 'LINE' N
htt todo replace --context work --expect 'LINE' N -- '(B) 2026-12-01 the whole new line'
htt todo move --context work --expect 'LINE' N home
htt todo nest --context work --expect 'LINE' --expect-parent 'PARENT LINE' N M
htt todo unnest --context work --expect 'LINE' N
htt todo delete --context work --expect 'LINE' N
htt workon --context work --expect 'LINE' N
```

Put each line and each task's text in single quotes, writing a `'`
inside one as `'\''`: in double quotes the shell would expand `$`,
`` ` `` and `\` in the user's text, and run what backticks hold. Put
`--` before a task's text, so a word starting with `-` isn't a flag.
`add` dates the task, and `--due` takes a date or a phrase (`--due
friday`). `replace` writes exactly the text given, so keep the
priority, the date, and any `id:` and `p:` (without them, the task's
subtasks lose their parent, or the task leaves its parent). `delete`
archives the task and its subtasks; with `--context archive` it
removes them for good. `move` takes the subtasks along, and makes its
target if no context has that name, so check the name in `htt todo
status` first. Moving an open task to `done` completes it, exactly as
`do` does (marked done today, annotated with the context it was in),
and a task already completed moves there as it is: to complete a
task, use `do`. Don't add a task to `done`: it's added completed, but
annotated with the user's current context, whatever `--context` says;
add it to its context, then `do` it.

Nothing may wait for a person. `do` (or `move` to `done`) on a task
with open subtasks needs `--leave-subtasks` (complete it alone) or
`--with-subtasks` (them too). Use `replace`, not `edit`; don't run
`edit`, `edit-done`, `edit-archive`, `htt log edit`, `htt repl`,
`htt interactive` or `htt gui`.

## Errors

A failing command exits non-zero, prints `❌` and why on stderr, and
changes nothing.

- `another htt is busy with your files; try again`, or `… keeps
  changing`: wait a moment, then run it again.
- `task N isn't "LINE", and no task in work has that line`: the task's
  line isn't the one you gave. An earlier change of yours may have
  rewritten it (see Changing), or someone changed the list since you
  read it. List it again before going on.
- `… 2 tasks in work have that line …`: ask the user which one.
- `no context named "X"`: ask the user; don't make the context.

A `warning:` line on stderr is about the files; the command still ran.

## Reviewing with the user

1. Read everything: `htt todo status`, then `htt todo show --flat
   --no-color --context NAME` for each context, and `htt report` for
   what was done and logged lately.
2. Propose a numbered list of changes, each with its context, task
   number and line, and wait for the user's approval.
3. Apply only the approved changes, one command each, with `--context`
   and `--expect`, using your first listing's numbers and lines (or,
   for a task an earlier change rewrote, the line htt printed then).
4. Show the result: `htt todo show --context NAME` for each context
   you changed.
