# Every list in priority order

**Date:** 2026-12-08
**Status:** Complete (2026-12-08)

## Outcome

Built as planned on `fix/priority-order`: the plan; the top level in
priority order (`NewTree` sorts `tree.Roots` with the children's
comparator, so `Arrange` orders it on every load and save); `Context.Sort`
gone from `priorityTransform` and deleted; the TUI's `f` following its
task; the docs. Brice's case, before and after:

```
$ htt todo add '(C) write the report'
$ htt todo add 'call the bank'
$ htt todo add '(A) pay the rent'
$ htt todo add '(C) book the dentist'
$ htt todo show                       # before

  0 (C) 2026-12-08 write the report
  1 2026-12-08 call the bank
  2 (A) 2026-12-08 pay the rent
  3 (C) 2026-12-08 book the dentist

(todo): 4 tasks
$ htt todo show                       # after, and todo.txt in this order

  0 (A) 2026-12-08 pay the rent
  1 (C) 2026-12-08 write the report
  2 (C) 2026-12-08 book the dentist
  3 2026-12-08 call the bank

(todo): 4 tasks
$ htt todo priority 1 A               # after: write the report joins the (A)s, after pay the rent
$ htt todo show

  0 (A) 2026-12-08 pay the rent
  1 (A) 2026-12-08 write the report
  2 (C) 2026-12-08 book the dentist
  3 2026-12-08 call the bank

(todo): 4 tasks
```

Before, `htt todo priority 1 A` (then `call the bank`) sorted the
whole file, and `call the bank` went ahead of `pay the rent`, having
come earlier in the file. In the done file a priority change used to
sort it too (`priority --context done 0 B` put `x (A) … a` first); now
only the line changes.

Beyond the plan, or differing from it:

- **The TUI needed code for `f` only.** A task added (`n`, `a`) is
  selected at its index in the list the save arranged; `+`, `-` and
  `e` find their task by its line; the watch too. `editorFinished` put
  the cursor back on its row; it now finds the task selected before by
  its line (`shownAt`), as the watch does, or stays on the row when the
  editor changed that task.
- **The help** of `add` (the list is kept in priority order, so an
  add can shift the numbers below), `show` (its order), `unnest`
  (where the task lands), `up` and `down` (was: "the list is then
  sorted by priority") says so; and the README's feature list.
- **GETTING-STARTED's filtered-view example** numbered an `(A)` task
  4 after an unprioritised task 1, which the order makes impossible;
  it's 0 now, and the overdue view still shows numbers out of order.
  The `has-tag:home` view showed a task 5 in a list of 5 tasks, a
  slip from before; it's 4.
- **`TestPriorityOrder_TheGuideAndTheHelpSaySo`** checks the agent
  guide says the order and that an add or a priority change renumbers,
  and that `add`'s, `up`'s and `down`'s help say the order.
- **Ties under a priority change** are as in 1.0's flat sort: a task
  raised goes after the tasks of its new priority that came before it,
  so last of them, and a task lowered goes first of its new priority.

The tests were written first and seen failing, as each commit says.
Existing tests that assumed the top level keeps its order, 14, were
updated to the rule, none of them about order: fixtures put in
priority order (the `--expect` table's, shared by two tests; the
storage contract's round trip; `AFileInOrderIsWrittenBackUnchanged`),
expected orders and numbers (`TestNewTree`'s two top-level cases,
`IncreasePriority_PersistsSortedOrder`,
`PriorityChangeMovesASubtaskAmongItsSiblings`, `UnnestOneLevel`, the
TUI's `TestAdd_ResolvesDueAndShowsThePreview`,
`TestTree_PriorityKeysFollowTheTask`, the search table's
`has-tag:home`, `MoveTakesTheSubtree`), and the invariants of
`TestNewTree_Properties` and `TestArranging_Properties`.
`TestArrange_Properties` and storage's `OrderKeepsEveryLine` gained
checks. `Context.Sort`'s two tests went with it, covered by
`Arrange`'s.

**Mutations**, each made by hand and caught:

| Mutation | Caught by |
| --- | --- |
| the roots not sorted, `Sort` gone | among others, the add cases (`TestAddTask_LandsAtItsPriority`, `TestPriorityOrder_AddsListTheHighestFirst`, the TUI's `…_AddingSelectsTheNewTaskWhereItLands`), `TestPriorityOrder_PriorityChangesStillReorder`, both `…_PriorityKeysFollowTheTask` |
| the roots not sorted, `Sort` kept in `priorityTransform` (main's code) | the add cases above, among 25 tests: `TestArrange_TheTopLevelInPriorityOrder`, `TestNewTree`, the property tests, the contract, `…_AnOutsideEditShowsInOrder`, `…_AReloadShowsAFileOutOfOrderInOrder`, the done-file priority tests |
| `Sort` kept, the roots sorted | `TestPriorityChange_TheDoneFileAndTheArchiveKeepTheirOrder`, `TestPriorityOrder_TheDoneFileAndTheArchiveKeepTheirOrder` |
| the sort not stable (`SortFunc`), at the top level or every level | `TestArrange_EqualPrioritiesKeepTheirOrder`, `TestPriorityOrder_EqualPrioritiesKeepTheirOrder`, `TestNewTree_Properties`, `TestArrange_Properties`, `TestArranging_Properties`, storage's `OrderKeepsEveryLine` |
| the done file and the archive arranged as trees | `TestArrange_TheDoneFileAndTheArchiveAsWritten`, `TestArrange_Properties`, the contract, `TestMove_FromTheDoneFile_Properties`, the e2e done-parent tests |
| the TUI's add selecting where an appended task would be, or not selecting | `…_AddingSelectsTheNewTaskWhereItLands` (`n`, `a`), `TestAdd_ResolvesDueAndShowsThePreview` (the first), `TestTree_NewSubtask`, test/tui's `TestTUI_Subtasks` |
| `+` not following | `TestPriorityOrder_PriorityKeysFollowTheTask`, `TestTree_PriorityKeysFollowTheTask`, `TestList_PriorityChangeKeepsTheCursorOnTheTask`, two more |
| `-` not following | `TestPriorityOrder_PriorityKeysFollowTheTask` |
| `e` not following | `TestPriorityOrder_AnEditFollowsTheTask` |
| `f` not following (main's code) | `TestPriorityOrder_EditingTheFileFollowsTheTask` |
| the watch not following | `TestPriorityOrder_AReloadShowsAFileOutOfOrderInOrder`, two `TestWatch_` tests |

**Left for Brice:**

- **A second order within a priority**, a due date say (soonest
  first), then the order they came. Not built: the order now is the
  file's, as for subtasks, which keeps a file in order byte for byte
  and lets an editor's order stand within a priority.
- **Completed lines in a context** sort by their priority like any
  other (`x (A) …` among the `(A)`s, `x 2026-…` among those without
  one). htt moves a task it completes to `done.txt`, so these come
  from an editor or another tool; they could sort last instead.
- `show --sort priority` ranks no priority with `(Z)` (its own
  `priorityRank`), where the list puts it after `(Z)`; moot while htt
  sets only `A` to `C`.

## Motivation

Brice (2026-12-08): "The list doesn't update to have the highest
priority at the top - I expect the todo lists to be automatically
ordered."

A context's tasks are put in tree order as the context is loaded and
before every write (`Context.Arrange`, `NewTree(...).Order()`): each
parent's subtasks by priority, the top-level tasks as they came
(`docs/design/subtasks.md`, "Top-level tasks keep their order as it
was"). Only a priority change (`priority`, `up`, `down`, the TUI's `+`
and `-`) sorts the top level too, through `Context.Sort`, a flat sort
of the whole list kept from before subtasks. So a list is in priority
order only after a priority change:

```
$ htt todo add '(C) write the report'
$ htt todo add 'call the bank'
$ htt todo add '(A) pay the rent'
$ htt todo add '(C) book the dentist'
$ htt todo show

  0 (C) 2026-12-08 write the report
  1 2026-12-08 call the bank
  2 (A) 2026-12-08 pay the rent
  3 (C) 2026-12-08 book the dentist

(todo): 4 tasks
```

and `htt todo priority 1 A` then sorts everything, `pay the rent`
jumping up with it.

## Decisions captured

From Brice's brief (2026-12-08), and the choices it left open:

1. **The top level takes the subtasks' rule:** `(A)` first, then `(B)`
   and on, then tasks without a priority; tasks of the same priority
   keep their order (a stable sort). It's applied where subtasks are
   ordered, in `NewTree`, to the roots as to every parent's children:
   one rule for every level, in one place. `Arrange` applies it as a
   context is loaded and before every write, so every listing (`show`,
   `search`, `status`, the TUI, the REPL's commands) and every task
   number follows it, even for a file left out of order by an editor
   or another tool. Each subtree stays directly under its parent.

2. **The done file and the archive stay as written**, only numbered
   (`IsTree` is false for them, and `Arrange` leaves them alone). A
   priority change there used to sort them (`Context.Sort`); it no
   longer does.

3. **`Context.Sort` goes.** `priorityTransform` no longer calls it:
   saving arranges. Nothing else uses it; its tests become `Arrange`'s.
   `show --sort priority` keeps its own comparator (a view, not the
   list's order).

4. **Completed lines in a context** (`x …`, written by hand or another
   tool) sort by their priority like any other line: `x (A) …` is an
   `(A)` task to the parser, `x 2026-…` has none. That's how subtasks
   already sort, and it needs no special case.

5. **What follows from the rule, unchanged in code:** `unnest` (and
   the TUI's Shift-Tab to the top level) puts the task at its
   priority's place among the top-level tasks, after those of its
   priority up to the one it was under; `move` puts the subtree at its
   priority's place in the target; the TUI's Tab on a top-level task
   nests it under the top-level task above it in this order. Adding a
   task with a priority, or changing one, can renumber the tasks below
   its new place: `--expect` already finds a task by its line.

6. **Kept:** no loss (reordering never drops or changes a line); a
   file already in order is written back unchanged, byte for byte;
   `--expect`.

7. **The TUI's selection follows the task acted on**, wherever it
   moved: the task added (`n`/`a`, already selected where the save
   put it), the task whose priority changed (`+`/`-`, already, by its
   line), the task edited (`e`, already, by its line). Editing the
   file (`f`) kept the cursor on its row; it now follows the task
   selected before, by its line, as a reload by the watcher already
   does. A task the change removed or rewrote leaves the cursor on its
   row, as now.

8. **No secondary order** within a priority (a due date, say): file
   order, as for subtasks. Left for Brice.

## Shape

- `internal/domain/tree.go`: `NewTree` sorts `tree.Roots` with the
  children's comparator; doc comments (`Tree`, `Node.Children`,
  `NewTree`, `Arrange`).
- `internal/domain/context_ops.go`: `priorityTransform` without
  `c.Sort()`; `internal/domain/context.go`: `Sort` deleted.
- `internal/domain/subtasks.go`: the comments on `Unnest` and
  `UnnestOneLevel` (where the task lands).
- `internal/tui/actions.go`: `editorFinished` follows the selected
  task.
- `internal/cli/show.go`: its comment naming `Context.Sort`.
- Docs: `docs/design/subtasks.md` (the rule, with a dated note),
  GETTING-STARTED (Priorities, Sorting and filtering, Subtasks,
  `--expect`, the TUI; every example listing in the order htt prints
  it), `docs/agents.md`, `docs/architecture.md`, TODO.md.

## Tests

Tests first, seen failing.

- **Domain:** `Arrange` orders the top level by priority, stably (on
  lists longer than twelve tasks: up to that length Go's unstable sort
  is an insertion sort, which is stable), each subtree under its parent;
  the done file and the archive not reordered, by `Arrange` or by a
  priority change; adding a task with a priority puts it at its place.
- **Property tests:** `TestNewTree_Properties` and
  `TestArrange_Properties` assert the top level in priority order,
  ties in the order they came (was: the order they came);
  `TestArranging_Properties` puts a task unnested to the top level at
  its priority's place (was: right after the subtree it left).
- **Storage:** a file in the new order round-trips byte for byte;
  adding a task with a priority to a file in order changes nothing but
  its place.
- **e2e:** Brice's case (the adds list `(A)` first at once, and the
  file is written so); an outside edit leaving the file unordered
  (`show` lists in order and numbers so, the file untouched until the
  next write orders it); equal priorities keep their order;
  `priority`/`up`/`down` still reorder; the done file and the archive
  not reordered by a priority change; completed lines in a context.
- **TUI, on files:** adding `(A) …` selects the new task at the top;
  `+`/`-` follow the task among the top-level tasks; `e` changing a
  priority follows it; `f` follows the task selected; a reload by the
  watcher of an unordered file shows it ordered, the selection on its
  task.
- **Existing tests** that assumed the top level keeps its order are
  updated to the rule where they aren't about order.
- **Mutations**, each made by hand: the roots not sorted; the sort not
  stable; the done file and the archive reordered; `Sort` left in
  `priorityTransform` with the roots not sorted; the TUI's selection
  not following.

## Out of scope

- A secondary order within a priority.
- `show --sort`: a view, as before.
