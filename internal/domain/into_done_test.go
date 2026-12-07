package domain_test

// IntoDone (`htt todo move N done`, the TUI's m with done): an open task
// is completed, as Complete completes it; a task already completed goes
// as it is (docs/plans/complete/2026-12-07-move-to-done.md).

import (
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/bricef/htt/internal/domain"
)

// An open task is completed by Complete itself: the files are as
// Complete leaves them, for each answer about its open subtasks, and so
// are the tasks returned; none is moved as it was.
func TestIntoDone_AnOpenTaskIsCompleted(t *testing.T) {
	for _, c := range []struct {
		name, n  string
		subtasks domain.Subtasks
	}{
		{"alone", "3", domain.SubtasksAsk},
		{"a subtask", "2", domain.SubtasksAsk},
		{"leaving its subtasks", "0", domain.SubtasksLeave},
		{"with its subtasks", "0", domain.SubtasksComplete},
	} {
		t.Run(c.name, func(t *testing.T) {
			completed, sent := newRepo(t), newRepo(t)
			seed(t, completed, "todo", "Plan id:1", "Book p:1", "Call p:1", "Other")
			seed(t, sent, "todo", "Plan id:1", "Book p:1", "Call p:1", "Other")

			want, err := loadCtx(t, completed, "todo").Complete(c.n, c.subtasks)
			if err != nil {
				t.Fatal(err)
			}
			moved, got, err := loadCtx(t, sent, "todo").IntoDone(c.n, c.subtasks)
			if err != nil {
				t.Fatalf("IntoDone: %v", err)
			}
			if moved != nil {
				t.Errorf("moved %q as it was; want it completed", moved.Raw)
			}
			if !slices.Equal(rawsOfTasks(got), rawsOfTasks(want)) {
				t.Errorf("completed %q, want %q", rawsOfTasks(got), rawsOfTasks(want))
			}
			for _, name := range []string{"todo", "done"} {
				wantLines(t, name, rawsOf(t, sent, name), rawsOf(t, completed, name)...)
			}
		})
	}
	t.Run("with open subtasks, unanswered", func(t *testing.T) {
		repo := newRepo(t)
		seed(t, repo, "todo", "Plan id:1", "Book p:1")
		if _, _, err := loadCtx(t, repo, "todo").IntoDone("0", domain.SubtasksAsk); !errors.Is(err, domain.ErrOpenSubtasks) {
			t.Errorf("err = %v, want ErrOpenSubtasks", err)
		}
		wantLines(t, "todo", rawsOf(t, repo, "todo"), "Plan id:1", "Book p:1")
	})
}

// A task already completed goes into done as it is: its line, dates and
// annotations kept; context: added, naming the context it came from,
// only when it has none. It goes alone, without a question about its
// subtasks, which stay where they are, open or done, naming it, as
// Complete leaves them (SubtasksLeave).
func TestIntoDone_ACompletedTaskGoesAsItIs(t *testing.T) {
	cases := []struct {
		name, from string
		lines      []string
		n          string
		subtasks   domain.Subtasks
		done       string   // the line done gets
		left       []string // the context's lines after
	}{
		{"its context kept", "todo", []string{"Other", "x 2026-01-02 2026-01-01 Old context:work"}, "1", domain.SubtasksAsk,
			"x 2026-01-02 2026-01-01 Old context:work", []string{"Other"}},
		{"no context: gets its own", "todo", []string{"x 2026-01-02 Old +money due:2026-01-01", "Other"}, "0", domain.SubtasksAsk,
			"x 2026-01-02 Old +money due:2026-01-01 context:todo", []string{"Other"}},
		{"no dates at all", "todo", []string{"x Old"}, "0", domain.SubtasksAsk,
			"x Old context:todo", nil},
		{"restored from the archive", "archive", []string{"x 2026-01-02 Restored context:work archived-from:done deleted-on:2026-03-01"}, "0", domain.SubtasksAsk,
			"x 2026-01-02 Restored context:work archived-from:done deleted-on:2026-03-01", nil},
		{"a completed subtask keeps its p:", "todo", []string{"Plan id:1", "x 2026-01-02 Book p:1"}, "1", domain.SubtasksAsk,
			"x 2026-01-02 Book p:1 context:todo", []string{"Plan id:1"}},
		{"its subtasks stay", "todo", []string{"x 2026-01-05 Plan id:1", "Book p:1", "x 2026-01-06 Call p:1", "Other"}, "0", domain.SubtasksAsk,
			"x 2026-01-05 Plan id:1 context:todo", []string{"Book p:1", "x 2026-01-06 Call p:1", "Other"}},
		{"its subtasks stay, leaving them", "todo", []string{"x 2026-01-05 Plan id:1", "Book p:1"}, "0", domain.SubtasksLeave,
			"x 2026-01-05 Plan id:1 context:todo", []string{"Book p:1"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			repo := newRepo(t)
			seed(t, repo, c.from, c.lines...)
			seed(t, repo, "done", "x 2026-01-01 Older context:todo")
			moved, completed, err := loadCtx(t, repo, c.from).IntoDone(c.n, c.subtasks)
			if err != nil {
				t.Fatalf("IntoDone: %v", err)
			}
			if moved == nil || moved.Raw != c.done || len(completed) != 0 {
				t.Errorf("moved %v, completed %q; want %q moved, none completed", moved, rawsOfTasks(completed), c.done)
			}
			wantLines(t, "done", rawsOf(t, repo, "done"), "x 2026-01-01 Older context:todo", c.done)
			wantLines(t, c.from, rawsOf(t, repo, c.from), c.left...)
		})
	}
}

// With SubtasksComplete (--with-subtasks), a task already completed goes
// as it is, and its open subtasks are completed and go with it, as
// Complete completes them; its done subtasks stay.
func TestIntoDone_ACompletedTaskWithItsSubtasks(t *testing.T) {
	d := time.Now().Format("2006-01-02")
	repo := newRepo(t)
	seed(t, repo, "todo", "x 2026-01-05 Plan id:1", "Book p:1", "x 2026-01-06 Call p:1", "Other")
	moved, completed, err := loadCtx(t, repo, "todo").IntoDone("0", domain.SubtasksComplete)
	if err != nil {
		t.Fatal(err)
	}
	if moved == nil || moved.Raw != "x 2026-01-05 Plan id:1 context:todo" {
		t.Errorf("moved %v", moved)
	}
	wantLines(t, "completed", rawsOfTasks(completed), "x "+d+" Book p:1 context:todo")
	wantLines(t, "done", rawsOf(t, repo, "done"), "x 2026-01-05 Plan id:1 context:todo", "x "+d+" Book p:1 context:todo")
	wantLines(t, "todo", rawsOf(t, repo, "todo"), "x 2026-01-06 Call p:1", "Other")
}

// From the done file itself, a task goes nowhere: refused, as a move to
// its own context, nothing changed.
func TestIntoDone_FromDoneIsRefused(t *testing.T) {
	repo := newRepo(t)
	seed(t, repo, "done", "x 2026-01-02 Plan context:todo")
	if _, _, err := loadCtx(t, repo, "done").IntoDone("0", domain.SubtasksAsk); !errors.Is(err, domain.ErrMoveToCurrent) {
		t.Errorf("err = %v, want ErrMoveToCurrent", err)
	}
	wantLines(t, "done", rawsOf(t, repo, "done"), "x 2026-01-02 Plan context:todo")
}
