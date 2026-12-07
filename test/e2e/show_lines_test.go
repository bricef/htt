package e2e

import (
	"strings"
	"testing"
)

// Piped, as a script or an agent reads it, htt todo show prints each
// task as its number, a space, two spaces a level for a subtask, and
// then exactly the task's line as the file has it: the line to give
// --expect. --flat leaves the indent out. No --no-color: piped output
// has no colour anyway. A % in a line printed mangled (50%!o(MISSING)f)
// unless --no-color was given.
func TestShow_PipedPrintsEachTaskAsItsLine(t *testing.T) {
	e := newEnv(t)
	lines := []string{
		"(A) 2026-12-01 raise the budget by 50% of last year id:1",
		"2026-12-01 call 100%sure about %d and %s p:1 @phone",
		"2026-12-01 dates  and  double spaces due:2026-12-24",
		"x 2026-12-02 2026-12-01 done but still here",
	}
	e.writeData("todo.txt", strings.Join(lines, "\n")+"\n")

	tree := e.runPiped("todo", "show")
	assertEqual(t, "show", tree.stdout,
		"\n  0 "+lines[0]+"\n  1   "+lines[1]+"\n  2 "+lines[2]+"\n  3 "+lines[3]+"\n\n(todo): 4 tasks\n")
	flat := e.runPiped("todo", "show", "--flat")
	assertEqual(t, "show --flat", flat.stdout,
		"\n  0 "+lines[0]+"\n  1 "+lines[1]+"\n  2 "+lines[2]+"\n  3 "+lines[3]+"\n\n(todo): 4 tasks\n")
	view := e.runPiped("todo", "show", "--filter", "has-tag:phone")
	assertEqual(t, "show --filter", view.stdout, "\n  1 "+lines[1]+"\n\n(todo): 1 of 4 tasks shown.\n")
}
