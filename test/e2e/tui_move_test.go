//go:build !windows

package e2e

import (
	"slices"
	"testing"
)

// TestTUI_MoveInATerminal runs `htt interactive` in a pseudo-terminal
// and moves a task there: m, part of a context's name, Tab, Enter, then
// q. The task and its subtask are in that context's file, under the
// name it's stored by, and the TUI left the current context as it was.
func TestTUI_MoveInATerminal(t *testing.T) {
	e := newEnv(t)
	e.writeConfig("check_for_updates: false\n")
	e.writeData("todo.txt", "Plan id:1\nWrite p:1\nOther\n")
	e.writeData("work.txt", "in work\n")
	term := e.startInPty("interactive")

	term.waitFor(altScreenOn)
	term.waitFor("Other")
	term.send("m")
	term.waitFor("Move to > ")
	term.send("Wo")
	term.waitFor("new context ") // Wo: the label is styled apart from the name
	term.send("\t")
	term.waitFor("will be ") // work
	term.send("\r")
	term.waitFor(`Moved "Plan" and 1 subtask to work.`)
	term.send("q")
	term.exit()

	assertEqual(t, "todo.txt", e.readData("todo.txt"), "Other\n")
	assertEqual(t, "work.txt", e.readData("work.txt"), "in work\nPlan id:1\nWrite p:1\n")
	// The directory's own names: on macOS, Work.txt would find work.txt.
	if got := e.dataFilesNamed("work.txt"); !slices.Equal(got, []string{"work.txt"}) {
		t.Errorf("files named work.txt in any case: %q", got)
	}
	assertContains(t, "todo show", e.mustRun("todo", "show").stdout, "(todo): 1 tasks")
}
