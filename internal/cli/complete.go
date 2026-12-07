package cli

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/bricef/htt/internal/domain"
	"github.com/spf13/cobra"
)

// leaveSubtasks and withSubtasks answer the question about a task's
// open subtasks: do's flags, and move's for a move into done, which is
// do. Only one command runs at a time, so they share them;
// resetReplFlags clears them.
var leaveSubtasks, withSubtasks bool

var do = &cobra.Command{
	Use:     "do <item index>",
	Short:   "Complete a task",
	Aliases: []string{"x"},
	Long: `Complete a task: it moves to the done file, marked done today.

A task with open subtasks asks first, on the terminal:

  Task 3 has 2 open subtasks.
  [x] Mark it done, and leave the subtasks as they are.
  [A] Mark the subtasks done too.
  Anything else cancels.

Answer with x or A, exactly as written (case matters: x is lower case,
A a capital), then Enter.
x completes the task alone: its subtasks stay open, still naming it
with p:. A completes it and every open task below it, at any depth.
Anything else, or the end of the input, changes nothing.

The answer is about the task and the subtasks the question counted.
If, while it waited, another htt moved the task (adding or removing a
task above it), the answer finds it by its text; if the task changed
or went, or its open subtasks changed, nothing is completed.

Without a terminal to ask on (a script, piped input), give the answer
as a flag: --leave-subtasks (as x) or --with-subtasks (as A). Without
one, the task isn't completed, and htt says why.

htt todo move N done does the same with an open task.`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		if err := subtaskFlags(); err != nil {
			return err
		}
		ctx, err := todoContext()
		if err != nil {
			return err
		}
		return completeTask(ctx, args[0], false)
	},
}

// subtaskFlags refuses --leave-subtasks with --with-subtasks.
func subtaskFlags() error {
	if leaveSubtasks && withSubtasks {
		return errors.New("--leave-subtasks and --with-subtasks exclude each other: give one")
	}
	return nil
}

// completeTask completes the task of ctx numbered n (the one --expect
// names, when it's given), and says so: `htt todo do`, and, intoDone,
// `htt todo move N done`. Open subtasks take the answer --leave-subtasks
// or --with-subtasks gives, or else the one asked for on the terminal
// (completeAsked); without a terminal, nothing is completed.
//
// Into done, a task already completed isn't completed again: it goes as
// it is (domain.Context.IntoDone), without the question, and htt says
// it moved; --with-subtasks completes its open subtasks too.
func completeTask(ctx *domain.Context, n string, intoDone bool) error {
	ref := taskRef(n)
	choice := domain.SubtasksAsk
	switch {
	case leaveSubtasks:
		choice = domain.SubtasksLeave
	case withSubtasks:
		choice = domain.SubtasksComplete
	default:
		n, err := ctx.Resolve(ref)
		if err != nil {
			return fmt.Errorf("complete task: %w", err)
		}
		if intoDone && completedTask(ctx, n) {
			break // it goes as it is: nothing to ask
		}
		open, err := ctx.OpenSubtasks(n)
		if err != nil {
			return fmt.Errorf("complete task: %w", err)
		}
		if len(open) > 0 {
			return completeAsked(ctx, n, open)
		}
	}
	var moved *domain.Task
	var done []*domain.Task
	err := ctx.OnTask(ref, func(c *domain.Context, n string) error {
		var err error
		if intoDone {
			moved, done, err = c.IntoDone(n, choice)
		} else {
			done, err = c.Complete(n, choice)
		}
		return err
	})
	if err != nil {
		return fmt.Errorf("complete task: %w", err)
	}
	if moved != nil { // as move says it
		from, to := &domain.Context{Name: ctx.Name}, &domain.Context{Name: domain.DoneContextName}
		fmt.Printf("Moved %v from %v to %v.\n", moved.ConsoleString(), from.ConsoleString(), to.ConsoleString())
	}
	printCompleted(done)
	return nil
}

// completedTask reports whether task n of ctx, as the command read it,
// is completed already.
func completedTask(ctx *domain.Context, n string) bool {
	t, err := ctx.GetTaskByStrId(n)
	return err == nil && t.Completed
}

// completeAsked asks what to do with the open subtasks of task n of
// ctx, and completes it as answered. While the question waits, another
// htt can add or remove tasks above it, or change its subtasks, so the
// answer follows the task by its line, as the command read it, and is
// about the subtasks it counted (domain.Context.CompleteFound): when
// either changed meanwhile, nothing is completed.
func completeAsked(ctx *domain.Context, n string, open []*domain.Task) error {
	task, err := ctx.GetTaskByStrId(n)
	if err != nil {
		return fmt.Errorf("complete task: %w", err)
	}
	index, raw, asked := task.Line, task.Raw, make([]string, len(open))
	for i, t := range open {
		asked[i] = t.Raw
	}
	answer, err := askAboutSubtasks(n, len(open))
	if err != nil {
		return err
	}
	if answer == domain.SubtasksAsk {
		fmt.Println("Cancelled: nothing changed.")
		return nil
	}
	done, err := ctx.CompleteFound(index, raw, asked, answer)
	switch {
	case errors.Is(err, domain.ErrTaskChanged):
		return fmt.Errorf("task %d changed or went while you were answering, so nothing was completed", index)
	case errors.Is(err, domain.ErrSubtasksChanged):
		return fmt.Errorf("task %d's open subtasks changed while you were answering, so nothing was completed", index)
	case err != nil:
		return fmt.Errorf("complete task: %w", err)
	}
	printCompleted(done)
	return nil
}

func printCompleted(done []*domain.Task) {
	for _, t := range done {
		fmt.Printf("Completed: %s\n", t.ConsoleString())
	}
}

func init() {
	do.Flags().BoolVar(&leaveSubtasks, "leave-subtasks", false,
		"If the task has open subtasks, complete it alone, leaving them open (the prompt's x)")
	do.Flags().BoolVar(&withSubtasks, "with-subtasks", false,
		"If the task has open subtasks, complete them too, at any depth (the prompt's A)")
	move.Flags().BoolVar(&leaveSubtasks, "leave-subtasks", false,
		"Moving it to done: if the task has open subtasks, complete it alone, leaving them open (do's x)")
	move.Flags().BoolVar(&withSubtasks, "with-subtasks", false,
		"Moving it to done: if the task has open subtasks, complete them too, at any depth (do's A)")
}

// askAboutSubtasks asks, on the terminal, what to do with task n's open
// subtasks, and returns the answer: SubtasksLeave for x, SubtasksComplete
// for A, SubtasksAsk (cancel) for anything else or the end of the input.
// Without a terminal (stdin and stdout both one) it asks nothing and
// fails, naming the flags that answer it.
//
// The question runs through runOnTerminal, as the TUI does: in the REPL
// that closes readline while the answer is read, so it can't take the
// answer for a command line.
func askAboutSubtasks(n string, open int) (domain.Subtasks, error) {
	if !onTerminal() {
		return domain.SubtasksAsk, fmt.Errorf("task %s has %s, and there's no terminal to ask on: "+
			"give --leave-subtasks to complete it alone, or --with-subtasks to complete them too", n, openSubtasks(open))
	}
	var answer string
	err := runOnTerminal(func() error {
		fmt.Print(strings.Join(domain.SubtasksQuestion(n, open), "\n") + "\n")
		line, err := readAnswer(os.Stdin)
		if err == nil {
			answer = line
		}
		return nil // the end of the input, or a failure to read it, cancels
	})
	if err != nil {
		return domain.SubtasksAsk, err
	}
	switch answer {
	case "x":
		return domain.SubtasksLeave, nil
	case "A":
		return domain.SubtasksComplete, nil
	}
	return domain.SubtasksAsk, nil
}

// openSubtasks says how many open subtasks there are: "1 open subtask",
// "2 open subtasks".
func openSubtasks(n int) string {
	if n == 1 {
		return "1 open subtask"
	}
	return fmt.Sprintf("%d open subtasks", n)
}

// readAnswer reads one line from r, a byte at a time so nothing after it
// is taken from whatever reads next, and returns it without its line
// ending (\n or \r\n). The end of the input before a line ends is
// io.EOF.
func readAnswer(r io.Reader) (string, error) {
	var line []byte
	b := make([]byte, 1)
	for {
		n, err := r.Read(b)
		if n == 1 {
			if b[0] == '\n' {
				return strings.TrimSuffix(string(line), "\r"), nil
			}
			line = append(line, b[0])
			continue
		}
		if err != nil {
			return "", err
		}
	}
}
