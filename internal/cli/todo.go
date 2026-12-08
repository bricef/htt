package cli

import (
	"errors"
	"fmt"
	"math/rand"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/bricef/htt/internal/dates"
	"github.com/bricef/htt/internal/domain"
	"github.com/bricef/htt/internal/utils"
	"github.com/spf13/cobra"
)

var TodoCommand = &cobra.Command{

	Use:   "todo",
	Short: "Manage todo lists.",
	Long: `Manage todo lists: one for each context, each a todo.txt file. With
no command, show the current context's tasks.

Every todo command acts on the current context, or, given --context
NAME, on that context without switching to it. NAME is a context's
name, in any case, or done or archive; a name no context has is an
error, never a new context.

Every command that acts on task N takes --expect LINE, the task's
whole line: it acts on task N if its line is LINE, or else on the one
task whose line is LINE, and otherwise changes nothing. So changes
planned from one listing find their tasks, however the changes before
them moved the numbers. A change rewrites its own task's line (a
priority, an id: or p: tag), so a second change to that task takes the
line htt printed after the first. htt help agents is the guide for
scripts and LLM agents.`,
	Args:    cobra.NoArgs,
	Aliases: []string{"t"},
	RunE: func(cmd *cobra.Command, args []string) error {
		ctx, err := todoContext()
		if err != nil {
			return err
		}
		printContext(ctx, false)
		return nil
	},
}

var addDue, addUnder string

var add = &cobra.Command{
	Use:     "add <entry...>",
	Aliases: []string{"a"},
	Short:   "Add an item to the current tasklist",
	Long: `Add an item to the current tasklist.

The list is kept in priority order, (A) first, then (B) and (C), then
tasks without a priority, tasks of a priority in the order they were
added: a new task goes after the tasks of its priority, so the numbers
below it shift by one.

The --due flag accepts an absolute date (YYYY-MM-DD) or a natural-
language phrase ("Friday", "tomorrow", "in two weeks", "next Monday").
The phrase is resolved to a date and stored as a due: annotation on
the task — the file always carries a structured date, regardless of
how the user typed it.

--under N adds the task as a subtask of task N: the task gets p:ID,
and task N gets id:ID if it has none (the smallest number no id: or
p: in the file uses). The subtask goes after task N's last subtask,
or among them by priority, so the numbers below it shift by one.

Added to done (--context done), the task is added completed, as
htt todo add-to done adds it: annotated context:NAME with the current
context, or, typed already completed, as it is. With done itself the
current context, there's no context the task was done in, so it's
refused.`,
	Args: cobra.MinimumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		toDone, err := addsToDone()
		if err != nil {
			return err
		}
		if toDone {
			return addCompleted(args, addDue, addUnder)
		}
		ctx, err := todoContext()
		if err != nil {
			return err
		}
		return addTask(ctx, args, addDue, addUnder)
	},
}

// addsToDone reports whether add adds to the done file: --context names
// it (in any case, spaces aside, as contextNamed reads the name), or,
// without --context, it's the current context. Such a task is added
// completed (addCompleted), as add-to done adds it.
func addsToDone() (bool, error) {
	if todoContextName != "" {
		return domain.MovesToDone(todoContextName), nil
	}
	current, err := repo().CurrentContextName()
	if err != nil {
		return false, fmt.Errorf("read the current context: %w", err)
	}
	return current == domain.DoneContextName, nil
}

// addTask adds the task typed as args to ctx, with its --due, and
// under the task --under names when it names one, and says so.
func addTask(ctx *domain.Context, args []string, due, under string) error {
	task, err := typedTask(args, due)
	if err != nil {
		return err
	}
	if err := addInto(ctx, task, under, ""); err != nil {
		return err
	}
	sayAdded(ctx, task, under, "")
	return nil
}

// typedTask is the task typed as args, with its --due.
func typedTask(args []string, due string) (*domain.Task, error) {
	task, err := domain.NewTask(strings.Join(args, " "))
	if err != nil {
		return nil, fmt.Errorf("parse task: %w", err)
	}
	if err := applyDueFlag(task, due); err != nil {
		return nil, err
	}
	return task, nil
}

// addInto adds task to ctx, under the task --under names when it names
// one (the one whose line --expect-parent gives, when it's given). to
// is what follows "add task" in its errors (" to <context>" for
// add-to).
func addInto(ctx *domain.Context, task *domain.Task, under, to string) error {
	if under == "" {
		if expectParent != "" {
			return errors.New("--expect-parent needs --under: it's the line of the task --under names")
		}
		if err := ctx.AddTask(task); err != nil {
			return fmt.Errorf("add task%s: %w", to, err)
		}
		return nil
	}
	// The parent is found in the add's transaction, which may run more
	// than once; adding changes the task, so each run adds it as given.
	given := task.Raw
	err := ctx.OnTask(parentRef(under), func(c *domain.Context, n string) error {
		again, err := domain.NewTask(given)
		if err != nil {
			return err
		}
		*task = *again
		if _, err := c.GetTaskByStrId(n); err != nil {
			return fmt.Errorf("--under: %w", err)
		}
		if err := c.AddSubtask(n, task); err != nil {
			return fmt.Errorf("add subtask of task %s%s: %w", under, to, err)
		}
		return nil
	})
	if errors.Is(err, domain.ErrTaskChanged) {
		return fmt.Errorf("add subtask%s: %w", to, err)
	}
	return err
}

// sayAdded says task was added to ctx: "Added: <task>", then to (" to
// <context>" for add-to), and with --under, the task it went under.
func sayAdded(ctx *domain.Context, task *domain.Task, under, to string) {
	fmt.Printf("Added: %v%s\n", task.ConsoleString(), to)
	// The parent as written: the task the subtask's p: names in ctx, as
	// the add saved it. Task N when the command loaded the list may be
	// another: the number is read when the add runs, on the file as it
	// is then.
	if i := slices.Index(ctx.Tasks, task); under != "" && i >= 0 {
		if parent := domain.NewTree(ctx.Tasks, nil).Nodes[i].Parent; parent != nil {
			fmt.Printf("Under: %v\n", parent.Task.ConsoleString())
		}
	}
	warnTypedTask(ctx, task)
}

var addToDue, addToUnder string

// taskNumber is a string flag that takes a task number, a whole number,
// and refuses anything else: an empty --under would otherwise read as
// no --under at all, and add a top-level task.
type taskNumber struct{ value *string }

func (f taskNumber) String() string {
	if f.value == nil { // pflag's zero value, for its help
		return ""
	}
	return *f.value
}

func (f taskNumber) Set(s string) error {
	if n, err := strconv.Atoi(s); err != nil || n < 0 {
		return errors.New("not a task number")
	}
	*f.value = s
	return nil
}

func (f taskNumber) Type() string { return "string" }

var addTo = &cobra.Command{
	Use:   "add-to <context> <entry...>",
	Short: "Add an item to a specific tasklist",
	Long: `Add an item to a specific tasklist, as add does to the current one.
--under N names a task of that list.

The list is named as ` + "`htt todo context`" + ` names it: a context there in
another case, or with spaces around the name, is that context (Work is
work); a new name makes the context, stored as a file name (garden plot
is garden_plot); a name with no letter or digit is refused. done and
archive, in any case, are htt's own lists.

A task added to done is added completed, as if added to the current
context and completed there at once (htt todo do): marked x, completed
today, created today unless it gives a date, and annotated
context:NAME with the current context, whose own list is left as it
is. A task typed already completed goes as it is: its dates kept,
context:NAME added only when it has no context:.`,
	Args: cobra.MinimumNArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		if err := noContextFlag("add-to names its context; htt todo add --context NAME adds to one too"); err != nil {
			return err
		}
		if domain.MovesToDone(args[0]) {
			return addCompleted(args[1:], addToDue, addToUnder)
		}
		// The context is named in the transaction the task is added in
		// (domain.TransactTarget), so a context another htt made
		// meanwhile, in another case, is the one the task goes to. The
		// add may run more than once: each run makes the task afresh (a
		// run before may have given the last one a p:).
		var task *domain.Task
		var failed error // the add's own error, said as it is
		ctx, err := domain.TransactTarget(repo(), args[0], func(c *domain.Context) error {
			if task, failed = typedTask(args[1:], addToDue); failed == nil {
				failed = addInto(c, task, addToUnder, " to "+c.ConsoleString())
			}
			return failed
		})
		switch {
		case err != nil && failed == nil: // the name refused, another htt busy, …
			return fmt.Errorf("add task to %s: %w", args[0], err)
		case err != nil:
			return err
		}
		sayAdded(ctx, task, addToUnder, " to "+ctx.ConsoleString())
		return nil
	},
}

// addCompleted is `htt todo add-to done`, and `htt todo add` into done:
// the task typed as args, with its due (--due), added to done
// completed, as if added to the current context and completed there at
// once (domain.AddCompleted), and says so as do does; a task typed
// already completed is added as it is, and htt says it added it. The
// done file holds no subtasks, so under (--under) is refused, as it
// was; and so is a current context of done, which no task is done in.
func addCompleted(args []string, due, under string) error {
	switch {
	case under != "":
		return fmt.Errorf("add subtask of task %s to %s: %w", under, domain.DoneContextName, domain.ErrNotATree)
	case expectParent != "":
		return errors.New("--expect-parent needs --under: it's the line of the task --under names")
	}
	task, err := typedTask(args, due)
	if err != nil {
		return err
	}
	from, err := repo().CurrentContextName()
	if err != nil {
		return fmt.Errorf("read the current context: %w", err)
	}
	if from == domain.DoneContextName {
		return errors.New("add task to done: the current context is done, and a task completed is annotated with the context it was done in: switch to that context first")
	}
	already := task.Completed // goes as it is
	if err := domain.AddCompleted(repo(), from, task); err != nil {
		return fmt.Errorf("add task to done: %w", err)
	}
	if already {
		fmt.Printf("Added: %v to %v\n", task.ConsoleString(), (&domain.Context{Name: domain.DoneContextName}).ConsoleString())
	} else {
		printCompleted([]*domain.Task{task})
	}
	warnTypedDone(task)
	return nil
}

// warnTypedDone warns about the dates of task, typed and appended to
// the done file (add-to done), as add-to warns about a task it adds to
// a context (warnTypedTask), naming the line it went to. The append
// doesn't read the file, so it's read here for that line only when
// there's something to say: the last line of the file that is task's.
func warnTypedDone(task *domain.Task) {
	if len(task.DateWarnings()) == 0 {
		return
	}
	r := baseRepo() // without the warnings about the file's other lines
	done, err := r.Context(domain.DoneContextName)
	if err != nil {
		return // the next command to read the file says why
	}
	var last *domain.Task
	for _, t := range done.Tasks {
		if t.Raw == task.Raw && (last == nil || t.FileLine > last.FileLine) {
			last = t
		}
	}
	if last != nil {
		warnDates(contextFile(r, done), []*domain.Task{last})
	}
}

// applyDueFlag resolves a --due flag value (absolute date or natural-
// language phrase) and stamps it as a due: annotation on task.
// Empty flag is a no-op so callers don't pre-filter. Anchored at
// time.Now() because the flag is a user-facing convenience —
// deterministic clocks are only needed in the dates.ParsePhrase tests.
func applyDueFlag(task *domain.Task, value string) error {
	if value == "" {
		return nil
	}
	due, err := dates.ParsePhrase(value, time.Now())
	if err != nil {
		return fmt.Errorf("parse --due: %w", err)
	}
	if _, err := task.Annotate("due", due.Format("2006-01-02")); err != nil {
		return fmt.Errorf("annotate due date: %w", err)
	}
	return nil
}

var edit = &cobra.Command{
	Use:   "edit <item index>",
	Short: "Edit the item specified in your editor ($VISUAL or $EDITOR)",
	Long: `Edit the item specified in your editor ($VISUAL or $EDITOR).

The task is the one numbered N when the command starts. While the
editor is open, another htt (or your own editor on the file) can add
or remove tasks above it, so on saving htt finds the task by its text:
where it was, or wherever it has moved. If it changed or went
meanwhile, nothing is saved, and htt says where your edit is kept.`,
	Args:    cobra.ExactArgs(1),
	Aliases: []string{"e"},
	RunE: func(cmd *cobra.Command, args []string) error {
		ctx, err := todoContext()
		if err != nil {
			return err
		}
		n, err := ctx.Resolve(taskRef(args[0]))
		if err != nil {
			return fmt.Errorf("get task: %w", err)
		}
		oldTask, err := ctx.GetTaskByStrId(n)
		if err != nil {
			return fmt.Errorf("get task: %w", err)
		}
		// Waiting for the editor, the command follows the task by its
		// line (domain.FindTask), not by its number, which another htt
		// can shift meanwhile.
		index, raw := oldTask.Line, oldTask.Raw

		f, err := os.CreateTemp("", "hypothetical-tracker-todo")
		if err != nil {
			return fmt.Errorf("open temp file: %w", err)
		}
		name := f.Name()
		keep := false // the edit, when it couldn't be saved
		defer func() {
			if !keep {
				_ = os.Remove(name)
			}
		}()

		if _, err := f.WriteString(raw + "\n"); err != nil {
			return fmt.Errorf("write temp file: %w", err)
		}
		if err := f.Close(); err != nil {
			return fmt.Errorf("close temp file: %w", err)
		}

		if err := utils.EditFilePath(name); err != nil {
			return err
		}

		content, err := os.ReadFile(name)
		if err != nil {
			return fmt.Errorf("read temp file: %w", err)
		}
		edited := strings.TrimSpace(string(content))
		if edited == raw || edited == "" {
			utils.Info("New entry was identical or empty. No actions taken.")
			return nil
		}

		newTask, err := domain.NewTask(edited)
		if err != nil {
			return fmt.Errorf("parse replacement: %w", err)
		}
		before, err := ctx.ReplaceFound(index, raw, newTask)
		if errors.Is(err, domain.ErrTaskChanged) {
			keep = true
			return fmt.Errorf("task %d changed or went while you were editing it, so nothing was saved; your edit is kept in %s", index, name)
		}
		if err != nil {
			return fmt.Errorf("replace: %w", err)
		}
		fmt.Printf("Before: %s\n", before.ConsoleString())
		fmt.Printf("After:  %s\n", newTask.ConsoleString())
		warnTypedTask(ctx, newTask)
		return nil
	},
}

var editDone = &cobra.Command{
	Use:     "edit-done",
	Short:   "Open the done file in your editor ($VISUAL or $EDITOR)",
	Args:    cobra.NoArgs,
	Aliases: []string{"ed"},
	RunE: func(cmd *cobra.Command, args []string) error {
		if err := noContextFlag("edit-done opens the done file, whatever the context"); err != nil {
			return err
		}
		path := repo().ContextPath(domain.DoneContextName)
		if path == "" {
			return fmt.Errorf("active repository does not expose a file path")
		}
		return utils.EditFilePath(path)
	},
}

var editArchive = &cobra.Command{
	Use:     "edit-archive",
	Short:   "Open the archive file in your editor (for manual garbage collection)",
	Args:    cobra.NoArgs,
	Aliases: []string{"ea"},
	RunE: func(cmd *cobra.Command, args []string) error {
		if err := noContextFlag("edit-archive opens the archive, whatever the context"); err != nil {
			return err
		}
		path := repo().ContextPath(domain.ArchiveContextName)
		if path == "" {
			return fmt.Errorf("active repository does not expose a file path")
		}
		return utils.EditFilePath(path)
	},
}

var deleteTodo = &cobra.Command{
	Use:     "delete <item index>",
	Short:   "Delete the item specified, with its subtasks (they move to the archive)",
	Aliases: []string{"rm"},
	Args:    cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		ctx, err := todoContext()
		if err != nil {
			return err
		}
		var tasks []*domain.Task
		err = ctx.OnTask(taskRef(args[0]), func(c *domain.Context, n string) error {
			var err error
			tasks, err = c.Delete(n)
			return err
		})
		if err != nil {
			return fmt.Errorf("delete task: %w", err)
		}
		for _, task := range tasks {
			fmt.Printf("Deleted task: %v\n", task.ConsoleString())
		}
		return nil
	},
}

var move = &cobra.Command{
	Use:   "move <item index> <new context>",
	Short: "Move the task, with its subtasks, to a different context",
	Long: `Move the task, with its subtasks, to a different context.

The task becomes a top-level task there (it loses its p:, since a
parent is always in the same file as its subtasks), and any id: of the
tasks moved that the other context already uses is renumbered there,
their p: tags with it. A task whose only text is its p: can't lose it,
so it can't be moved.

A done task moved from the done file back to the context it was
completed in links up again: it keeps its p: when its parent is there,
and its id: when the p: tags there naming that id can name no other
task, so its subtasks are under it again.

The context is named as ` + "`htt todo context`" + ` names it: a context there in
another case, or with spaces around the name, is that context (Work is
work); a new name makes the context, stored as a file name (garden plot
is garden_plot); a name with no letter or digit is refused, and so is
the task's own context, however it's spelled. done and archive, in any
case, are htt's own lists: a task moved to the archive goes as it is.

Moving a task to done completes it, exactly as htt todo do does: it's
marked done today and annotated with the context it came from. A task
with open subtasks asks first, on the terminal; without one, give
--leave-subtasks or --with-subtasks, do's answers, which only a move to
done takes.

A task already completed goes as it is, rather than being completed
again: its dates and annotations kept (so a done task deleted to the
archive goes back as it was), context:NAME added only when it has no
context:. It goes alone, nothing asked: its subtasks stay, unless
--with-subtasks completes its open ones and takes them along.`,
	Aliases: []string{"mv"},
	Args:    cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		toDone := domain.MovesToDone(args[1])
		if !toDone && (leaveSubtasks || withSubtasks) {
			return errors.New("--leave-subtasks and --with-subtasks are for a move into done, which completes the task as htt todo do does")
		}
		if err := subtaskFlags(); err != nil {
			return err
		}
		ctx, err := todoContext()
		if err != nil {
			return err
		}
		// Into done, the task is completed by do's own code. From done
		// itself, it's the move's own refusal: done is the task's
		// context.
		if toDone && ctx.Name != domain.DoneContextName {
			return completeTask(ctx, args[0], true)
		}
		// The task is found (--expect) and the target named
		// (MoveToTarget) in one transaction.
		var tasks []*domain.Task
		var to string
		err = ctx.OnTask(taskRef(args[0]), func(c *domain.Context, n string) error {
			var err error
			tasks, to, err = c.MoveToTarget(n, args[1])
			return err
		})
		if err != nil {
			return fmt.Errorf("move task: %w", err)
		}
		fromCtx := &domain.Context{Name: ctx.Name}
		toCtx := &domain.Context{Name: to}
		for _, task := range tasks {
			fmt.Printf("Moved %v from %v to %v.\n", task.ConsoleString(), fromCtx.ConsoleString(), toCtx.ConsoleString())
		}
		return nil
	},
}

var nest = &cobra.Command{
	Use:   "nest <item index> <parent index>",
	Short: "Put a task, with its subtasks, under another task",
	Long: `Put a task, with its subtasks, under another task: the task gets
p:ID, naming the parent, and the parent gets id:ID if it has none (the
smallest number no id: or p: in the file uses).

The task goes after the parent's last subtask, or among them by
priority, so line numbers shift. Nesting a task under itself or under
one of its own subtasks is refused.`,
	Args: cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		ctx, err := todoContext()
		if err != nil {
			return err
		}
		var task, parent *domain.Task
		refs := []domain.TaskRef{taskRef(args[0]), parentRef(args[1])}
		err = ctx.OnTasks(refs, func(c *domain.Context, n []string) error {
			// Two lines that find one task (the task's own line given
			// for the parent too): say so, not "below itself".
			if n[0] == n[1] && args[0] != args[1] {
				return fmt.Errorf("--expect and --expect-parent both found task %s: give each task's own line", n[0])
			}
			var err error
			task, parent, err = c.Nest(n[0], n[1])
			return err
		})
		if err != nil {
			return fmt.Errorf("nest task %s under task %s: %w", args[0], args[1], err)
		}
		fmt.Printf("Nested: %v\n", task.ConsoleString())
		fmt.Printf("Under:  %v\n", parent.ConsoleString())
		return nil
	},
}

var unnest = &cobra.Command{
	Use:   "unnest <item index>",
	Short: "Make a subtask a top-level task, with its own subtasks",
	Long: `Make a subtask a top-level task, with its own subtasks: its p: tags
go, and it takes its place among the top-level tasks by priority,
after the top-level task it was under if they share a priority. Its
old parent keeps its id:.`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		ctx, err := todoContext()
		if err != nil {
			return err
		}
		var task *domain.Task
		err = ctx.OnTask(taskRef(args[0]), func(c *domain.Context, n string) error {
			var err error
			task, err = c.Unnest(n)
			return err
		})
		if err != nil {
			return fmt.Errorf("unnest task %s: %w", args[0], err)
		}
		fmt.Printf("Unnested: %v\n", task.ConsoleString())
		return nil
	},
}

var random = &cobra.Command{
	Use:   "random",
	Short: "Select an item at random from the tasklist",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		current, err := todoContext()
		if err != nil {
			return err
		}
		if len(current.Tasks) == 0 {
			return fmt.Errorf("%s is empty", current.Name)
		}
		task := current.Tasks[rand.Intn(len(current.Tasks))]
		fmt.Println(task.ConsoleString())
		return nil
	},
}

var priUp = &cobra.Command{
	Use:     "up <item index>",
	Aliases: []string{"+"},
	Short:   "Raise the task's priority one step",
	Long: `Raise the task's priority one step: a task without a priority gets
(C), then (B), then (A). A task at (A) stays there. The list is kept
in priority order, so the task moves to its place, and task numbers
can change.

+ is short for up: htt todo + 3.`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		ctx, err := todoContext()
		if err != nil {
			return err
		}
		var old, neu *domain.Task
		err = ctx.OnTask(taskRef(args[0]), func(c *domain.Context, n string) error {
			var err error
			old, neu, err = c.IncreasePriority(n)
			return err
		})
		if err != nil {
			return fmt.Errorf("increase priority: %w", err)
		}
		fmt.Printf("Before: %s\n", old.ConsoleString())
		fmt.Printf("After:  %s\n", neu.ConsoleString())
		return nil
	},
}

// priDown lists - as an alias, for its help, but cobra never finds a
// command by it: minusAsDown gives cobra down instead.
var priDown = &cobra.Command{
	Use:     "down <item index>",
	Aliases: []string{"-"},
	Short:   "Lower the task's priority one step",
	Long: `Lower the task's priority one step: (A) becomes (B), then (C), and
lowering (C) takes the priority away. A task without a priority stays
without. The list is kept in priority order, so the task moves to its
place, and task numbers can change.

- is short for down: htt todo - 3.`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		ctx, err := todoContext()
		if err != nil {
			return err
		}
		var old, neu *domain.Task
		err = ctx.OnTask(taskRef(args[0]), func(c *domain.Context, n string) error {
			var err error
			old, neu, err = c.DecreasePriority(n)
			return err
		})
		if err != nil {
			return fmt.Errorf("decrease priority: %w", err)
		}
		fmt.Printf("Before: %s\n", old.ConsoleString())
		fmt.Printf("After:  %s\n", neu.ConsoleString())
		return nil
	},
}

// minusAsDown returns args with a bare - where todo's command goes
// read as down, so `htt todo - 3` runs `htt todo down 3`. An alias
// can't do this, as + does for up: cobra takes any word starting with
// - for a flag, before it looks up a command, so it never finds one
// named -.
//
// The first word of args that isn't a flag has to be todo or its
// alias, and the next one a bare -. A - after todo's command is that
// command's (`htt todo add - milk` adds "- milk"), and a "--" ends the
// search, as it ends the flags. A flag's value is stepped over with it
// (flagTakesValue), as cobra steps over it looking for the command:
// `htt todo --context work - 3` is down too. args itself is left as it
// is.
func minusAsDown(args []string) []string {
	i := nextWord(args, 0)
	if i < 0 || (args[i] != TodoCommand.Name() && !TodoCommand.HasAlias(args[i])) {
		return args
	}
	j := nextWord(args, i+1)
	if j < 0 || args[j] != "-" {
		return args
	}
	out := slices.Clone(args)
	out[j] = priDown.Name()
	return out
}

// nextWord is the index of the first word of args from i on that isn't
// a flag or a flag's value (a bare - is a word), or -1 if a "--" or the
// end comes first.
func nextWord(args []string, i int) int {
	for ; i < len(args); i++ {
		switch {
		case args[i] == "--":
			return -1
		case len(args[i]) < 2 || args[i][0] != '-':
			return i
		case flagTakesValue(args[i]):
			i++ // its value
		}
	}
	return -1
}

// flagTakesValue reports whether flag, a word of the command line
// before todo's command, takes the word after it as its value, as cobra
// reads the command line to find the command (its stripFlags): a --name
// or -n without "=" does, unless it's a flag that needs none, such as
// --no-color. A flag cobra doesn't know takes one too. Help (--help,
// -h), which cobra adds later, takes none.
func flagTakesValue(flag string) bool {
	if strings.Contains(flag, "=") || flag == "--help" || flag == "-h" {
		return false
	}
	local, inherited := TodoCommand.LocalFlags(), TodoCommand.InheritedFlags()
	name, lookup, orElse := strings.TrimPrefix(flag, "--"), local.Lookup, inherited.Lookup
	if !strings.HasPrefix(flag, "--") {
		if len(flag) != 2 {
			return false // -abc: shorthands run together, which cobra steps over alone
		}
		name, lookup, orElse = flag[1:], local.ShorthandLookup, inherited.ShorthandLookup
	}
	f := lookup(name)
	if f == nil {
		f = orElse(name)
	}
	return f == nil || f.NoOptDefVal == ""
}

var priority = &cobra.Command{
	Use:     "priority <item index> <priority>",
	Short:   "Sets the priority of a set item. Priority must be one of [A, B, C].",
	Args:    cobra.ExactArgs(2),
	Aliases: []string{"pri", "p"},
	RunE: func(cmd *cobra.Command, args []string) error {
		ctx, err := todoContext()
		if err != nil {
			return err
		}
		var old, neu *domain.Task
		err = ctx.OnTask(taskRef(args[0]), func(c *domain.Context, n string) error {
			var err error
			old, neu, err = c.SetPriority(n, args[1])
			return err
		})
		if err != nil {
			return fmt.Errorf("set priority: %w", err)
		}
		fmt.Printf("Before: %s\n", old.ConsoleString())
		fmt.Printf("After:  %s\n", neu.ConsoleString())
		return nil
	},
}

var replace = &cobra.Command{
	Use:     "replace <item number> <entry...>",
	Short:   "Replace an item with a new entry",
	Args:    cobra.MinimumNArgs(2),
	Aliases: []string{"r"},
	RunE: func(cmd *cobra.Command, args []string) error {
		ctx, err := todoContext()
		if err != nil {
			return err
		}
		neu, err := domain.NewTask(strings.Join(args[1:], " "))
		if err != nil {
			return fmt.Errorf("parse replacement: %w", err)
		}
		var old *domain.Task
		err = ctx.OnTask(taskRef(args[0]), func(c *domain.Context, n string) error {
			var err error
			old, err = c.Replace(n, neu)
			return err
		})
		if err != nil {
			return fmt.Errorf("replace task: %w", err)
		}
		fmt.Printf("Before: %s\n", old.ConsoleString())
		fmt.Printf("After: %s\n", neu.ConsoleString())
		warnTypedTask(ctx, neu)
		return nil
	},
}

var context = &cobra.Command{
	Use:     "context [context]",
	Short:   "Show or change the context for tasks",
	Aliases: []string{"switch", "c"},
	Long: `With no argument, print the current context. With one, switch to
that context; a new name makes it, with an empty file, so it's listed
at once.

Context names keep only letters, digits and underscores; any other
character becomes an underscore, so different names can map to the
same context ("weekend hacks!" becomes weekend_hacks_). Spaces around
a name don't count, and nor does case: a name that's already a
context's, in any case, switches to it. A name with no letter or digit
is refused. done and archive are htt's own lists of completed and
deleted tasks: you can switch to them, but no context is made under
those names. The name actually used is printed.`,
	Args: cobra.MaximumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		if err := noContextFlag("htt todo context shows or switches the current context itself; " +
			"give --context to the other todo commands to act on a context without switching to it"); err != nil {
			return err
		}
		if len(args) == 0 {
			current, err := repo().CurrentContext()
			if err != nil {
				return fmt.Errorf("load current context: %w", err)
			}
			fmt.Printf("%s\n", current.ConsoleString())
			return nil
		}

		// htt's own done and archive files can be switched to, as
		// ever, but a context is never made under their names.
		if own, ok := domain.OwnContextName(args[0]); ok {
			if err := repo().SetCurrent(own); err != nil {
				return fmt.Errorf("switch context: %w", err)
			}
			fmt.Println("Now using context: " + own)
			return nil
		}
		// Anything else is named as the TUI's c names it: a new name
		// makes the context's empty file, an existing one (in any
		// case) is switched to.
		name, existed, err := domain.CreateContext(repo(), args[0])
		if err != nil {
			return fmt.Errorf("switch context: %w", err)
		}
		if !existed {
			fmt.Printf("Created context %s.\n", name)
		}
		fmt.Println("Now using context: " + name)
		return nil
	},
}

var todoStatus = &cobra.Command{
	Use:     "status",
	Short:   "Show the current status of todos",
	Aliases: []string{"?"},
	Args:    cobra.NoArgs,
	Long: `Show the contexts you can switch to, the current context, and its
tasks. With --context, the tasks are that context's, and a line says
which; the current context stays the one it was.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		// The context shown first, so a --context naming none fails
		// before anything is printed.
		shown, err := todoContext()
		if err != nil {
			return err
		}
		current, err := repo().CurrentContextName()
		if err != nil {
			return fmt.Errorf("read the current context: %w", err)
		}
		names, err := domain.SwitchableContextNames(repo())
		if err != nil {
			return fmt.Errorf("list contexts: %w", err)
		}

		fmt.Printf("Available Contexts: ")
		for _, name := range names {
			c := &domain.Context{Name: name}
			fmt.Printf("%s ", c.ConsoleString())
		}
		fmt.Println()
		fmt.Printf("Current Context: %s\n", (&domain.Context{Name: current}).ConsoleString())
		if todoContextName != "" {
			fmt.Printf("Showing Context: %s\n", shown.ConsoleString())
		}
		printContext(shown, false)
		return nil
	},
}

var search = &cobra.Command{
	Use:     "search <expression...>",
	Aliases: []string{"query", "q"},
	Short:   "Search in current context for tasks matching the given expression.",
	Long:    "Search in current context for tasks matching the given expression.\nThe expression is a Go regular expression, matched case-insensitively\nagainst the whole task line (dates, priority and annotations included).",
	Args:    cobra.MinimumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		current, err := todoContext()
		if err != nil {
			return err
		}

		restr := "(?i)" + strings.Join(args[0:], " ")
		re, err := regexp.Compile(restr)
		if err != nil {
			return fmt.Errorf("invalid regular expression: %w", err)
		}

		current.ShowOnly(func(t *domain.Task) bool {
			return re.MatchString(t.Raw)
		})
		return nil
	},
}

func init() {
	add.Flags().StringVar(&addDue, "due", "",
		"Due date: absolute (YYYY-MM-DD) or phrase (Friday, tomorrow, in two weeks)")
	addTo.Flags().StringVar(&addToDue, "due", "",
		"Due date: absolute (YYYY-MM-DD) or phrase (Friday, tomorrow, in two weeks)")
	add.Flags().Var(taskNumber{&addUnder}, "under", "Add it as a subtask of task `N`")
	addTo.Flags().Var(taskNumber{&addToUnder}, "under", "Add it as a subtask of task `N` of that context")

	TodoCommand.AddCommand(add)
	TodoCommand.AddCommand(addTo)
	TodoCommand.AddCommand(show)
	TodoCommand.AddCommand(edit)
	TodoCommand.AddCommand(do)
	TodoCommand.AddCommand(editDone)
	TodoCommand.AddCommand(editArchive)
	TodoCommand.AddCommand(deleteTodo)
	TodoCommand.AddCommand(random)
	TodoCommand.AddCommand(priUp)
	TodoCommand.AddCommand(priDown)
	TodoCommand.AddCommand(priority)
	TodoCommand.AddCommand(replace)
	TodoCommand.AddCommand(context)
	TodoCommand.AddCommand(todoStatus)
	TodoCommand.AddCommand(move)
	TodoCommand.AddCommand(nest)
	TodoCommand.AddCommand(unnest)
	TodoCommand.AddCommand(search)

	RootCmd.AddCommand(TodoCommand)
}
