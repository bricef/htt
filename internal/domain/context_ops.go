package domain

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
	"time"
)

// Persistent methods on Context. Each runs as one transaction of the
// context's repository (transact, Repository.Transact): on the context
// as the store holds it when it runs, loading any other context it
// needs (done, the archive, a move's target) and saving them all
// together, or none. Afterwards the context holds what was saved.
// Callers that obtained their Context via Repository.Context (or
// Contexts, CurrentContext) have a wired repo and can use these freely.
// Struct-literal Contexts have c.repo == nil and will nil-deref — that
// is a programmer error, and we want it loud.
//
// A task number an operation is given is read against the context as
// the store holds it when the operation runs, inside its transaction
// (docs/design/safe-writes.md, "Limits"): `htt todo do 3` completes
// whatever task is line 3 then. A view acting on a task it showed finds
// it by its text instead, in a transaction of its own (Transact).

// Transact runs body as one transaction of the context's repository
// (Repository.Transact) on the context as the store holds it then: the
// context's tasks are its file's as the transaction reads it. body may
// run more than once, each time on the context as it is then, so it
// decides from c alone: a view acting on a task it showed finds it in
// c by its text rather than by the number it showed. The persistent
// methods body calls on c are part of the transaction, and take task
// numbers as c numbers them then. Afterwards the context holds what
// body left it, which, when body saves it, is what was saved. Inside a
// transaction already, body runs as part of it.
func (c *Context) Transact(body func(c *Context) error) error {
	return c.transact(func() error { return body(c) })
}

// transact runs body as one transaction of c's repository, on c as the
// store holds it then. c's tasks become those the transaction reads:
// c's own task objects for the lines it holds, so a task the caller
// holds sees the change, as before transactions (reread); the store's
// when body runs again (the run before may have changed c's). While
// body runs, c's repository is the transaction's, so what body loads
// and saves is part of it.
func (c *Context) transact(body func() error) error {
	if c.changing {
		return body()
	}
	outer, held := c.repo, rawLines(c.Tasks)
	first := true
	return outer.Transact(func(tx Repository) error {
		if first {
			if err := c.reread(tx, held); err != nil {
				return err
			}
		} else {
			now, err := tx.Context(c.Name)
			if err != nil {
				return err
			}
			c.Tasks = now.Tasks
		}
		first = false
		c.doneIDs = nil
		c.repo, c.changing = tx, true
		defer func() { c.repo, c.changing = outer, false }()
		return body()
	})
}

// reread makes c's tasks the store's, as tx reads them, on a
// transaction's first run, parsing only the lines it must. c was
// loaded, and its tasks parsed, before the transaction (held are their
// lines); parsing the whole context again while the transaction holds
// the store would keep every other htt waiting. From a LineSource, the
// lines come unparsed: when they're held's, in the same order, c stays
// as it is; otherwise c keeps its task for each line it still holds,
// only the other lines are parsed, and the tasks are arranged. A line
// that doesn't parse, or a repository that isn't a LineSource, loads
// the context (Context), and c keeps its tasks if the lines are held's.
//
// A task's FileLine counts the file's lines without the blank ones,
// until the context is saved: htt writes none.
func (c *Context) reread(tx Repository, held []string) error {
	source, ok := tx.(LineSource)
	if !ok {
		return c.reload(tx, held)
	}
	lines, err := source.ContextLines(c.Name)
	if err != nil {
		return err
	}
	if slices.Equal(lines, held) {
		return nil
	}
	have := map[string][]*Task{}
	for _, t := range c.Tasks {
		have[t.Raw] = append(have[t.Raw], t)
	}
	tasks := make([]*Task, len(lines))
	for i, l := range lines {
		if ts := have[l]; len(ts) > 0 {
			tasks[i], have[l] = ts[0], ts[1:]
		} else if tasks[i], err = NewTask(l); err != nil {
			return c.reload(tx, held) // the repository says which line of which file
		}
		tasks[i].FileLine = i + 1
	}
	c.Tasks = tasks
	c.Arrange()
	return nil
}

// reload loads c's context from tx, keeping c's tasks when their lines
// are the store's (held).
func (c *Context) reload(tx Repository, held []string) error {
	now, err := tx.Context(c.Name)
	if err != nil {
		return err
	}
	if !slices.Equal(rawLines(now.Tasks), held) {
		c.Tasks = now.Tasks
	}
	return nil
}

// addTo adds tasks to the end of the named context, the done file or
// the archive, which keep their tasks flat, in the order they came, and
// grow with every task completed or deleted: through a repository that
// can append to a context unread (Appender), without loading it;
// otherwise by loading it, adding them and saving it.
func (c *Context) addTo(name string, tasks []*Task) error {
	if a, ok := c.repo.(Appender); ok {
		return a.Append(name, tasks)
	}
	to, err := c.repo.Context(name)
	if err != nil {
		return err
	}
	for _, t := range tasks {
		to.add(t)
	}
	return to.save()
}

// rawLines returns the tasks' lines.
func rawLines(tasks []*Task) []string {
	out := make([]string, len(tasks))
	for i, t := range tasks {
		out[i] = t.Raw
	}
	return out
}

// AddTask appends a task to the context and persists. Construction and
// placement are separate concerns: callers do
// `task, _ := domain.NewTask("foo"); ctx.AddTask(task)`.
//
// If the task has no explicit CreatedOn (the user didn't include a
// `YYYY-MM-DD` prefix in the input), AddTask stamps it with the
// current local date so a later `htt report` can list "what was
// added this week". An explicit date from the parser is preserved.
func (c *Context) AddTask(task *Task) error {
	task.StampCreated(time.Now())
	return c.transact(func() error {
		c.add(task)
		return c.save()
	})
}

// Delete moves the indexed task, with every task below it, to the
// archive context (annotating each with archived-from:<source> and
// deleted-on:<date>) and persists both. Returns the tasks moved, the
// indexed one first, then its subtree in tree order, so callers can
// confirm what went.
//
// Deleting from the archive itself is true removal — the task is
// dropped from the in-memory slice and the archive is re-saved.
// Otherwise we'd loop forever (move into the same file, re-annotate,
// never actually drop). This is the seam for manual garbage
// collection: open archive.txt in $EDITOR or call `htt todo delete`
// while in the archive context.
//
// Same save-order reasoning as Move / Complete: archive is saved
// first so a partial failure (ENOSPC, EROFS, quota) errs toward
// duplication over loss — the user can rerun the delete or remove
// the duplicate, but a lost task is gone.
func (c *Context) Delete(strID string) ([]*Task, error) {
	var tasks []*Task
	err := c.transact(func() error {
		var err error
		if tasks, err = c.below(strID); err != nil {
			return err
		}
		if c.Name == ArchiveContextName {
			if err := c.remove(tasks[0]); err != nil {
				return err
			}
			return c.save()
		}
		now := time.Now()
		for _, t := range tasks {
			if _, err := t.markDeleted(c, now); err != nil {
				return fmt.Errorf("mark task deleted: %w", err)
			}
			if err := c.remove(t); err != nil {
				return err
			}
		}
		if err := c.addTo(ArchiveContextName, tasks); err != nil {
			return err
		}
		return c.save()
	})
	if err != nil {
		return nil, err
	}
	return tasks, nil
}

// Replace swaps the indexed task for replacement, persists, and returns
// the previous task (a fresh parse of the pre-replacement Raw, so callers
// printing a "Before:" line see the un-mutated state).
func (c *Context) Replace(strID string, replacement *Task) (*Task, error) {
	var snapshot *Task
	err := c.transact(func() error {
		target, err := c.GetTaskByStrId(strID)
		if err != nil {
			return err
		}
		if snapshot, err = NewTask(target.Raw); err != nil {
			return fmt.Errorf("snapshot task: %w", err)
		}
		if err := c.replaceInPlace(target, replacement); err != nil {
			return err
		}
		return c.save()
	})
	if err != nil {
		return nil, err
	}
	return snapshot, nil
}

// Move transfers the indexed task, with every task below it, to
// another context (loaded via the shared repo) and persists both.
// Returns the tasks moved, the indexed one first, then its subtree in
// tree order. Into a context file, the subtree fits in (fitInto): the
// indexed task loses its p:, since a parent is always in its subtasks'
// file, and ids the target already uses are renumbered, keeping the
// subtree's links; a done task going back to the context it was
// completed in links up again instead. Into the done file or the
// archive, the lines go as they are.
//
// Save order is destination-first: a partial-save failure (ENOSPC,
// EROFS, EACCES, quota) on the source then leaves the task in *both*
// places — recoverable by re-running the move or deleting one copy.
// Source-first would leave the task in *neither* place, a data loss.
//
// Same-context moves are rejected up front so the load-twice path
// can't duplicate the task into itself, or save the context without
// the subtree over the file it was just written to. Names are compared
// as files are named (ContextFileName): "my list" is my_list. Where the
// repository can tell (SameFiler), two names kept in one file, such as
// TODO and todo on a case-insensitive file system, are refused too.
func (c *Context) Move(strID, toName string) ([]*Task, error) {
	var tasks []*Task
	err := c.transact(func() error {
		var err error
		if tasks, err = c.below(strID); err != nil {
			return err
		}
		if ContextFileName(toName) == ContextFileName(c.Name) {
			if toName != c.Name {
				return fmt.Errorf("%w %q: %q names its file", ErrMoveToCurrent, c.Name, toName)
			}
			return fmt.Errorf("%w %q", ErrMoveToCurrent, c.Name)
		}
		if same, ok := c.repo.(SameFiler); ok && same.SameFile(c.Name, toName) {
			return fmt.Errorf("%w %q: %q is kept in the same file", ErrMoveToCurrent, c.Name, toName)
		}
		if !(&Context{Name: toName}).IsTree() {
			// Into the done file or the archive: the lines go as they
			// are, at the end.
			for _, t := range tasks {
				if err := c.remove(t); err != nil {
					return err
				}
			}
			if err := c.addTo(toName, tasks); err != nil {
				return err
			}
			return c.save()
		}
		to, err := c.repo.Context(toName)
		if err != nil {
			return err
		}
		if err := c.fitInto(tasks, to); err != nil {
			return err
		}
		for _, t := range tasks {
			if err := c.remove(t); err != nil {
				return err
			}
			to.add(t)
		}
		if err := to.save(); err != nil {
			return err
		}
		return c.save()
	})
	if err != nil {
		return nil, err
	}
	return tasks, nil
}

// ErrMoveToCurrent is a move to the context the task is in: by its
// name, another spelling of it (ContextFileName), or a context kept in
// the same file (SameFiler).
var ErrMoveToCurrent = errors.New("cannot move task to its current context")

// MoveToTarget moves the indexed task, with every task below it, as
// Move does, to the context a user typed as typed: the one ContextTarget
// names for it among the contexts the transaction lists, so a context
// another htt made meanwhile, in another case, is the one the task goes
// to. A new name makes the context. It returns the tasks moved, as Move
// does, and the context's name, as stored. The context the task is in,
// in any spelling, is refused (ErrMoveToCurrent: any spelling of it
// names it), as is a name ContextTarget refuses; nothing changes.
func (c *Context) MoveToTarget(strID, typed string) ([]*Task, string, error) {
	var tasks []*Task
	var to string
	err := c.transact(func() error {
		names, err := c.repo.ContextNames()
		if err != nil {
			return err
		}
		if to, _, err = ContextTarget(names, typed); err != nil {
			return err
		}
		tasks, err = c.Move(strID, to)
		return err
	})
	if err != nil {
		return nil, "", err
	}
	return tasks, to, nil
}

// Complete marks the indexed task complete (annotating it with the
// originating context name), moves it into the "done" context, and
// persists both. A task with open tasks below it, at any depth, takes
// a choice (Subtasks): SubtasksAsk refuses with ErrOpenSubtasks,
// changing nothing; SubtasksLeave completes the task alone, its
// subtasks staying open and naming it; SubtasksComplete completes
// every open task below it too. Returns the tasks completed, the
// indexed one first, then the rest in tree order.
//
// Same save-order reasoning as Move: done is saved first so a partial
// failure errs toward duplication over loss. Completing a task that is
// already in the done context is rejected since the task is already
// there and the "originating context" annotation would be misleading.
func (c *Context) Complete(strID string, subtasks Subtasks) ([]*Task, error) {
	var tasks []*Task
	err := c.transact(func() error {
		target, err := c.GetTaskByStrId(strID)
		if err != nil {
			return err
		}
		if c.Name == DoneContextName {
			return fmt.Errorf("cannot complete a task already in %q", DoneContextName)
		}
		open, err := c.OpenSubtasks(strID)
		if err != nil {
			return err
		}
		tasks = []*Task{target}
		switch {
		case len(open) == 0 || subtasks == SubtasksLeave:
		case subtasks == SubtasksComplete:
			tasks = append(tasks, open...)
		default:
			return fmt.Errorf("task %s: %w (%d)", strID, ErrOpenSubtasks, len(open))
		}
		now := time.Now()
		for _, t := range tasks {
			if _, err := t.markCompleted(c, now); err != nil {
				return fmt.Errorf("mark task complete: %w", err)
			}
			if err := c.remove(t); err != nil {
				return err
			}
		}
		if err := c.addTo(DoneContextName, tasks); err != nil {
			return err
		}
		return c.save()
	})
	if err != nil {
		return nil, err
	}
	return tasks, nil
}

// IntoDone sends the indexed task to the done file (`htt todo move N
// done`, the TUI's m with done). An open task is completed, as Complete
// completes it, subtasks answering for its open subtasks. A task already
// completed goes as it is: its line, dates and annotations kept, but for
// context:<c.Name>, added when it has no context: (keepCompleted). It
// goes alone, without the question about its open subtasks, which stay,
// naming it, as Complete leaves them; but SubtasksComplete completes
// them too, as Complete does, and sends them with it. Its done subtasks
// stay, as Complete leaves them.
//
// It returns the task already completed that it moved (nil for an open
// task) and the tasks it completed. From the done file itself, the task
// is there already: refused (ErrMoveToCurrent), nothing changed.
func (c *Context) IntoDone(strID string, subtasks Subtasks) (moved *Task, completed []*Task, err error) {
	err = c.transact(func() error {
		moved, completed = nil, nil
		if c.Name == DoneContextName {
			return fmt.Errorf("%w %q", ErrMoveToCurrent, c.Name)
		}
		target, err := c.GetTaskByStrId(strID)
		if err != nil {
			return err
		}
		if !target.Completed {
			completed, err = c.Complete(strID, subtasks)
			return err
		}
		var open []*Task
		if subtasks == SubtasksComplete {
			if open, err = c.OpenSubtasks(strID); err != nil {
				return err
			}
		}
		if err := keepCompleted(target, c.Name); err != nil {
			return err
		}
		now := time.Now()
		for _, t := range open {
			if _, err := t.markCompleted(c, now); err != nil {
				return fmt.Errorf("mark task complete: %w", err)
			}
		}
		tasks := append([]*Task{target}, open...)
		for _, t := range tasks {
			if err := c.remove(t); err != nil {
				return err
			}
		}
		if err := c.addTo(DoneContextName, tasks); err != nil {
			return err
		}
		moved, completed = target, open
		return c.save()
	})
	if err != nil {
		return nil, nil, err
	}
	return moved, completed, nil
}

// keepCompleted readies task, already completed, for the done file as
// it is: only context:<from> is added, when it has no context:, so the
// done file says where it was done (IntoDone, AddCompleted).
func keepCompleted(task *Task, from string) error {
	if _, ok := task.Annotations[contextKey]; ok {
		return nil
	}
	if _, err := task.Annotate(contextKey, from); err != nil {
		return fmt.Errorf("annotate completed task: %w", err)
	}
	return nil
}

// AddCompleted adds task to r's done file completed, as if it had been
// added to the context called from (AddTask) and completed there at
// once (Complete): dated today unless it has a created date, marked done
// today, and annotated context:from (`htt todo add-to done`). A task
// already completed goes as it is, as IntoDone sends one: only
// context:from is added, when it has no context:. One transaction,
// which neither reads nor writes from's own file. From the done file
// itself, which no task is done in, it's refused, as Complete refuses
// there, and nothing is added.
func AddCompleted(r Repository, from string, task *Task) error {
	if from == DoneContextName {
		return fmt.Errorf("cannot complete a task already in %q", DoneContextName)
	}
	c := &Context{Name: from}
	if task.Completed {
		if err := keepCompleted(task, from); err != nil {
			return err
		}
	} else {
		now := time.Now()
		task.StampCreated(now)
		if _, err := task.markCompleted(c, now); err != nil {
			return fmt.Errorf("mark task complete: %w", err)
		}
	}
	return r.Transact(func(tx Repository) error {
		c.repo = tx
		return c.addTo(DoneContextName, []*Task{task})
	})
}

// SetPriority assigns priority to the indexed task and persists. Returns
// (snapshot, mutated) so the CLI can show "Before:" / "After:". Returns
// an error for priorities outside the valid range [A-C].
//
// The regex matches Task.setPriority's actual supported range. Wider
// regexes (e.g. [A-F]) pass validation here but get silently coerced to
// empty by setPriority — making a typo look like a clean priority-clear,
// which is data loss without a diagnostic.
func (c *Context) SetPriority(strID, priority string) (*Task, *Task, error) {
	if !validPriorityRE.MatchString(priority) {
		return nil, nil, fmt.Errorf("invalid priority %q (must be one of A, B, C)", priority)
	}
	return c.priorityTransform(strID, func(t *Task) *Task { return t.setPriority(priority) })
}

// IncreasePriority raises the indexed task's priority by one step and persists.
func (c *Context) IncreasePriority(strID string) (*Task, *Task, error) {
	return c.priorityTransform(strID, func(t *Task) *Task { return t.increasePriority() })
}

// DecreasePriority lowers the indexed task's priority by one step and persists.
func (c *Context) DecreasePriority(strID string) (*Task, *Task, error) {
	return c.priorityTransform(strID, func(t *Task) *Task { return t.decreasePriority() })
}

// priorityTransform centralises the snapshot-mutate-sort-save pattern
// shared by SetPriority / IncreasePriority / DecreasePriority.
//
// Snapshot must happen before transform: the Task mutators
// (setPriority / increasePriority / decreasePriority) mutate the
// receiver in place and return the same pointer, so without a
// pre-snapshot a "Before:" view would render the post-mutation state.
//
// Sort must happen before Save: priority is a sort key, and the
// on-disk file is the source of truth on the next reload (which both
// CLI re-invocations and the TUI's refresh path use). Sorting only the
// in-memory copy after Save would let the displayed order desync from
// the disk order on the next refresh.
func (c *Context) priorityTransform(strID string, transform func(*Task) *Task) (*Task, *Task, error) {
	var snapshot, mutated *Task
	err := c.transact(func() error {
		target, err := c.GetTaskByStrId(strID)
		if err != nil {
			return err
		}
		if snapshot, err = NewTask(target.Raw); err != nil {
			return fmt.Errorf("snapshot task: %w", err)
		}
		mutated = transform(target)
		c.Sort()
		return c.save()
	})
	if err != nil {
		return nil, nil, err
	}
	return snapshot, mutated, nil
}

// save saves the context through its repository, arranged first
// (Arrange): when htt writes a context file, every subtree is directly
// below its parent. Every persistent method saves through it, within
// its transaction.
func (c *Context) save() error {
	c.Arrange()
	c.doneIDs = nil // a completion may have added to them
	return c.repo.Save(c)
}

// add appends a task to the in-memory slice. Internal helper used by the
// persistent methods; not exported so external callers must go through
// AddTask (which persists).
func (c *Context) add(t *Task) {
	c.Tasks = append(c.Tasks, t)
}

// remove drops a task pointer from the in-memory slice by identity.
// Returns an error if the task isn't present. Internal helper.
func (c *Context) remove(target *Task) error {
	for i, t := range c.Tasks {
		if t == target {
			c.Tasks = append(c.Tasks[:i], c.Tasks[i+1:]...)
			return nil
		}
	}
	return fmt.Errorf("could not find task %v in context %q", target.Raw, c.Name)
}

// replaceInPlace swaps old for new in the in-memory slice. Internal
// helper used by Replace.
func (c *Context) replaceInPlace(old, new *Task) error {
	idx, err := c.GetTaskIndex(old)
	if err != nil {
		return err
	}
	c.Tasks[idx] = new
	return nil
}

var validPriorityRE = regexp.MustCompile(`^[ABC]$`)
