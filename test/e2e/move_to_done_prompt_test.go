//go:build !windows

package e2e

import "testing"

// On a terminal, `htt todo move N done` asks about the task's open
// subtasks as `htt todo do N` does, and does with the answer what do
// does: in two data directories seeded alike, the same keys leave the
// same files, and htt writes the same thing on the terminal.
func TestMoveToDone_AsksOnATerminalAsDoDoes(t *testing.T) {
	d := today()
	cases := []struct{ keys, last string }{ // the keys, and the last thing htt writes
		{"x\r", "Completed: x (A) " + d + " Plan the launch +work id:1 context:todo\r\n"},
		{"A\r", "Completed: x " + d + " Call three venues p:2 context:todo\r\n"},
		{"nope\r", "Cancelled: nothing changed.\r\n"},
		{"\x04", "Cancelled: nothing changed.\r\n"},
	}
	for _, c := range cases {
		t.Run(c.keys, func(t *testing.T) {
			did, moved := newEnv(t), newEnv(t)
			var out [2]string
			for i, run := range []struct {
				e    *env
				args []string
			}{{did, []string{"todo", "do", "0"}}, {moved, []string{"todo", "move", "0", "done"}}} {
				run.e.writeConfig("check_for_updates: false\n")
				run.e.writeData("todo.txt", launchTodo)
				term := run.e.startInPty(run.args...)
				term.waitFor(subtasksQuestion)
				term.send(c.keys)
				term.waitFor(c.last)
				term.exit()
				out[i] = term.output()
			}
			assertEqual(t, "on the terminal, do vs move", out[1], out[0])
			if got, want := moved.dataState(), did.dataState(); got != want {
				t.Errorf("the data directory after move:\n%s\nafter do:\n%s", got, want)
			}
		})
	}
}
