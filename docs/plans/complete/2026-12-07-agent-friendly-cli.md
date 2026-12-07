# The CLI for agents and scripts

**Date:** 2026-12-07
**Status:** Complete (2026-12-07)

## Outcome

Built as planned on `feat/agent-friendly-cli`, in five commits: the
plan; the `%` fix; `--expect`; `--context`; the guide, its help topic,
the skill and the docs. Where it differs from the plan, or adds to it:

- **Piped `show` prints the file's lines** now. It printed a `%` as a
  format verb (`50%!o(MISSING)f`) unless `--no-color` was given:
  `Task.ColorString` and `ColoredEntry` used the line as the colour
  function's format string. The fix reaches every place a task or a
  log entry is printed in colour, the terminal's too.
- **The refusal helper is `noContextFlag`**, not `refuseContextFlag`.
- **`random` on an empty context names it** (`work is empty`), since
  with `--context` it may not be the current one.
- **`todo`'s help** says what `--context` and `--expect` do, and
  points at `htt help agents`.
- **The guide's test checks code spans too**, not only code blocks
  (`htt todo context NAME` in a sentence is a command line as much as
  one in a block), and, for `htt help TOPIC`, that the topic exists.
- **The guide is about two screens** (112 lines).
- **`--expect`'s refusals**, the domain's `TaskLineError` under each
  command's usual prefix: `❌ complete task: task 1 isn't "2026-05-15
  buy milk", and no task in work has that line: it changed or went;
  nothing was changed`, and `…, and 2 tasks in work have that line,
  so htt can't tell which one is meant; nothing was changed`.
- **On the shared name rule.** Built before the TUI-move branch
  landed, then rebased onto it: `contextNamed`
  (`internal/cli/todo_context.go`) now asks `domain.ContextTarget`,
  with the store's listing and the current context, and refuses when it
  says no such context exists; its own lookup went. The listing is
  read before the command's transaction, which is enough: a name it
  resolves names a context htt never removes. `move` runs the branch's
  `MoveToTarget` inside `OnTask`, so its task is found and its target
  named in one transaction, and `add --under`'s parent is found inside
  `add-to`'s `TransactTarget` too. The guide says `move` makes a target
  that doesn't exist, so an agent checks the name first.

**Mutations**, each made by hand and caught:

| Mutation | Caught by |
| --- | --- |
| `--context` setting the pointer | `TestContextFlag_ActsWithoutSwitching`, `_Status`, `_Workon` |
| `--context` ignored | every `TestContextFlag_*` test that reads another context |
| an unknown name taken as a new context (`exists` ignored) | `TestContextFlag_AnUnknownNameMakesNothing` (all but its `!!!` and empty cases), `TestContextNamed` |
| the current context not counted | `TestContextNamed`, `TestContextFlag_DoneArchiveAndTheCurrentContext` |
| names compared in their case only (in the lookup before `ContextTarget`) | `TestContextFlag_AnyCase`, `TestContextNamed` |
| `minusAsDown` not stepping over a flag's value | `TestMinusAsDown`, `TestContextFlag_MinusIsStillDown` |
| `add-to` taking `--context` | `TestContextFlag_RefusedWhereItMakesNoSense` |
| `--expect` ignored | every case of `TestExpect_EveryCommandFollowsItsTask`, `TestExpect_ABatchPlannedFromOneListing`, `TestExpect_EditOpensTheTaskFound`, `TestExpect_RefusesATaskNotThereAsExpected` |
| `--expect` not following (task N only) | `TestResolve`, `TestOnTask_ActsOnTheTaskWhereverItWent`, `TestOnTask_FindsTheTaskInTheFileAsItIsWhenItActs`, `TestOnTasks_ResolvesEachOrActsOnNone`, `TestReplaceFound_FollowsTheTaskByItsLine`, `TestCompleteFound`, the e2e follow and batch tests, `TestSafeWrites_AnEditFollowsItsTask`, `TestSafeWrites_TheAnswerFollowsItsTask` |
| a duplicate line picking one | `TestFindTask`, `TestResolve`, `TestOnTask_FindsTheTask…/doubled`, `TestReplaceFound_ATaskChangedMeanwhileIsLeftAlone/doubled`, the e2e refusals of `delete 0 --expect bravo` and `add --under 0 --expect-parent bravo` |
| the find outside the transaction | `TestOnTask_FindsTheTask…`, `TestReplaceFound_*`, `TestCompleteFound` |
| the REPL keeping a flag | `TestResetReplFlags_ClearsBleedingState` |
| the guide drifting: `--expect` renamed in the code; a flag misspelt or an argument dropped in the guide | `TestAgentGuide_CommandLinesAreHtts` |
| the topic printed through cobra's help template | `TestHelpAgents_PrintsTheGuide` |

**Left for Brice:**

- `--context` takes the current context even when it has no file (a
  fresh install's `todo`), so `--context todo` there reads an empty
  list rather than failing; any other name needs a file.
- `edit-done` and `edit-archive` refuse `--context` rather than
  ignore it; the brief named only `todo context` and `add-to`.
- The README installs the skill by copying it from a clone; a release
  could ship it instead.

## Motivation

Brice wants an LLM agent (Claude Code running htt commands, say) to
review his todos with him and make the changes he approves. Two things
make that unsafe today, and nothing tells an agent how to use htt:

1. **Tasks are named by their number, and numbers shift after almost
   every change.** `do` takes a line out, `priority`, `up` and `down`
   re-sort the task's siblings (`Context.Arrange`), and `move` and
   `delete` close the gap. An agent that lists once and then applies
   several changes by number hits the wrong tasks.
2. **Commands act on the current context only.** Reading or changing
   `work` means `htt todo context work`, which switches Brice's TUI
   and CLI too.

Brice agreed to all three fixes below (2026-12-07). A minor release:
new flags and a help topic, nothing removed or changed without them.

## Decisions captured

### `--expect LINE` and `--expect-parent LINE`

1. **On every command that acts on a numbered task:** `do`, `delete`,
   `priority`, `up` and `down` (and `+` and `-`), `replace`, `move`,
   `nest`, `unnest`, `edit` and `workon`. `nest N M` takes `--expect`
   for N and `--expect-parent` for M; `add --under N` (and `add-to
   --under N`, which shares its code) takes `--expect-parent` for N.
   `--expect-parent` without `--under` is refused.
2. **The rule is `domain.FindTask`'s,** the one the commands that wait
   for the user already follow: task N if its line is LINE; otherwise
   the one task in the context whose line is LINE; otherwise the
   command refuses, with a non-zero exit, changing nothing, and says
   that no task has that line (it changed or went), or that several do
   and none is task N. So a batch of changes planned from one listing
   works in any order.
3. **The find runs inside the change's transaction**
   (`Repository.Transact`, docs/design/safe-writes.md), so a change
   another htt or an editor makes between the listing and the command
   is seen: the transaction runs again on the file as it is then, and
   finds the task there, or refuses. The domain gets one general form,
   `Context.OnTasks(refs, act)`: it resolves each `TaskRef` (a number,
   and the line expected, if any) in the context as the transaction
   reads it, then runs `act` with the numbers found. `ReplaceFound`
   and `CompleteFound` become two uses of it. `edit` resolves its task
   when it starts and follows it by its line to the save, as it does
   now; `workon` changes no task file, so it resolves the task in the
   list it reads.
4. **LINE is the task's whole line as the file has it, spaces around
   it trimmed** (`Task.Raw`), compared exactly: no substring, no
   pattern, case and inner spaces as written. The flag's value is
   trimmed too; an empty one is refused.
5. **Output is unchanged.** Every confirmation (`Completed:`,
   `Before:`/`After:`, `Deleted task:`, `Moved …`) already names the
   task by its line, and after `do`, `delete` or `move` the task has no
   number in the list, so no `(now N)` is added.
6. **What `htt todo show` prints, piped,** is the number, a space, two
   spaces a level for a subtask, and the line; a task whose parent is
   done ends `  (parent done)`. `--flat` leaves out the indent and the
   mark: the number, a space and exactly the line. Checking this found
   a bug: a line with `%` in it printed mangled (`50%!o(MISSING)f`)
   unless `--no-color` was given, since `Task.ColorString` used the
   line as a format string. Fixed, in its own commit.

### `--context NAME`

7. **A persistent flag on `htt todo`, so on all its subcommands, and a
   flag on `htt workon`.** The command acts on that context; the
   current-context pointer doesn't change, and no file is made.
8. **Names resolve as `htt todo context` resolves them:** trimmed,
   sanitised, in any case; `done` and `archive`, in any case, are
   htt's own lists (as `todo context done` switches to done); a name
   with no letter or digit is refused. But the name must be an
   existing context: a context file in the data directory, compared
   regardless of case, or the current context (which has no file until
   its first task, on a fresh install). Anything else is an error
   naming the fix: `no context named "wrok"; htt todo context wrok
   makes one`. A typo never makes a context or reads an empty list.
   The directory is listed, never `os.Stat`ed under another case, so
   macOS's and Windows' file systems don't matter.
9. **The lookup is one small function in the CLI**
   (`internal/cli/todo_context.go`), calling the domain's naming rules
   (`OwnContextName`, `NewContextName`). The TUI-move branch
   (`feat/tui-move`) adds a domain rule resolving typed context names;
   when it lands, the function calls that instead, keeping only the
   "must exist" refusal.
10. **Where it makes no sense, it's refused with a clear message:**
    `todo context` (it shows or switches the current context itself),
    `add-to` (it names its context; `add --context` does the same),
    and `edit-done` and `edit-archive` (they open those files whatever
    the context; refused rather than silently ignored).
11. **`move N TARGET --context SOURCE` moves from SOURCE.**
12. **`todo status --context X`** prints the available contexts and
    `Current Context:` as always (the pointer, which is still true),
    then `Showing Context: X`, then X's tasks, which end `(X): N
    tasks`.
13. **`htt todo --context work - 3`:** `minusAsDown` steps over a
    flag's value as cobra does when it looks for the command (a
    `--name` without `=` takes the next word, unless it's a flag that
    needs none, as `--no-color`), so `-` after `--context work` is
    still `down`.

### The agent guide

14. **`docs/agents.md` is the guide, and `htt help agents` prints it:**
    a cobra additional help topic whose help prints the text as it is,
    embedded with `go:embed` from that one file. Embedding can't reach
    a parent directory, so a small package sits beside it,
    `docs/embed.go` (package `docs`), and `internal/cli` imports it.
15. **The guide is short and for an LLM agent:** what htt is; where
    the files are (`htt config where-data`); the format (todo.txt,
    priorities A to C, dates, subtasks' `id:`/`p:`, done and archive,
    one file per context); reviewing (read the files, or `htt todo
    show --flat --context X`; time with `htt report` and `htt log
    show`); changing (only through htt, always `--context` and
    `--expect`, never switching the user's context); non-interactive
    use (`do --with-subtasks`/`--leave-subtasks`, `replace` not
    `edit`, no `edit*`, `repl`, `interactive` or `gui`); errors (busy:
    retry; changed: read again); and a review workflow (read
    everything, propose numbered changes, apply the approved ones,
    show the result).
16. **A Claude Code skill, `skills/htt/SKILL.md`**, whose body says to
    run `htt help agents` and follow it, so the installed htt's guide
    is the one followed. The README says how to install it (copy
    `skills/htt` to `~/.claude/skills/htt`).
17. **`--no-color` is registered in `internal/cli`** (`root.go`) rather
    than in `main`, so `RootCmd` carries every flag htt has, which the
    guide's test looks flags up on. Behaviour is unchanged.

## Shape

- `internal/domain/follow.go`: `TaskRef`, `Context.Resolve`,
  `Context.OnTasks`/`OnTask`, `TaskLineError` (an `ErrTaskChanged`);
  `ReplaceFound` and `CompleteFound` on `OnTask`.
- `internal/domain/task.go`: `ColorString` and `ColoredEntry` print the
  line, not format it.
- `internal/cli/expect.go`: the `--expect`/`--expect-parent` flags and
  `taskRef`; each command's `RunE` acts through `OnTask`/`OnTasks`.
- `internal/cli/todo_context.go`: the `--context` flag, `todoContext`
  (the context a command acts on) and `contextNamed` (the lookup);
  `refuseContextFlag` for the commands it doesn't apply to.
- `internal/cli/agents.go`: the `agents` help topic.
- `docs/agents.md`, `docs/embed.go`, `skills/htt/SKILL.md`.
- `resetReplFlags` resets the three new flags.
- Docs: README ("Using htt with an LLM agent"), GETTING-STARTED (a
  section for scripts), `docs/architecture.md`,
  `docs/design/safe-writes.md`'s Limits, TODO.md.

## Tests

Tests first, seen failing.

- `test/e2e`, piped `show`: each task is its number, the indent and
  exactly its line, `%` included, with and without `--flat`, without
  `--no-color`.
- `internal/domain`: `Resolve` (at N, followed, gone, several,
  past the end, no line given); `OnTasks` acting on the task found;
  another writer changing the file between the read and the act (the
  memory repository's `Underneath`): the transaction runs again and
  finds the task where it went, or refuses, saving nothing.
- `test/e2e`, `--expect`: at its number; a batch planned from one
  `show` (complete one task, raise another's priority so its siblings
  re-sort, delete a third, by the first listing's numbers) changes
  exactly those tasks, where the same batch without `--expect` hits
  others; refused, the files unchanged, when the line changed, went,
  or is on two tasks neither at N; `nest` and `add --under` with
  `--expect-parent`; `-` and `down` with `--expect`, and after
  `--context`; every command's flag.
- `test/e2e`, `--context`: `show`, `add`, `do` and `move` on another
  context leave the pointer as it was; an unknown name errors and makes
  nothing (the directory listing unchanged); any case finds the
  context; `done` reads; `todo context` and `add-to` refuse it;
  `status`; `workon`.
- `internal/cli`: `minusAsDown` over flags with values;
  `resetReplFlags` clears the new flags.
- The guide: `htt help agents` prints `docs/agents.md` exactly
  (e2e); every `htt …` command line in the guide's code blocks is a
  real command with real flags and a valid number of arguments
  (cobra's `Find`, flag lookup and `ValidateArgs`, running nothing);
  the skill's frontmatter is valid (name `htt`, a description) and
  its body runs `htt help agents`.
- Mutations, each made by hand: `--context` setting the pointer;
  `--expect` ignored; `--expect` not following (refusing after a
  shift); a duplicate line picking one; the guide drifting (a flag
  renamed).

## Out of scope

- A machine-readable output format (JSON). The lines are already the
  file's lines, so an agent can read them as they are.
- `--context` on `htt status` and the `log` commands.
- Task ids that never change (a stable `id:` on every task).
