//go:build !windows

package e2e

import "testing"

// TestTUI_NewContextInATerminal runs `htt interactive` in a
// pseudo-terminal and makes a context there: c, a name, Enter, then q.
// The context's file is there, empty, the TUI left it the current
// context, and the CLI works in it.
func TestTUI_NewContextInATerminal(t *testing.T) {
	e := newEnv(t)
	e.writeConfig("check_for_updates: false\n")
	e.writeData("todo.txt", "groceries\n")
	term := e.startInPty("interactive")

	term.waitFor(altScreenOn)
	term.waitFor("groceries")
	term.send("c")
	term.waitFor("New context > ")
	term.send("weekend hacks!")
	term.waitFor("weekend_hacks_") // the preview: will be weekend_hacks_
	term.send("\r")
	term.waitFor("Created context weekend_hacks_.")
	term.send("q")
	term.exit()

	if !e.dataExists("weekend_hacks_.txt") {
		t.Fatal("weekend_hacks_.txt wasn't made")
	}
	assertEqual(t, "weekend_hacks_.txt", e.readData("weekend_hacks_.txt"), "")
	assertEqual(t, "current-context", e.readData("current-context"), "weekend_hacks_")

	show := e.mustRun("todo", "show")
	assertContains(t, "todo show", show.stdout, "(weekend_hacks_): Context is empty.")
	e.mustRun("todo", "add", "plan the shed")
	assertEqual(t, "weekend_hacks_.txt", e.readData("weekend_hacks_.txt"), today()+" plan the shed\n")
	assertContains(t, "todo status", e.mustRun("todo", "status").stdout, "Available Contexts: todo weekend_hacks_")
}
