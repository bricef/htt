# Moving a task into done completes it

**Date:** 2026-12-07
**Status:** Complete (2026-12-07)

## Outcome

Built as planned on `fix/move-to-done-completes`: the plan; `move N
done` running `do`'s code (`completeTask`); the TUI's `m` with done
running `x`'s (`completeShown`, through `completeInstead`); `add-to
done` adding the task completed; add-to done's date warnings, a commit
of its own; the docs. Then two follow-ups on review, each a commit:
a task already completed goes into done as it is, and `add` into done
is `add-to done` (both below). What each says, for an open task:

```
$ htt todo move 2 done
Completed: x 2026-12-07 Pack the van context:todo
$ htt todo move 0 Done < /dev/null
❌ task 0 has 1 open subtask, and there's no terminal to ask on: give --leave-subtasks to complete it alone, or --with-subtasks to complete them too
$ htt todo move 0 ' DONE ' --leave-subtasks
Completed: x (A) 2026-12-07 Plan the launch +work id:1 context:todo
$ htt todo move 0 work --with-subtasks
❌ --leave-subtasks and --with-subtasks are for a move into done, which completes the task as htt todo do does
$ htt todo move --context done 0 done
❌ move task: cannot move task to its current context "done"
$ htt todo add-to done call the plumber
Completed: x 2026-12-07 2026-12-07 call the plumber context:todo
$ htt todo add-to done call the bank        # done the current context
❌ add task to done: the current context is done, and a task completed is annotated with the context it was done in: switch to that context first
```

In the TUI, the line below the input reads `completes the task, as x
does`; Enter closes the input, and what follows is `x`'s: `Task 0 has
3 open subtasks.` and its question, or the task completed.

Beyond the plan, or differing from it:

- **`AddCompleted` is a function, `domain.AddCompleted(r, from,
  task)`**, not a method of `Context`: there's no context to call it
  on, since the current context's file is neither read nor written.
- **add-to done warns about the dates typed** (`warnTypedDone`, a
  commit of its own). add-to warns about a task it adds, naming the
  line it went to; add-to done used to, adding through the done file's
  context, and the append (which doesn't read the file) had lost it.
  The file is read for the line only when the task has a date to warn
  about.
- **A failure to save** (another htt busy, a read-only directory) on
  the TUI's Enter on done says what `x`'s says and keeps the input
  open with `done`, as a failed move does; a task changed elsewhere
  closes it, as for a move.
- **A task already completed goes into done as it is** (a follow-up on
  review, superseding decision 6, which did what `do` does and
  completed it again: Brice's intent was that open tasks never land in
  done unmarked, and the literal "same as x" shouldn't lose a task's
  completion). `move N done`, the TUI's `m` with done and `add-to
  done` with a typed `x …` line keep its line, dates and annotations
  (the archive's `archived-from:`/`deleted-on:` too), adding only
  `context:`, for the context it came from, when it has none. It goes
  alone and nothing is asked: its subtasks stay, naming it, as `do`
  leaves them with `--leave-subtasks`; `--with-subtasks` completes its
  open ones and sends them too, as `do`'s does. The domain's
  `Context.IntoDone(strID, subtasks)` decides, in the move's
  transaction: an open task goes to `Complete`, so open tasks are
  exactly as before. `do` and `x` on such a task still complete it
  again. The CLI says it moved, in move's words; the TUI says `Moved
  "Plan" to done.`, its preview `already completed; moves as it is`:

  ```
  $ htt todo move 3 done        # x 2026-01-02 2026-01-01 Old done by hand context:work
  Moved x 2026-01-02 2026-01-01 Old done by hand context:work from todo to done.
  $ htt todo move 3 done        # x 2026-01-03 Typed by hand
  Moved x 2026-01-03 Typed by hand context:todo from todo to done.
  $ htt todo move 0 done        # x 2026-01-05 Plan id:1, its open subtask Book p:1 staying
  Moved x 2026-01-05 Plan id:1 context:todo from todo to done.
  $ htt todo move --context archive 0 done
  Moved x 2026-01-02 Restored context:work archived-from:done deleted-on:2026-03-01 from archive to done.
  $ htt todo add-to done 'x 2026-01-02 2026-01-01 paid the rent'
  Added: x 2026-01-02 2026-01-01 paid the rent context:todo to done
  ```
- **`add` into done is `add-to done`** (a follow-up on review; this
  plan had left it out of scope). `htt todo add --context done TEXT`
  (done in any case, as `MovesToDone` reads it), and `add` while done
  is the current context, used to add an open task to done. Now they
  run `add-to done`'s own code (`addCompleted`, with `add`'s `--due`
  and `--under`): the task is completed, annotated with the current
  context (the pointer), or kept as it is when typed completed;
  `--under` is refused; and with the pointer on done there's no
  context the task was done in, so it's refused with `add-to done`'s
  words, `--context done` or not. `TestAddIntoDone_IsAddToDone` runs
  both commands in data directories seeded alike and compares the
  directories, the output and the exit code:

  ```
  $ htt todo add --context done call the plumber
  Completed: x 2026-12-07 2026-12-07 call the plumber context:todo
  $ htt todo add --context Done --due 2026-12-10 '(B) write the letter'
  Completed: x (B) 2026-12-07 2026-12-07 write the letter due:2026-12-10 context:todo
  $ htt todo add --context done --under 0 sub
  ❌ add subtask of task 0 to done: the done file and the archive don't hold subtasks
  $ htt todo add call the bank          # done the current context
  ❌ add task to done: the current context is done, and a task completed is annotated with the context it was done in: switch to that context first
  ```

  The agent guide tells agents not to add to done: the task would be
  annotated with the user's current context, whatever `--context`
  names.
- **The agent guide has a test** (`TestMoveToDone_TheAgentGuideSaysSo`)
  that it says a move into done completes an open task, needs `do`'s
  answer about open subtasks, and moves a task already completed as it
  is.

The tests were written first and seen failing, as each commit says.
**Mutations**, each made by hand and caught:

| Mutation | Caught by |
| --- | --- |
| `move N done` appending the line as before | `TestMoveToDone_IsDo`, `…_AsksOnATerminalAsDoDoes` |
| `move` ignoring `--leave-subtasks` / `--with-subtasks` | `TestMoveToDone_IsDo` (both flags' cases) |
| the flags accepted with another target | `TestMoveToDone_TheFlagsAreForDoneOnly` |
| `move N done` from done completing (`do`'s refusal) | `TestMoveToDone_FromDoneIsRefused` |
| `MovesToDone` only for `done` as typed | `TestMovesToDone`; `Done` and `' DONE '` in `TestMoveToDone_IsDo`, `TestMoveToDone_IsX`; `TestAddToDone_AddsTheTaskCompleted`; the TUI's preview test |
| `add-to done` appending the task open, as before | `TestAddToDone_AddsTheTaskCompleted`, `…_Refusals` |
| `AddCompleted` without the `context:` annotation | `TestAddCompleted_IsAddThenComplete`, `TestAddToDone_AddsTheTaskCompleted` |
| `AddCompleted` without the created date | the same |
| `add-to done` with done current not refused by the CLI | `TestAddToDone_Refusals` |
| `AddCompleted` from done not refused | `TestAddCompleted_RefusedInDone` |
| `add-to done --under` ignored | `TestAddToDone_Refusals` |
| the TUI's `m` with done moving as before | `TestMoveToDone_IsX`; the elsewhere table's `m done, then A` |
| the TUI's `m` completing without asking about open subtasks | `TestMoveToDone_AsksAsXDoes`, `…_FollowsTheTask` |
| `m` with done on the done tab completing | `TestMove_Refusals` |
| the preview not saying done completes | `TestMoveToDone_ThePreviewSaysItCompletes`, `TestMove_PreviewsWhatEnterDoes` |
| a failure to save closing the input | `TestMoveToDone_AFailureStaysOpen` |
| the input left open after completing | `TestMoveToDone_IsX` |
| add-to done's date warning not given; given for the first line with the task's text; for the typed task (no line); with the file read through the warning repository | `TestAddToDone_WarnsAboutTheDatesTyped` |
| a task already completed completed again by `IntoDone` (as before) | `TestIntoDone_ACompletedTaskGoesAsItIs`, `TestMoveToDone_ACompletedTaskGoesAsItIs`, the TUI's `…_ACompletedTaskMovesAsItIs` |
| `context:` overwritten when it has one | `TestIntoDone_…`, `TestAddCompleted_ACompletedTaskGoesAsItIs`, both e2e `…_ACompletedTaskGoesAsItIs` |
| no `context:` added when it has none | the same |
| a task already completed taking its subtree (`Move`'s branch for done) | `TestIntoDone_ACompletedTaskGoesAsItIs`, `TestMoveToDone_ACompletedTaskGoesAsItIs`, the TUI's |
| `--with-subtasks` ignored for it | `TestIntoDone_ACompletedTaskWithItsSubtasks`, the e2e `--with-subtasks` case |
| `IntoDone` from done not refused | `TestIntoDone_FromDoneIsRefused` |
| the CLI asking about its subtasks | the e2e case with no terminal and no flag |
| the CLI's move into done calling `Complete`, as `do` | `TestMoveToDone_ACompletedTaskGoesAsItIs` |
| `do` sending it as it is (`do` changed) | the same test's `do` check |
| the CLI saying `Completed:` for it | `TestMoveToDone_ACompletedTaskGoesAsItIs` |
| `AddCompleted` completing a typed `x …` line again | `TestAddCompleted_ACompletedTaskGoesAsItIs`, `TestAddToDone_ACompletedTaskGoesAsItIs` |
| add-to done saying `Completed:` for it | `TestAddToDone_ACompletedTaskGoesAsItIs` |
| the TUI's `m` with done running `x`'s action on it (the question) | `TestMoveToDone_ACompletedTaskMovesAsItIs` |
| the TUI's `m` moving its subtree | the same |
| the preview saying it completes | `TestMoveToDone_ThePreviewSaysItCompletes` |
| `add` into done adding an open task, as before | `TestAddIntoDone_IsAddToDone` |
| `addsToDone` ignoring the current context | its two done-current cases |
| `addsToDone` ignoring `--context` | its `--context` cases |
| `addsToDone` taking `--context done` only as typed | its `' Done '` case |
| `add` into done given `add-to`'s `--due` and `--under` | its `--due` and `--under` cases |
| `add-to done` given `add`'s | `TestAddToDone_AddsTheTaskCompleted`, `…_Refusals`, `TestAddIntoDone_IsAddToDone` |
| the `--under` refusal reading `add-to`'s flag | `TestAddIntoDone_IsAddToDone`'s `--under` case |

**Left for Brice:**

- **Adding to done takes the current context** for `context:`, and
  `add-to` refuses `--context` (and `add --context done` names the
  file, not the context), so a script or an agent can't name the
  context the task was done in without switching (`add-to done
  --context work` could). The agent guide tells agents not to add to
  done.

## Motivation

`htt todo move N done`, the TUI's `m` with `done`, and `htt todo
add-to done TEXT` put an *open* task into `done.txt`: its line as it
is, appended (`Context.Move`'s branch for the done file and the
archive). The done tab then lists an open task, and `htt report`
counts it as added, its context unknown, not as completed. The TUI-move
plan left this for Brice (`docs/plans/complete/2026-12-07-tui-move.md`,
"Left for Brice"), who decided: "moving to done should have the same
semantics as 'x'".

## Decisions captured

From Brice's brief (2026-12-07), and the choices it left open:

1. **`htt todo move N done` is `htt todo do N`.** `done` in any case,
   spaces around it aside, as `domain.ContextTarget` reads it (one rule,
   `domain.MovesToDone`, for the CLI and the TUI). The command runs
   `do`'s own code, factored out of `do` into a function both call, so
   the files, the output (`Completed: …`), the question about open
   subtasks on a terminal, its refusal without one, `--expect` and
   `--context` are `do`'s. No second completion is written.

2. **`move` takes `--leave-subtasks` and `--with-subtasks`**, `do`'s
   answers, bound to the same variables (one command runs at a time;
   the REPL already resets them). With a target other than done they're
   an error, naming what they're for, before anything is read.

3. **From the done file itself** (`--context done`, or done current),
   `move N done` is refused as before: `cannot move task to its current
   context "done"`, the move's refusal of its own context, rather than
   `do`'s `cannot complete a task already in "done"`. Both change
   nothing; the move's names what was asked. The TUI refuses `done` on
   the done tab the same way, as it does now.

4. **The TUI's `m` with done runs `x`'s action** on the task the input
   was opened for, found by its line as `m` finds it (`onShown`): the
   input closes, and what follows is `x`'s, its question about open
   subtasks (answered by the next key: `x`, `A`, anything else
   cancels), its status lines and its selection. `Do` is split into the
   key's checks and a function both keys call.

   The line below the input says what Enter will do: `completes the
   task, as x does` for a name meaning done (`Done` said `will be done`).

5. **`htt todo add-to done TEXT` adds the task completed**, as if added
   to the current context and completed at once: `x`, completed today,
   created today (unless the text gives a date), annotated
   `context:NAME` with the current context. The current context's file
   isn't touched. The output is `do`'s: `Completed: x 2026-12-07
   2026-12-07 call the bank context:todo`. `--due` works as before;
   `--under` is refused as before (the done file holds no subtasks).
   When the current context is done itself, there's no context the
   task was done in, and completing a task in done is refused, so it's
   refused: the task isn't added.

   The marking is the domain's: `Context.AddCompleted`, beside
   `Complete`, shares `markCompleted` and the append to done with it.

6. *Superseded on review (see the Outcome): a task already completed
   goes into done as it is.*

   **A line already completed** (`x …`, in a context's file by hand,
   or in the archive) moved into done does what `do` does with it:
   `do` marks it again, so its completion date becomes today, its
   created date stays, and its `context:` becomes the context it's
   moved from (`x 2026-01-02 2026-01-01 a context:work` moved from
   `todo` is `x 2026-12-07 2026-01-01 a context:todo`). Moving a done
   task deleted to the archive back to done (`--context archive`) thus
   gets today's date and `context:archive`; it used to keep its line.
   Kept consistent with `do`, and reported to Brice.

7. **Unchanged:** moving into the archive (the lines go as they are);
   moving out of done back to a context (linking up again); the
   domain's `Move` (its branch for the done file stays, for the
   archive and for callers that mean it; the CLI and the TUI no longer
   reach it with done).

## Shape

- `internal/domain/new_context.go`: `MovesToDone(typed) bool`.
- `internal/domain/context_ops.go`: `Context.AddCompleted`.
- `internal/cli/complete.go`: `do`'s body as `subtaskFlags` (the
  flags' exclusion) and `completeTask(ctx, n)`, which `do` and `move`
  call.
- `internal/cli/todo.go`: `move` routes done to `completeTask`, and
  takes the two flags; `add-to` routes done to `AddCompleted`.
- `internal/tui/actions.go`, `move.go`: `completeShown(m, index, raw)`,
  which `x` and `m` with done call; the preview line.
- Help: `move`'s, `add-to`'s, the flags'. Docs: GETTING-STARTED (move,
  add-to, the TUI's `m`), `docs/agents.md`, TODO.md.

## Tests

Tests first, seen failing.

- **The equivalence, `test/e2e`:** two data directories seeded alike;
  one runs `htt todo do N …`, the other `htt todo move N done …`; the
  directories must then be the same (the names in them, listed, and
  every file's contents, `.bak` files and the lock included), and so
  must the output and the exit code. Over: a plain task; a task whose
  subtasks are done; open subtasks with `--leave-subtasks`, with
  `--with-subtasks`, and with neither and no terminal (both refuse); a
  subtask; `--expect` after the numbers shifted; `--context`; `Done`,
  ` DONE `. In a pseudo-terminal, the question asked and answered the
  same way.
- **The equivalence, `internal/tui`, on files:** two models seeded
  alike; `x` on one, `m`, `done`, Enter on the other; the directories,
  the status line, the question and the list must match; then both
  answers to the question, and Esc, on both.
- `add-to done`'s line and output; `--under` and a current context of
  done refused.
- Unchanged: `move N archive`; done back to a context; the flags
  refused with another target; `done` refused from done.
- The elsewhere tables run `m` with done, as they run `x`.
- **Mutations**, each made by hand: the move into done appending as
  before; the subtask flags ignored; the `context:` annotation
  missing; the TUI's `m` not asking about open subtasks.

## Out of scope

- `htt todo add --context done TEXT`, and `add` while the current
  context is done, still add an open task to done (the TUI refuses a
  new task in the done tab). Reported to Brice. *Done on review: see
  the Outcome.*
- Changing what `do` does with a line already completed.
