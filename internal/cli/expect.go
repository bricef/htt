package cli

import (
	"errors"
	"strings"

	"github.com/bricef/htt/internal/domain"
	"github.com/spf13/cobra"
)

// --expect and --expect-parent: a command that acts on task N, given the
// line the task had when the user (or a script, or an agent) listed it,
// acts on that task wherever the file has it now, or refuses
// (domain.TaskRef, Context.OnTasks). So a batch of commands planned from
// one listing acts on the tasks it listed, whatever the commands before
// it did to the numbers. Only one command runs at a time, so every
// command shares the two values; resetReplFlags clears them.
var expectLine, expectParent string

// taskLine is a flag that takes a task's line, spaces around it
// trimmed, as a context's file holds it, and refuses an empty one: an
// empty --expect would read as none, and act on task N whatever it is.
type taskLine struct{ value *string }

func (f taskLine) String() string {
	if f.value == nil { // pflag's zero value, for its help
		return ""
	}
	return *f.value
}

func (f taskLine) Set(s string) error {
	s = strings.TrimSpace(s)
	if s == "" {
		return errors.New("give the task's whole line, as htt todo show --flat prints it after its number; not empty")
	}
	*f.value = s
	return nil
}

func (f taskLine) Type() string { return "string" }

// taskRef is the task numbered n, with the line --expect gives it.
func taskRef(n string) domain.TaskRef {
	return domain.TaskRef{N: n, Line: expectLine}
}

// parentRef is the task numbered n, with the line --expect-parent
// gives it.
func parentRef(n string) domain.TaskRef {
	return domain.TaskRef{N: n, Line: expectParent}
}

const expectUsage = "Act only on the task whose line is `LINE`: task N if it still is, " +
	"or else the one task with that line; otherwise refuse, changing nothing"

func init() {
	for _, c := range []*cobra.Command{do, deleteTodo, priority, priUp, priDown, replace, move, nest, unnest, edit, Begin} {
		c.Flags().Var(taskLine{&expectLine}, "expect", expectUsage)
	}
	nest.Flags().Var(taskLine{&expectParent}, "expect-parent",
		"As --expect, for the parent task, M: the task whose line is `LINE`")
	for _, c := range []*cobra.Command{add, addTo} {
		c.Flags().Var(taskLine{&expectParent}, "expect-parent",
			"As --expect, for the task --under names: the task whose line is `LINE`")
	}
}
