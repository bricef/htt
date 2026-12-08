package e2e

import (
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// --expect LINE (docs/plans/complete/2026-12-07-agent-friendly-cli.md):
// a command that acts on task N acts only on the task whose line is
// LINE, task N if it still is, or else the one task with that line, and
// otherwise refuses, changing nothing. So a batch of changes planned
// from one listing hits the tasks it listed, whatever the commands
// before it did to the numbers.

// expectTodo is a list in which every command below has its task:
// charlie with a priority, delta with a subtask, echo. It's in priority
// order, so its numbers are its lines'.
const expectTodo = "(A) alpha\n(B) bravo\n(C) charlie\ndelta id:1\necho p:1\n"

// TestExpect_EveryCommandFollowsItsTask: another htt completes alpha
// first, so every task below it moves up one. Each command, given the
// number the listing before that showed and the line, acts on its task
// where it is now; by the number alone, it would act on the task below.
func TestExpect_EveryCommandFollowsItsTask(t *testing.T) {
	d := today()
	for _, tc := range []struct {
		args []string
		todo string            // todo.txt afterwards
		also map[string]string // another file afterwards: what it holds
	}{
		{[]string{"todo", "do", "2", "--expect", "(C) charlie"}, "(B) bravo\ndelta id:1\necho p:1\n",
			map[string]string{"done.txt": "charlie context:todo"}},
		{[]string{"todo", "x", "--expect=(C) charlie", "2"}, "(B) bravo\ndelta id:1\necho p:1\n",
			map[string]string{"done.txt": "charlie context:todo"}},
		{[]string{"todo", "delete", "2", "--expect", "(C) charlie"}, "(B) bravo\ndelta id:1\necho p:1\n",
			map[string]string{"archive.txt": "(C) charlie archived-from:todo"}},
		{[]string{"todo", "priority", "2", "A", "--expect", "(C) charlie"}, "(A) charlie\n(B) bravo\ndelta id:1\necho p:1\n", nil},
		{[]string{"todo", "up", "2", "--expect", "(C) charlie"}, "(B) bravo\n(B) charlie\ndelta id:1\necho p:1\n", nil},
		{[]string{"todo", "+", "2", "--expect", "(C) charlie"}, "(B) bravo\n(B) charlie\ndelta id:1\necho p:1\n", nil},
		{[]string{"todo", "down", "2", "--expect", "(C) charlie"}, "(B) bravo\ncharlie\ndelta id:1\necho p:1\n", nil},
		{[]string{"todo", "-", "2", "--expect", "(C) charlie"}, "(B) bravo\ncharlie\ndelta id:1\necho p:1\n", nil},
		{[]string{"todo", "replace", "2", "--expect", "(C) charlie", "charlie", "replaced"}, "(B) bravo\ncharlie replaced\ndelta id:1\necho p:1\n", nil},
		{[]string{"todo", "move", "2", "work", "--expect", "(C) charlie"}, "(B) bravo\ndelta id:1\necho p:1\n",
			map[string]string{"work.txt": "(C) charlie\n"}},
		{[]string{"todo", "nest", "2", "1", "--expect", "(C) charlie", "--expect-parent", "(B) bravo"}, "(B) bravo id:2\n(C) charlie p:2\ndelta id:1\necho p:1\n", nil},
		{[]string{"todo", "unnest", "4", "--expect", "echo p:1"}, "(B) bravo\n(C) charlie\ndelta id:1\necho\n", nil},
		{[]string{"todo", "add", "--under", "3", "--expect-parent", "delta id:1", "foxtrot"}, "(B) bravo\n(C) charlie\ndelta id:1\necho p:1\n" + d + " foxtrot p:1\n", nil},
		{[]string{"workon", "2", "--expect", "(C) charlie"}, "(B) bravo\n(C) charlie\ndelta id:1\necho p:1\n",
			map[string]string{filepath.Join("timelogs", d+".log"): "(C) charlie ts:"}},
	} {
		t.Run(strings.Join(tc.args, " "), func(t *testing.T) {
			e := newEnv(t)
			e.writeData("todo.txt", expectTodo)
			e.mustRun("todo", "do", "0") // another htt: every task below alpha moves up
			e.mustRun(tc.args...)
			assertEqual(t, "todo.txt", e.readData("todo.txt"), tc.todo)
			for file, want := range tc.also {
				assertContains(t, file, e.readData(file), want)
			}
		})
	}
}

// edit takes --expect too: it opens the task found, and saves the edit
// over it, as ever.
func TestExpect_EditOpensTheTaskFound(t *testing.T) {
	skipOnWindowsForShellEditor(t)
	e := newEnv(t)
	e.writeData("todo.txt", expectTodo)
	script := filepath.Join(e.home, "editor.sh")
	if err := os.WriteFile(script, []byte("#!/bin/sh\necho 'charlie EDITED' > \"$1\"\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	e.extraEnv = []string{"EDITOR=" + script, "VISUAL=", "TMPDIR=" + t.TempDir()}
	e.mustRun("todo", "do", "0")
	r := e.mustRun("todo", "edit", "2", "--expect", "(C) charlie")
	assertEqual(t, "todo.txt", e.readData("todo.txt"), "(B) bravo\ncharlie EDITED\ndelta id:1\necho p:1\n")
	assertContains(t, "stdout", r.stdout, "Before: (C) charlie\n")
}

// The brief's case: an agent lists the context once, and plans a batch
// from that listing: complete one task, raise another's priority (which
// re-sorts it to the top), delete a third, each by the number the
// listing showed and the line it showed, in that order. Each change
// lands on the task it meant. The same batch by numbers alone hits
// other tasks.
func TestExpect_ABatchPlannedFromOneListing(t *testing.T) {
	const work = "(B) 2026-12-01 write the quarterly report +work\n" +
		"2026-12-01 buy milk @shop\n" +
		"2026-12-02 call the bank about the mortgage\n" +
		"2026-12-02 book the dentist @phone due:2026-12-20\n" +
		"2026-12-03 renew the passport\n" +
		"2026-12-03 pay the gas bill due:2026-12-15\n" +
		"2026-12-04 water the plants\n"
	planned := func(e *env) map[int]string {
		t.Helper()
		listing := e.runPiped("todo", "show", "--flat").stdout
		lines := map[int]string{}
		for _, m := range regexp.MustCompile(`(?m)^ *(\d+) (.+)$`).FindAllStringSubmatch(listing, -1) {
			n, err := strconv.Atoi(m[1])
			if err != nil {
				t.Fatal(err)
			}
			lines[n] = m[2]
		}
		return lines
	}

	e := newEnv(t)
	e.writeData("todo.txt", work)
	lines := planned(e)
	e.mustRun("todo", "do", "1", "--expect", lines[1])                                     // buy milk
	e.mustRun("todo", "priority", "4", "A", "--expect", lines[4])                          // renew the passport: to the top
	e.mustRun("todo", "delete", "5", "--expect", lines[5])                                 // pay the gas bill
	e.mustRun("todo", "nest", "6", "2", "--expect", lines[6], "--expect-parent", lines[2]) // the plants, under the bank
	assertEqual(t, "todo.txt", e.readData("todo.txt"),
		"(A) 2026-12-03 renew the passport\n"+
			"(B) 2026-12-01 write the quarterly report +work\n"+
			"2026-12-02 call the bank about the mortgage id:1\n"+
			"2026-12-04 water the plants p:1\n"+
			"2026-12-02 book the dentist @phone due:2026-12-20\n")
	assertContains(t, "done.txt", e.readData("done.txt"), "buy milk @shop context:todo")
	assertContains(t, "archive.txt", e.readData("archive.txt"), "pay the gas bill due:2026-12-15 archived-from:todo")

	// By numbers alone, the same batch completes the right task, then
	// raises the gas bill's priority and deletes the plants; the nest
	// finds no task 6.
	e = newEnv(t)
	e.writeData("todo.txt", work)
	e.mustRun("todo", "do", "1")
	e.mustRun("todo", "priority", "4", "A")
	e.mustRun("todo", "delete", "5")
	if r := e.run("todo", "nest", "6", "2"); r.exitCode == 0 {
		t.Errorf("nest 6 2 by number alone: exit 0, want a failure")
	}
	assertEqual(t, "todo.txt by numbers alone", e.readData("todo.txt"),
		"(A) 2026-12-03 pay the gas bill due:2026-12-15\n"+
			"(B) 2026-12-01 write the quarterly report +work\n"+
			"2026-12-02 call the bank about the mortgage\n"+
			"2026-12-02 book the dentist @phone due:2026-12-20\n"+
			"2026-12-03 renew the passport\n")
}

// dataFiles snapshots the data directory: each file's path and what it
// holds, but htt's lock, which any change takes.
func (e *env) dataFiles() map[string]string {
	e.t.Helper()
	files := map[string]string{}
	err := filepath.WalkDir(e.dataDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || d.Name() == ".htt.lock" {
			return err
		}
		b, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(e.dataDir, path)
		files[rel] = string(b)
		return nil
	})
	if err != nil {
		e.t.Fatal(err)
	}
	return files
}

// A task that isn't there as expected (changed, gone, or its line on
// two tasks, neither at its number) is refused: a non-zero exit, a
// message saying which and why, and nothing changed.
func TestExpect_RefusesATaskNotThereAsExpected(t *testing.T) {
	const todo = "alpha\nbravo\ncharlie\nbravo\ndelta id:1\necho p:1\n"
	for _, tc := range []struct {
		args []string
		says string
	}{
		{[]string{"todo", "do", "2", "--expect", "charlie, as it was"},
			`task 2 isn't "charlie, as it was", and no task in todo has that line: it changed or went; nothing was changed`},
		{[]string{"todo", "delete", "0", "--expect", "bravo"},
			`task 0 isn't "bravo", and 2 tasks in todo have that line, so htt can't tell which one is meant; nothing was changed`},
		{[]string{"todo", "priority", "2", "A", "--expect", "gone"}, "no task in todo has that line"},
		{[]string{"todo", "up", "2", "--expect", "gone"}, "no task in todo has that line"},
		{[]string{"todo", "-", "2", "--expect", "gone"}, "no task in todo has that line"},
		{[]string{"todo", "replace", "2", "--expect", "gone", "new", "text"}, "no task in todo has that line"},
		{[]string{"todo", "move", "2", "work", "--expect", "gone"}, "no task in todo has that line"},
		{[]string{"todo", "unnest", "5", "--expect", "gone"}, "no task in todo has that line"},
		{[]string{"todo", "edit", "2", "--expect", "gone"}, "no task in todo has that line"},
		{[]string{"workon", "2", "--expect", "gone"}, "no task in todo has that line"},
		// The parent guards.
		{[]string{"todo", "nest", "2", "0", "--expect", "charlie", "--expect-parent", "gone"}, `task 0 isn't "gone"`},
		{[]string{"todo", "nest", "2", "0", "--expect", "gone", "--expect-parent", "alpha"}, `task 2 isn't "gone"`},
		{[]string{"todo", "add", "--under", "0", "--expect-parent", "bravo", "foxtrot"}, "2 tasks in todo have that line"},
		{[]string{"todo", "add", "--under", "1", "--expect-parent", "gone", "foxtrot"}, `task 1 isn't "gone"`},
		{[]string{"todo", "add", "--expect-parent", "alpha", "foxtrot"}, "--expect-parent needs --under"},
		// Both lines find one task: say that, not "below itself".
		{[]string{"todo", "nest", "2", "0", "--expect", "charlie", "--expect-parent", "charlie"},
			"--expect and --expect-parent both found task 2: give each task's own line"},
		// A number that isn't one, without --expect: a plain message, no
		// formatting debris.
		{[]string{"todo", "delete", "abc"}, `"abc" isn't a task number`},
		// A line is the task's whole line, as written: not a part of it,
		// nor another case.
		{[]string{"todo", "do", "2", "--expect", "charl"}, "no task in todo has that line"},
		{[]string{"todo", "do", "2", "--expect", "Charlie"}, "no task in todo has that line"},
		{[]string{"todo", "do", "2", "--expect", ""}, "not empty"},
		{[]string{"todo", "do", "2", "--expect", "   "}, "not empty"},
	} {
		t.Run(strings.Join(tc.args, " "), func(t *testing.T) {
			e := newEnv(t)
			e.writeData("todo.txt", todo)
			before := e.dataFiles()
			r := e.run(tc.args...)
			if r.exitCode == 0 {
				t.Errorf("exit 0, want a refusal\nstdout:\n%s", r.stdout)
			}
			assertContains(t, "stderr", r.stderr, tc.says)
			if after := e.dataFiles(); !maps.Equal(after, before) {
				t.Errorf("the data directory changed:\n got: %q\nwant: %q", after, before)
			}
		})
	}
}

// A line on two tasks, one of them at the number given, is that one.
// Spaces around the line given don't count.
func TestExpect_ADuplicateAtItsNumberIsThatTask(t *testing.T) {
	e := newEnv(t)
	e.writeData("todo.txt", "alpha\nbravo\ncharlie\nbravo\n")
	e.mustRun("todo", "priority", "3", "A", "--expect", "  bravo  ")
	assertEqual(t, "todo.txt", e.readData("todo.txt"), "(A) bravo\nalpha\nbravo\ncharlie\n")
}
