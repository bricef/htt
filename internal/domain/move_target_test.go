package domain_test

// Naming a move's target (the TUI's m): ContextTarget's rule, and
// MoveToTarget, which applies it inside the move's transaction, so the
// context the task goes to is the one there when it moves.

import (
	"errors"
	"slices"
	"testing"

	"github.com/bricef/htt/internal/domain"
)

func TestContextTarget_HttsOwnFilesInAnyCase(t *testing.T) {
	names := []string{"Done_list", "todo", "work"}
	cases := map[string]string{ // typed → htt's own file
		"done":      "done",
		" Done ":    "done",
		"DONE":      "done",
		"archive":   "archive",
		"ARCHIVE":   "archive",
		" Archive ": "archive",
	}
	for typed, want := range cases {
		got, exists, err := domain.ContextTarget(names, typed)
		if err != nil || got != want || !exists {
			t.Errorf("ContextTarget(%q) = %q, exists %v, %v; want %s, exists", typed, got, exists, err, want)
		}
	}
}

// A task sent to done, in any case and with spaces around it, is
// completed rather than moved (MovesToDone); sent anywhere else, it
// moves.
func TestMovesToDone(t *testing.T) {
	for typed, want := range map[string]bool{
		"done": true, "Done": true, " DONE ": true, "dOnE": true,
		"archive": false, "Archive": false, "todo": false, "done list": false,
		"done_": false, "undone": false, "": false, "!!!": false,
	} {
		if got := domain.MovesToDone(typed); got != want {
			t.Errorf("MovesToDone(%q) = %v, want %v", typed, got, want)
		}
	}
}

// A context there is found whatever the case or the spaces around it,
// by its own name: itself first, else the first in another case.
func TestContextTarget_AContextThereInAnyCase(t *testing.T) {
	names := []string{"Garden", "Work_Log", "garden_plot", "my_list", "work", "work_log"}
	cases := map[string]string{ // typed → the context's name
		"work":        "work",
		"Work":        "work",
		" WORK ":      "work",
		"my list":     "my_list",
		"garden":      "Garden",
		"garden plot": "garden_plot",
		"Work_Log":    "Work_Log",
		"work_log":    "work_log",
		"WORK_LOG":    "Work_Log",
	}
	for typed, want := range cases {
		got, exists, err := domain.ContextTarget(names, typed)
		if err != nil || got != want || !exists {
			t.Errorf("ContextTarget(%q) = %q, exists %v, %v; want %s, exists", typed, got, exists, err, want)
		}
	}
}

// Any other name is a new context, named as NewContextName names it.
func TestContextTarget_ANewName(t *testing.T) {
	names := []string{"todo", "work"}
	cases := map[string]string{
		"garden":           "garden",
		"Garden Plot":      "Garden_Plot",
		" weekend hacks! ": "weekend_hacks_",
		"works":            "works",
		"work_":            "work_",
		"done list":        "done_list",
	}
	for typed, want := range cases {
		got, exists, err := domain.ContextTarget(names, typed)
		if err != nil || got != want || exists {
			t.Errorf("ContextTarget(%q) = %q, exists %v, %v; want %s, new", typed, got, exists, err, want)
		}
	}
}

// A name with no letter or digit names no new context; one older htt
// made of such a name (`htt todo move 1 '!!!'` made ___) is still found.
func TestContextTarget_RefusesANameWithNoLetterOrDigit(t *testing.T) {
	for _, typed := range []string{"", "   ", "!!!", "日本"} {
		got, _, err := domain.ContextTarget([]string{"todo"}, typed)
		if !errors.Is(err, domain.ErrInvalidContextName) {
			t.Errorf("ContextTarget(%q) = %q, %v; want ErrInvalidContextName", typed, got, err)
		}
	}
	got, exists, err := domain.ContextTarget([]string{"___", "todo"}, "!!!")
	if err != nil || got != "___" || !exists {
		t.Errorf("ContextTarget(!!!) beside ___ = %q, exists %v, %v; want ___, exists", got, exists, err)
	}
}

// Into a context there in another case: that context takes the task
// and its subtasks, and no other is made.
func TestMoveToTarget_IntoAContextThereInAnotherCase(t *testing.T) {
	repo := newRepo(t)
	seed(t, repo, "todo", "Plan id:1", "Write p:1", "Other")
	seed(t, repo, "work", "in work")

	moved, to, err := loadCtx(t, repo, "todo").MoveToTarget("0", " Work ")
	if err != nil || to != "work" {
		t.Fatalf("MoveToTarget = %q, %v; want work", to, err)
	}
	wantLines(t, "moved", rawsOfTasks(moved), "Plan id:1", "Write p:1")
	wantLines(t, "todo", rawsOf(t, repo, "todo"), "Other")
	wantLines(t, "work", rawsOf(t, repo, "work"), "in work", "Plan id:1", "Write p:1")
	if got := contextNames(t, repo); !slices.Equal(got, []string{"todo", "work"}) {
		t.Errorf("contexts = %q", got)
	}
}

// A new name makes the context, stored as NewContextName stores it.
func TestMoveToTarget_ANewNameMakesTheContext(t *testing.T) {
	repo := newRepo(t)
	seed(t, repo, "todo", "Plan", "Other")

	_, to, err := loadCtx(t, repo, "todo").MoveToTarget("1", "Garden Plot")
	if err != nil || to != "Garden_Plot" {
		t.Fatalf("MoveToTarget = %q, %v; want Garden_Plot", to, err)
	}
	wantLines(t, "Garden_Plot", rawsOf(t, repo, "Garden_Plot"), "Other")
	wantLines(t, "todo", rawsOf(t, repo, "todo"), "Plan")
}

// Into done in another case of it, the line as it is; from done back to
// the context it was completed in, by another case of that, it links up
// again: its id kept, its subtask under it.
func TestMoveToTarget_IntoDoneAndBack(t *testing.T) {
	repo := newRepo(t)
	seed(t, repo, "todo", "Write p:1", "Other")
	seed(t, repo, "done", "x 2026-01-02 Plan id:1 context:todo")

	if _, to, err := loadCtx(t, repo, "todo").MoveToTarget("1", "DONE"); err != nil || to != "done" {
		t.Fatalf("MoveToTarget(DONE) = %q, %v; want done", to, err)
	}
	wantLines(t, "done", rawsOf(t, repo, "done"), "x 2026-01-02 Plan id:1 context:todo", "Other")

	if _, to, err := loadCtx(t, repo, "done").MoveToTarget("0", "Todo"); err != nil || to != "todo" {
		t.Fatalf("MoveToTarget(Todo) = %q, %v; want todo", to, err)
	}
	wantLines(t, "todo", rawsOf(t, repo, "todo"), "x 2026-01-02 Plan id:1 context:todo", "Write p:1")
	wantLines(t, "done", rawsOf(t, repo, "done"), "Other")
	if got := contextNames(t, repo); !slices.Equal(got, []string{"done", "todo"}) {
		t.Errorf("contexts = %q", got)
	}
}

// The context the task is in, in any spelling, is refused, and nothing
// changes.
func TestMoveToTarget_RefusesTheContextItsIn(t *testing.T) {
	for _, typed := range []string{"my_list", "my list", "My_List", " MY LIST "} {
		t.Run(typed, func(t *testing.T) {
			repo := newRepo(t)
			seed(t, repo, "my_list", "Parent id:1", "Child p:1")

			_, _, err := loadCtx(t, repo, "my_list").MoveToTarget("0", typed)
			if !errors.Is(err, domain.ErrMoveToCurrent) {
				t.Fatalf("MoveToTarget(%q) = %v; want ErrMoveToCurrent", typed, err)
			}
			wantLines(t, "my_list", rawsOf(t, repo, "my_list"), "Parent id:1", "Child p:1")
			if got := contextNames(t, repo); !slices.Equal(got, []string{"my_list"}) {
				t.Errorf("contexts = %q", got)
			}
		})
	}
	t.Run("done", func(t *testing.T) {
		repo := newRepo(t)
		seed(t, repo, "done", "x 2026-01-02 Plan context:todo")
		if _, _, err := loadCtx(t, repo, "done").MoveToTarget("0", "Done"); !errors.Is(err, domain.ErrMoveToCurrent) {
			t.Fatalf("MoveToTarget(Done) from done = %v; want ErrMoveToCurrent", err)
		}
		wantLines(t, "done", rawsOf(t, repo, "done"), "x 2026-01-02 Plan context:todo")
	})
}

// A name with no letter or digit, and a task whose only text is its p:
// (which it would lose in another context), are refused, nothing
// changed. Done and the archive take such a task as it is.
func TestMoveToTarget_Refusals(t *testing.T) {
	repo := newRepo(t)
	seed(t, repo, "todo", "Parent id:1", "p:1", "Other")
	ctx := loadCtx(t, repo, "todo")

	if _, _, err := ctx.MoveToTarget("2", "!!!"); !errors.Is(err, domain.ErrInvalidContextName) {
		t.Errorf("MoveToTarget(!!!) = %v; want ErrInvalidContextName", err)
	}
	if _, _, err := ctx.MoveToTarget("1", "work"); !errors.Is(err, domain.ErrOnlyLink) {
		t.Errorf("MoveToTarget of p:1 to work = %v; want ErrOnlyLink", err)
	}
	wantLines(t, "todo", rawsOf(t, repo, "todo"), "Parent id:1", "p:1", "Other")
	if got := contextNames(t, repo); !slices.Equal(got, []string{"todo"}) {
		t.Errorf("contexts = %q", got)
	}

	if _, to, err := ctx.MoveToTarget("1", "Archive"); err != nil || to != "archive" {
		t.Errorf("MoveToTarget of p:1 to Archive = %q, %v; want archive", to, err)
	}
	wantLines(t, "archive", rawsOf(t, repo, "archive"), "p:1")
}

// Another htt making the context, in another case, between the move's
// run and its check: the run again finds it, and the task goes there,
// with what it held, rather than into a second context.
func TestMoveToTarget_AContextMadeUnderneathIsFound(t *testing.T) {
	repo := newRepo(t)
	seed(t, repo, "todo", "Plan", "Other")
	runs := underneathOnce(t, repo, func() { seed(t, repo, "work", "in work") })

	_, to, err := loadCtx(t, repo, "todo").MoveToTarget("0", "Work")
	if err != nil || to != "work" {
		t.Fatalf("MoveToTarget = %q, %v; want work", to, err)
	}
	if *runs != 2 {
		t.Errorf("ran %d times, want 2", *runs)
	}
	wantLines(t, "work", rawsOf(t, repo, "work"), "in work", "Plan")
	wantLines(t, "todo", rawsOf(t, repo, "todo"), "Other")
	if got := contextNames(t, repo); !slices.Equal(got, []string{"todo", "work"}) {
		t.Errorf("contexts = %q", got)
	}
}

// A context the listing missed is loaded before it's saved, as every
// move's target is: its tasks stay.
func TestMoveToTarget_AContextTheListingMissedKeepsItsTasks(t *testing.T) {
	repo := newRepo(t)
	seed(t, repo, "todo", "Plan", "Other")
	seed(t, repo, "work", "in work")
	ctx := domain.NewContext(unlisted{repo}, "todo")
	ctx.Tasks = loadCtx(t, repo, "todo").Tasks

	if _, to, err := ctx.MoveToTarget("0", "work"); err != nil || to != "work" {
		t.Fatalf("MoveToTarget = %q, %v; want work", to, err)
	}
	wantLines(t, "work", rawsOf(t, repo, "work"), "in work", "Plan")
	wantLines(t, "todo", rawsOf(t, repo, "todo"), "Other")
}

// TransactTarget (`htt todo add-to`) runs its body on the context named
// by the rule in the transaction: another htt making it meanwhile, in
// another case, the run again finds it, and the body's task goes there.
// Afterwards the context is the repository's: a change to it is a
// transaction of its own.
func TestTransactTarget_ActsOnTheContextThereWhenItRuns(t *testing.T) {
	repo := newRepo(t)
	seed(t, repo, "work", "in work")
	runs := underneathOnce(t, repo, func() { seed(t, repo, "garden", "2026-01-01 plant") })

	ctx, err := domain.TransactTarget(repo, "Garden", func(c *domain.Context) error {
		return c.AddTask(mustTask(t, "2026-01-02 dig"))
	})
	if err != nil || ctx.Name != "garden" {
		t.Fatalf("TransactTarget = %v, %v; want garden", ctx, err)
	}
	if *runs != 2 {
		t.Errorf("ran %d times, want 2", *runs)
	}
	wantLines(t, "garden", rawsOf(t, repo, "garden"), "2026-01-01 plant", "2026-01-02 dig")
	if got := contextNames(t, repo); !slices.Equal(got, []string{"garden", "work"}) {
		t.Errorf("contexts = %q", got)
	}

	if err := ctx.AddTask(mustTask(t, "2026-01-03 rake")); err != nil {
		t.Fatalf("a change after the transaction: %v", err)
	}
	wantLines(t, "garden", rawsOf(t, repo, "garden"), "2026-01-01 plant", "2026-01-02 dig", "2026-01-03 rake")
}

func TestTransactTarget_ARefusedNameRunsNothing(t *testing.T) {
	repo := newRepo(t)
	seed(t, repo, "work", "in work")
	ran := false
	_, err := domain.TransactTarget(repo, "!!!", func(*domain.Context) error { ran = true; return nil })
	if !errors.Is(err, domain.ErrInvalidContextName) || ran {
		t.Errorf("TransactTarget(!!!) = %v, body run %v; want ErrInvalidContextName, not run", err, ran)
	}
	if got := contextNames(t, repo); !slices.Equal(got, []string{"work"}) {
		t.Errorf("contexts = %q", got)
	}
}
