package domain

import (
	"errors"
	"fmt"
	"slices"
	"strconv"
)

// Following a task (docs/design/safe-writes.md, "Limits"): a task
// number is read when a command starts. A command that then waits for
// the user (the CLI's `todo edit` while the editor is open, its
// question about open subtasks, the TUI's actions on the task it
// showed) remembers the task's line too, and when the user answers,
// finds the task by it in the file as it is then: another htt may have
// added or removed a task above it meanwhile. A task that changed or
// went meanwhile is left alone.
//
// A command can be given the line too (the CLI's --expect), so that a
// batch of commands planned from one listing, by its numbers, acts on
// the tasks it listed, wherever the commands before it moved them: a
// TaskRef, resolved in the change's own transaction (OnTasks).

var (
	// ErrTaskChanged: the task a command waited on the user for isn't
	// in the file as it was (FindTask), changed or removed elsewhere.
	ErrTaskChanged = errors.New("the task changed or went elsewhere")
	// ErrSubtasksChanged: the open subtasks a question asked about
	// aren't the task's open subtasks any more.
	ErrSubtasksChanged = errors.New("its open subtasks changed elsewhere")
)

// FindTask finds, among tasks (a context's, as its file holds them
// now), the task that was at index as raw: still at index, or, if the
// file moved it, the one task with that line. -1 when it isn't there,
// or several tasks have its line and none is at index.
func FindTask(tasks []*Task, index int, raw string) int {
	if index >= 0 && index < len(tasks) && tasks[index].Raw == raw {
		return index
	}
	at := -1
	for i, t := range tasks {
		if t.Raw == raw {
			if at >= 0 {
				return -1
			}
			at = i
		}
	}
	return at
}

// TaskRef is a task as a command names it: its number, N, as typed,
// and, when the command was given it, Line, the line the task is
// expected to have, as its file holds it (Task.Raw). Without a Line,
// the task is whichever task is number N.
type TaskRef struct {
	N    string
	Line string
}

// TaskLineError is a task named by its number and its line (TaskRef)
// that isn't there as named: task N hasn't that line, and no other task
// has it (Holders 0: it changed or went), or several do (Holders, more
// than one), so which one was meant can't be told. It is an
// ErrTaskChanged (errors.Is).
type TaskLineError struct {
	Ref     TaskRef
	Context string // the context's name
	Holders int    // the tasks with the line: none, or more than one
}

func (e *TaskLineError) Error() string {
	if e.Holders == 0 {
		return fmt.Sprintf("task %s isn't %q, and no task in %s has that line: it changed or went; nothing was changed",
			e.Ref.N, e.Ref.Line, e.Context)
	}
	return fmt.Sprintf("task %s isn't %q, and %d tasks in %s have that line, so htt can't tell which one is meant; nothing was changed",
		e.Ref.N, e.Ref.Line, e.Holders, e.Context)
}

// Is makes a TaskLineError an ErrTaskChanged.
func (e *TaskLineError) Is(target error) bool { return target == ErrTaskChanged }

// Resolve returns the number, in the context as it holds its tasks now,
// of the task ref names: without a Line, ref.N as it is (the operation
// given it says when there's no such task); with one, FindTask's: task
// N if its line is Line, or else the one task with that line. When no
// task has it, or several do and none is task N, the error is a
// TaskLineError.
func (c *Context) Resolve(ref TaskRef) (string, error) {
	if ref.Line == "" {
		return ref.N, nil
	}
	index, err := strconv.Atoi(ref.N)
	if err != nil {
		return "", fmt.Errorf("%q isn't a task number", ref.N)
	}
	if at := FindTask(c.Tasks, index, ref.Line); at >= 0 {
		return strconv.Itoa(at), nil
	}
	holders := 0
	for _, t := range c.Tasks {
		if t.Raw == ref.Line {
			holders++
		}
	}
	return "", &TaskLineError{Ref: ref, Context: c.Name, Holders: holders}
}

// OnTasks runs act as one transaction (Transact) on the tasks refs
// name: each is resolved (Resolve) in the context as the store holds it
// when the transaction runs, and act gets their numbers then, in refs'
// order, to call the persistent methods with. So a task named by its
// line is acted on where it is, in the file as it is, even when another
// program changed it since the command read it: the transaction then
// runs again. When a task isn't there as named, act doesn't run and
// nothing is saved.
func (c *Context) OnTasks(refs []TaskRef, act func(c *Context, n []string) error) error {
	return c.Transact(func(c *Context) error {
		n := make([]string, len(refs))
		for i, ref := range refs {
			var err error
			if n[i], err = c.Resolve(ref); err != nil {
				return err
			}
		}
		return act(c, n)
	})
}

// OnTask is OnTasks for one task.
func (c *Context) OnTask(ref TaskRef, act func(c *Context, n string) error) error {
	return c.OnTasks([]TaskRef{ref}, func(c *Context, n []string) error { return act(c, n[0]) })
}

// ReplaceFound replaces the task that was at index as raw, found in the
// context as the store holds it now (FindTask), with replacement, and
// persists, as one transaction (OnTask). It returns the task replaced,
// as Replace does. When the task isn't there, nothing is saved, and the
// error is ErrTaskChanged.
func (c *Context) ReplaceFound(index int, raw string, replacement *Task) (*Task, error) {
	var before *Task
	err := c.OnTask(TaskRef{N: strconv.Itoa(index), Line: raw}, func(c *Context, n string) error {
		var err error
		before, err = c.Replace(n, replacement)
		return err
	})
	if err != nil {
		return nil, err
	}
	return before, nil
}

// CompleteFound completes, as the user answered the question about its
// open subtasks (choice), the task that was at index as raw when it was
// asked, found in the context as the store holds it now (FindTask),
// provided its open subtasks are the ones asked about (open, their
// lines, in tree order), as one transaction (OnTask). It returns the
// tasks completed, as Complete does. When the task isn't there, the
// error is ErrTaskChanged; when its open subtasks aren't those, it's
// ErrSubtasksChanged; nothing is completed.
func (c *Context) CompleteFound(index int, raw string, open []string, choice Subtasks) ([]*Task, error) {
	var done []*Task
	err := c.OnTask(TaskRef{N: strconv.Itoa(index), Line: raw}, func(c *Context, n string) error {
		now, err := c.OpenSubtasks(n)
		if err != nil {
			return err
		}
		if !slices.Equal(rawLines(now), open) {
			return ErrSubtasksChanged
		}
		done, err = c.Complete(n, choice)
		return err
	})
	if err != nil {
		return nil, err
	}
	return done, nil
}
