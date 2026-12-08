# Every list in priority order

**Date:** 2026-12-08
**Status:** In progress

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
