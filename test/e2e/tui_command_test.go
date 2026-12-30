//go:build !windows

package e2e

import "testing"

// Go to a folded task by number. Opening it for editing shows which
// task the next key acts on, without changing the file.
func TestTUI_CommandInATerminal(t *testing.T) {
	e := newEnv(t)
	e.writeConfig("check_for_updates: false\n")
	const tasks = "Plan id:1\nWrite p:1\nOther\n"
	e.writeData("todo.txt", tasks)
	term := e.startInPty("interactive")

	term.waitFor(altScreenOn)
	term.waitFor("Other")
	term.send(" ")
	term.waitFor("(1 folded)")
	term.send(":1\r")
	term.waitFor("Write")
	term.send("e")
	term.waitFor("Edit task 1 > ")
	term.send("\x1b")
	term.waitFor("command mode")
	term.send("q")
	term.exit()

	assertEqual(t, "todo.txt", e.readData("todo.txt"), tasks)
}
