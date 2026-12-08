package e2e

import (
	"fmt"
	"strings"
	"testing"
)

// Every list in priority order (docs/design/subtasks.md, "Order in the
// file"; docs/plans/complete/2026-12-08-priority-order.md): at every
// level, the top level as every parent's subtasks, (A) first, then (B)
// and on, then tasks without a priority, tasks of the same priority in
// the order they came; each subtree right below its parent. Every
// listing and every task number follows it, and htt writes the file so.

// Brice's case: four adds, the (A) task last, list it first at once,
// and the file is written in that order. A priority change then moves
// only the task changed: the (A) task already there stays first.
func TestPriorityOrder_AddsListTheHighestFirst(t *testing.T) {
	e := newEnv(t)
	d := today()
	for _, text := range []string{"(C) write the report", "call the bank", "(A) pay the rent", "(C) book the dentist"} {
		e.mustRun("todo", "add", text)
	}
	assertEqual(t, "show", e.mustRun("todo", "show").stdout, "\n"+
		"  0 (A) "+d+" pay the rent\n"+
		"  1 (C) "+d+" write the report\n"+
		"  2 (C) "+d+" book the dentist\n"+
		"  3 "+d+" call the bank\n"+
		"\n(todo): 4 tasks\n")
	assertEqual(t, "todo.txt", e.readData("todo.txt"),
		"(A) "+d+" pay the rent\n"+
			"(C) "+d+" write the report\n"+
			"(C) "+d+" book the dentist\n"+
			d+" call the bank\n")

	e.mustRun("todo", "priority", "3", "A")
	assertEqual(t, "todo.txt after priority 3 A", e.readData("todo.txt"),
		"(A) "+d+" pay the rent\n"+
			"(A) "+d+" call the bank\n"+
			"(C) "+d+" write the report\n"+
			"(C) "+d+" book the dentist\n")
}

// A file an editor or another tool left out of order: every listing
// shows it in priority order, numbered so, without writing it; the
// numbers name the tasks shown; the next write puts the file in order.
func TestPriorityOrder_AnOutsideEditShowsInOrder(t *testing.T) {
	e := newEnv(t)
	const edited = "call the bank\n" +
		"(C) write the report\n" +
		"x 2026-01-03 2026-01-01 done by hand\n" +
		"(A) pay the rent id:1\n" +
		"transfer the money p:1\n" +
		"x (B) 2026-01-03 done by hand, a (B)\n"
	e.writeData("todo.txt", edited)

	tree := "\n" +
		"  0 (A) pay the rent id:1\n" +
		"  1   transfer the money p:1\n" +
		"  2 x (B) 2026-01-03 done by hand, a (B)\n" +
		"  3 (C) write the report\n" +
		"  4 call the bank\n" +
		"  5 x 2026-01-03 2026-01-01 done by hand\n" +
		"\n(todo): 6 tasks\n"
	flat := strings.Replace(tree, "  1   transfer", "  1 transfer", 1)
	assertEqual(t, "show", e.mustRun("todo", "show").stdout, tree)
	assertEqual(t, "show --flat", e.mustRun("todo", "show", "--flat").stdout, flat)
	assertContains(t, "status", e.mustRun("todo", "status").stdout, tree)
	assertEqual(t, "search", e.mustRun("todo", "search", "the").stdout, "\n"+
		"  0 (A) pay the rent id:1\n"+
		"  1 transfer the money p:1\n"+
		"  3 (C) write the report\n"+
		"  4 call the bank\n"+
		"\n(todo): 4 out of 6 tasks matched query.\n")
	assertContains(t, "repl", e.mustRunWithInput("show\nq\n", "repl").stdout, tree)
	assertEqual(t, "todo.txt, only read", e.readData("todo.txt"), edited)

	// Task 4 is the one shown as 4.
	r := e.mustRun("todo", "do", "4")
	assertContains(t, "do 4", r.stdout, "call the bank")
	assertEqual(t, "todo.txt, written", e.readData("todo.txt"),
		"(A) pay the rent id:1\n"+
			"transfer the money p:1\n"+
			"x (B) 2026-01-03 done by hand, a (B)\n"+
			"(C) write the report\n"+
			"x 2026-01-03 2026-01-01 done by hand\n")
}

// Tasks of the same priority keep the order they came in, at the top
// level and among a parent's subtasks: more than twelve of them, past
// the length up to which Go's unstable sort is an insertion sort.
func TestPriorityOrder_EqualPrioritiesKeepTheirOrder(t *testing.T) {
	e := newEnv(t)
	var file, top, subs []string
	for i := range 20 {
		p := []string{"(A) ", "(B) ", ""}[i%3]
		file = append(file, fmt.Sprintf("%stask %02d", p, i))
	}
	file = append(file, "parent id:1")
	for i := range 20 {
		file = append(file, fmt.Sprintf("%ssub %02d p:1", []string{"(B) ", "(A) "}[i%2], i))
	}
	for _, p := range []string{"(A) ", "(B) ", ""} {
		for _, l := range file {
			if strings.HasPrefix(l, p) && strings.Contains(l, "task") && (p != "" || !strings.HasPrefix(l, "(")) {
				top = append(top, l)
			}
		}
		if p == "" {
			top = append(top, "parent id:1")
		}
	}
	for _, p := range []string{"(A) ", "(B) "} {
		for _, l := range file {
			if strings.HasPrefix(l, p) && strings.Contains(l, "sub") {
				subs = append(subs, l)
			}
		}
	}
	e.writeData("todo.txt", strings.Join(file, "\n")+"\n")
	want := strings.Join(append(top, subs...), "\n") + "\n"

	var listed []string
	for _, l := range strings.Split(e.mustRun("todo", "show", "--flat").stdout, "\n") {
		if _, line, ok := strings.Cut(strings.TrimLeft(l, " "), " "); ok && !strings.HasPrefix(l, "(") {
			listed = append(listed, line)
		}
	}
	assertEqual(t, "show --flat", strings.Join(listed, "\n")+"\n", want)

	e.mustRun("todo", "add", "2026-01-01 one more")
	assertEqual(t, "todo.txt", e.readData("todo.txt"), want+"2026-01-01 one more\n")
}

// priority, up and down (+ and -) still move the task they change to
// its place: after the tasks of its new priority that came before it.
func TestPriorityOrder_PriorityChangesStillReorder(t *testing.T) {
	e := newEnv(t)
	e.writeData("todo.txt", "(A) a\n(B) b\nc\nd\n")
	for _, step := range []struct {
		args []string
		want string
	}{
		{[]string{"todo", "up", "3"}, "(A) a\n(B) b\n(C) d\nc\n"},
		{[]string{"todo", "priority", "3", "A"}, "(A) a\n(A) c\n(B) b\n(C) d\n"},
		{[]string{"todo", "down", "0"}, "(A) c\n(B) a\n(B) b\n(C) d\n"},
		{[]string{"todo", "-", "3"}, "(A) c\n(B) a\n(B) b\nd\n"},
		{[]string{"todo", "+", "2"}, "(A) c\n(A) b\n(B) a\nd\n"},
	} {
		e.mustRun(step.args...)
		assertEqual(t, strings.Join(step.args, " "), e.readData("todo.txt"), step.want)
	}
}

// The done file and the archive keep the order they were written in:
// listed so, and a priority change there changes the task's line alone.
func TestPriorityOrder_TheDoneFileAndTheArchiveKeepTheirOrder(t *testing.T) {
	e := newEnv(t)
	const done = "x 2026-01-03 2026-01-01 plain context:todo\n" +
		"x (A) 2026-01-02 2026-01-01 urgent context:todo\n" +
		"x (C) 2026-01-01 2026-01-01 low context:todo\n"
	const archive = "plain archived-from:todo deleted-on:2026-01-03\n" +
		"(A) urgent archived-from:todo deleted-on:2026-01-03\n"
	e.writeData("done.txt", done)
	e.writeData("archive.txt", archive)

	assertEqual(t, "show --context done", e.mustRun("todo", "show", "--context", "done").stdout, "\n"+
		"  0 x 2026-01-03 2026-01-01 plain context:todo\n"+
		"  1 x (A) 2026-01-02 2026-01-01 urgent context:todo\n"+
		"  2 x (C) 2026-01-01 2026-01-01 low context:todo\n"+
		"\n(done): 3 tasks\n")

	e.mustRun("todo", "priority", "--context", "done", "0", "B")
	e.mustRun("todo", "down", "--context", "done", "1")
	assertEqual(t, "done.txt", e.readData("done.txt"),
		"x (B) 2026-01-03 2026-01-01 plain context:todo\n"+
			"x (B) 2026-01-02 2026-01-01 urgent context:todo\n"+
			"x (C) 2026-01-01 2026-01-01 low context:todo\n")

	e.mustRun("todo", "up", "--context", "archive", "0")
	assertEqual(t, "archive.txt", e.readData("archive.txt"),
		"(C) plain archived-from:todo deleted-on:2026-01-03\n"+
			"(A) urgent archived-from:todo deleted-on:2026-01-03\n")
}

// The agent guide (htt help agents) and the help say the lists are
// kept in priority order, and that adding a task with a priority, or
// changing one, can renumber the tasks it passes.
func TestPriorityOrder_TheGuideAndTheHelpSaySo(t *testing.T) {
	guide := strings.Join(strings.Fields(repoText(t, "docs/agents.md")), " ")
	for _, want := range []string{
		"htt keeps each list in priority order, `(A)` first, tasks without a priority last",
		"adding a task with a priority, or changing one, moves it to its place, renumbering the tasks it passes",
	} {
		if !strings.Contains(guide, want) {
			t.Errorf("the agent guide should say %q", want)
		}
	}
	e := newEnv(t)
	for _, cmd := range []string{"add", "up", "down"} {
		help := strings.Join(strings.Fields(e.mustRun("todo", cmd, "--help").stdout), " ")
		if !strings.Contains(help, "kept in priority order") || !strings.Contains(help, "numbers") {
			t.Errorf("%s's help should say the list is kept in priority order, and numbers shift:\n%s", cmd, help)
		}
	}
}
