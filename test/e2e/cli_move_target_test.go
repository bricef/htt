package e2e

import (
	"slices"
	"strings"
	"testing"
)

// `htt todo move` and `add-to` name the context they write to as the
// TUI's m and c do (domain.ContextTarget): a context there in another
// case, or with spaces around it, is that context; a new name is stored
// as `htt todo context` stores it; a name with no letter or digit is
// refused; the current context, in any spelling, is refused for a move.

func TestTodoMove_NamesItsTargetAsTheTUIDoes(t *testing.T) {
	e := newEnv(t)
	e.writeData("todo.txt", "Plan id:1\nWrite p:1\nOther\nLast\n")
	e.writeData("work.txt", "in work\n")

	r := e.mustRun("todo", "move", "0", "Work")
	assertEqual(t, "move 0 Work: stdout", r.stdout,
		"Moved Plan id:1 from todo to work.\nMoved Write p:1 from todo to work.\n")
	assertEqual(t, "work.txt", e.readData("work.txt"), "in work\nPlan id:1\nWrite p:1\n")
	// The directory's own names, not os.Stat: on a case-insensitive file
	// system (Windows, macOS) Work.txt would find work.txt.
	if got := e.dataFilesNamed("work.txt"); !slices.Equal(got, []string{"work.txt"}) {
		t.Errorf("files named work.txt in any case: %q, want just work.txt", got)
	}

	r = e.mustRun("todo", "mv", "0", " garden plot ")
	assertEqual(t, "mv 0 ' garden plot ': stdout", r.stdout, "Moved Other from todo to garden_plot.\n")
	assertEqual(t, "garden_plot.txt", e.readData("garden_plot.txt"), "Other\n")

	for _, name := range []string{"!!!", "TODO", " Todo "} {
		r = e.run("todo", "move", "0", name)
		want := "current context"
		if name == "!!!" {
			want = "no letter or digit"
		}
		if r.exitCode == 0 || !strings.Contains(r.stderr, want) {
			t.Errorf("move 0 %q: exit %d, stderr %q; want a refusal saying %q", name, r.exitCode, r.stderr, want)
		}
	}
	assertEqual(t, "todo.txt", e.readData("todo.txt"), "Last\n")
	if got := e.dataFilesNamed("___.txt"); len(got) != 0 {
		t.Errorf("a refused name made %q", got)
	}
	if got := e.dataFilesNamed("todo.txt"); !slices.Equal(got, []string{"todo.txt"}) {
		t.Errorf("files named todo.txt in any case: %q", got)
	}
}

func TestTodoAddTo_NamesItsContextAsTheTUIDoes(t *testing.T) {
	e := newEnv(t)
	e.writeData("work.txt", "in work\n")

	r := e.mustRun("todo", "add-to", "Work", "ship it")
	assertEqual(t, "add-to Work: stdout", r.stdout, "Added: "+today()+" ship it to work\n")
	r = e.mustRun("todo", "add-to", " WORK ", "--under", "0", "test it")
	assertEqual(t, "add-to ' WORK ' --under 0: stdout", r.stdout,
		"Added: "+today()+" test it p:1 to work\nUnder: in work id:1\n")
	assertEqual(t, "work.txt", e.readData("work.txt"),
		"in work id:1\n"+today()+" test it p:1\n"+today()+" ship it\n")
	if got := e.dataFilesNamed("work.txt"); !slices.Equal(got, []string{"work.txt"}) {
		t.Errorf("files named work.txt in any case: %q, want just work.txt", got)
	}

	r = e.mustRun("todo", "add-to", "garden plot", "dig")
	assertEqual(t, "add-to 'garden plot': stdout", r.stdout, "Added: "+today()+" dig to garden_plot\n")
	assertEqual(t, "garden_plot.txt", e.readData("garden_plot.txt"), today()+" dig\n")

	r = e.run("todo", "add-to", "!!!", "lost")
	if r.exitCode == 0 || !strings.Contains(r.stderr, "no letter or digit") {
		t.Errorf("add-to !!!: exit %d, stderr %q; want a refusal saying why", r.exitCode, r.stderr)
	}
	if got := e.dataFilesNamed("___.txt"); len(got) != 0 {
		t.Errorf("a refused name made %q", got)
	}
}
