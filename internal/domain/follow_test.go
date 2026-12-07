package domain_test

import (
	"errors"
	"strconv"
	"testing"

	"github.com/bricef/htt/internal/domain"
)

// Following a task a command waited on the user for (follow.go).

func TestFindTask(t *testing.T) {
	tasks := []*domain.Task{mustTask(t, "a"), mustTask(t, "b"), mustTask(t, "b"), mustTask(t, "c")}
	for _, tc := range []struct {
		index int
		raw   string
		want  int
	}{
		{0, "a", 0},  // where it was
		{2, "a", 0},  // moved: the one task with its line
		{9, "c", 3},  // past the end of the list now
		{1, "b", 1},  // two tasks with its line, one where it was
		{2, "b", 2},  //
		{0, "b", -1}, // two, neither where it was: can't say which
		{0, "gone", -1},
		{-1, "c", 3}, // no number: by its line alone
	} {
		if got := domain.FindTask(tasks, tc.index, tc.raw); got != tc.want {
			t.Errorf("FindTask(%d, %q) = %d, want %d", tc.index, tc.raw, got, tc.want)
		}
	}
}

// The review's case: `htt todo edit 2` opens charlie; while the editor
// is open, another htt completes task 0. The edit replaces charlie, now
// task 1, not delta, now task 2.
func TestReplaceFound_FollowsTheTaskByItsLine(t *testing.T) {
	repo := newRepo(t)
	seed(t, repo, "todo", "alpha", "bravo", "charlie", "delta pay the rent due:2026-12-01", "echo")
	ctx := loadCtx(t, repo, "todo")
	raw := ctx.Tasks[2].Raw
	if _, err := loadCtx(t, repo, "todo").Complete("0", domain.SubtasksAsk); err != nil { // elsewhere
		t.Fatal(err)
	}
	before, err := ctx.ReplaceFound(2, raw, mustTask(t, "charlie EDITED"))
	if err != nil {
		t.Fatal(err)
	}
	if before.Raw != "charlie" {
		t.Errorf("replaced %q, want charlie", before.Raw)
	}
	wantLines(t, "todo", rawsOf(t, repo, "todo"), "bravo", "charlie EDITED", "delta pay the rent due:2026-12-01", "echo")
}

// A task changed, gone or no longer told from another meanwhile is
// left alone: ErrTaskChanged, nothing saved.
func TestReplaceFound_ATaskChangedMeanwhileIsLeftAlone(t *testing.T) {
	for name, elsewhere := range map[string]func(ctx *domain.Context) error{
		"changed": func(ctx *domain.Context) error {
			_, err := ctx.Replace("2", mustTask(t, "charlie changed"))
			return err
		},
		"gone": func(ctx *domain.Context) error { _, err := ctx.Delete("2"); return err },
		"doubled, and moved": func(ctx *domain.Context) error {
			if _, err := ctx.Replace("0", mustTask(t, "charlie")); err != nil {
				return err
			}
			_, err := ctx.Delete("1") // charlie, charlie, delta: neither where it was
			return err
		},
	} {
		t.Run(name, func(t *testing.T) {
			repo := newRepo(t)
			seed(t, repo, "todo", "alpha", "bravo", "charlie", "delta")
			ctx := loadCtx(t, repo, "todo")
			if err := elsewhere(loadCtx(t, repo, "todo")); err != nil {
				t.Fatal(err)
			}
			want := rawsOf(t, repo, "todo")
			if _, err := ctx.ReplaceFound(2, "charlie", mustTask(t, "charlie EDITED")); !errors.Is(err, domain.ErrTaskChanged) {
				t.Errorf("err = %v, want ErrTaskChanged", err)
			}
			wantLines(t, "todo", rawsOf(t, repo, "todo"), want...)
		})
	}
}

// The answer to the question about open subtasks completes the task
// asked about, wherever it is now, with the subtasks counted; when they
// changed, nothing is completed.
func TestCompleteFound(t *testing.T) {
	lines := []string{"alpha", "bravo id:1", "bravo-sub p:1", "charlie id:2", "charlie-sub-one p:2", "charlie-sub-two p:2", "delta"}

	repo := newRepo(t)
	seed(t, repo, "todo", lines...)
	ctx := loadCtx(t, repo, "todo")
	if _, err := loadCtx(t, repo, "todo").Complete("0", domain.SubtasksAsk); err != nil { // elsewhere
		t.Fatal(err)
	}
	done, err := ctx.CompleteFound(1, "bravo id:1", []string{"bravo-sub p:1"}, domain.SubtasksComplete)
	if err != nil {
		t.Fatal(err)
	}
	wantLines(t, "completed", rawsOfTasks(done), "x "+today+" bravo id:1 context:todo", "x "+today+" bravo-sub p:1 context:todo")
	wantLines(t, "todo", rawsOf(t, repo, "todo"), lines[3:]...)

	for name, tc := range map[string]struct {
		elsewhere func(ctx *domain.Context) error
		want      error
	}{
		"a subtask added": {func(ctx *domain.Context) error { return ctx.AddSubtask("1", mustTask(t, "2026-01-01 another")) }, domain.ErrSubtasksChanged},
		"a subtask done":  {func(ctx *domain.Context) error { _, err := ctx.Complete("2", domain.SubtasksAsk); return err }, domain.ErrSubtasksChanged},
		"the task changed": {func(ctx *domain.Context) error {
			_, _, err := ctx.SetPriority("1", "A")
			return err
		}, domain.ErrTaskChanged},
	} {
		t.Run(name, func(t *testing.T) {
			repo := newRepo(t)
			seed(t, repo, "todo", lines...)
			ctx := loadCtx(t, repo, "todo")
			if err := tc.elsewhere(loadCtx(t, repo, "todo")); err != nil {
				t.Fatal(err)
			}
			want := rawsOf(t, repo, "todo")
			wantDone := rawsOf(t, repo, domain.DoneContextName)
			if _, err := ctx.CompleteFound(1, "bravo id:1", []string{"bravo-sub p:1"}, domain.SubtasksComplete); !errors.Is(err, tc.want) {
				t.Errorf("err = %v, want %v", err, tc.want)
			}
			wantLines(t, "todo", rawsOf(t, repo, "todo"), want...)
			wantLines(t, "done", rawsOf(t, repo, domain.DoneContextName), wantDone...)
		})
	}
}

// A task a command names by its number and the line it expects
// (TaskRef, --expect) resolves by FindTask's rule, and when it can't,
// says why.
func TestResolve(t *testing.T) {
	ctx := &domain.Context{Name: "work", Tasks: []*domain.Task{
		mustTask(t, "a"), mustTask(t, "b"), mustTask(t, "b"), mustTask(t, "c"), mustTask(t, "d"),
	}}
	for _, tc := range []struct {
		ref     domain.TaskRef
		want    string
		holders int // for a TaskLineError: the tasks with the line
	}{
		{domain.TaskRef{N: "3"}, "3", 0},            // no line: task N, as given
		{domain.TaskRef{N: "99"}, "99", 0},          // whatever it is (the command says)
		{domain.TaskRef{N: "0", Line: "a"}, "0", 0}, // where it was
		{domain.TaskRef{N: "2", Line: "a"}, "0", 0}, // moved: the one task with its line
		{domain.TaskRef{N: "9", Line: "d"}, "4", 0}, // past the end of the list now
		{domain.TaskRef{N: "1", Line: "b"}, "1", 0}, // two with its line, one where it was
		{domain.TaskRef{N: "2", Line: "b"}, "2", 0},
		{domain.TaskRef{N: "0", Line: "b"}, "", 2}, // two, neither where it was: refused
		{domain.TaskRef{N: "0", Line: "gone"}, "", 0},
	} {
		got, err := ctx.Resolve(tc.ref)
		if tc.want != "" {
			if err != nil || got != tc.want {
				t.Errorf("Resolve(%+v) = %q, %v; want %q", tc.ref, got, err, tc.want)
			}
			continue
		}
		var lineErr *domain.TaskLineError
		if !errors.As(err, &lineErr) || !errors.Is(err, domain.ErrTaskChanged) {
			t.Errorf("Resolve(%+v) = %q, %v; want a TaskLineError, an ErrTaskChanged", tc.ref, got, err)
			continue
		}
		if lineErr.Holders != tc.holders || lineErr.Context != "work" || lineErr.Ref != tc.ref {
			t.Errorf("Resolve(%+v): %+v, want %d tasks with the line, in work", tc.ref, *lineErr, tc.holders)
		}
	}
	if _, err := ctx.Resolve(domain.TaskRef{N: "x", Line: "a"}); err == nil || errors.Is(err, domain.ErrTaskChanged) {
		t.Errorf("Resolve of a number that isn't one = %v, want an error saying so", err)
	}
}

// What the refusals say: which task, which line, which context, and
// what happened to it.
func TestTaskLineError_Says(t *testing.T) {
	ref := domain.TaskRef{N: "3", Line: "2026-12-01 buy milk"}
	for _, tc := range []struct {
		holders int
		want    string
	}{
		{0, `task 3 isn't "2026-12-01 buy milk", and no task in work has that line: it changed or went; nothing was changed`},
		{2, `task 3 isn't "2026-12-01 buy milk", and 2 tasks in work have that line, so htt can't tell which one is meant; nothing was changed`},
	} {
		err := &domain.TaskLineError{Ref: ref, Context: "work", Holders: tc.holders}
		if got := err.Error(); got != tc.want {
			t.Errorf("%d tasks with the line: %q, want %q", tc.holders, got, tc.want)
		}
	}
}

// A batch planned from one listing: each command names its task by the
// listing's number and its line, and acts on that task wherever the
// commands before it moved it.
func TestOnTask_ActsOnTheTaskWhereverItWent(t *testing.T) {
	repo := newRepo(t)
	seed(t, repo, "todo", "alpha", "bravo", "charlie", "delta", "echo", "foxtrot", "golf")
	listed := loadCtx(t, repo, "todo") // the listing the batch is planned from
	act := func(n int, f func(c *domain.Context, n string) error) {
		t.Helper()
		ref := domain.TaskRef{N: strconv.Itoa(n), Line: listed.Tasks[n].Raw}
		if err := loadCtx(t, repo, "todo").OnTask(ref, f); err != nil {
			t.Fatalf("task %d (%s): %v", n, ref.Line, err)
		}
	}
	act(0, func(c *domain.Context, n string) error { _, err := c.Complete(n, domain.SubtasksAsk); return err })
	act(4, func(c *domain.Context, n string) error { _, _, err := c.SetPriority(n, "A"); return err }) // re-sorts: echo goes first
	act(5, func(c *domain.Context, n string) error { _, err := c.Delete(n); return err })
	wantLines(t, "todo", rawsOf(t, repo, "todo"), "(A) echo", "bravo", "charlie", "delta", "golf")
	wantLines(t, "done", rawsOf(t, repo, domain.DoneContextName), "x "+today+" alpha context:todo")
	wantLines(t, "archive", rawsOf(t, repo, domain.ArchiveContextName), "foxtrot archived-from:todo deleted-on:"+today)
}

// Another program changing the file between the command's read and its
// act (here, inside the transaction, so it runs again): the task is
// found by its line in the file as it is then, or, gone, nothing is
// saved. By its number alone, the run again acts on whatever task has
// the number then.
func TestOnTask_FindsTheTaskInTheFileAsItIsWhenItActs(t *testing.T) {
	lines := []string{"alpha", "bravo", "charlie", "delta"}
	complete := func(c *domain.Context, n string) error { _, err := c.Complete(n, domain.SubtasksAsk); return err }
	for name, tc := range map[string]struct {
		line       string   // the line expected; "" for the number alone
		underneath []string // what another program writes, the first run
		wantErr    bool
		want, done []string
	}{
		"a task put above it": {"charlie", []string{"zed", "alpha", "bravo", "charlie", "delta"}, false,
			[]string{"zed", "alpha", "bravo", "delta"}, []string{"x " + today + " charlie context:todo"}},
		"by its number alone": {"", []string{"zed", "alpha", "bravo", "charlie", "delta"}, false,
			[]string{"zed", "alpha", "charlie", "delta"}, []string{"x " + today + " bravo context:todo"}},
		"changed": {"charlie", []string{"alpha", "bravo", "charlie, changed", "delta"}, true,
			[]string{"alpha", "bravo", "charlie, changed", "delta"}, nil},
		"doubled, neither at its number": {"charlie", []string{"charlie", "alpha", "bravo", "delta", "charlie"}, true,
			[]string{"charlie", "alpha", "bravo", "delta", "charlie"}, nil},
	} {
		t.Run(name, func(t *testing.T) {
			repo := newRepo(t)
			seed(t, repo, "todo", lines...)
			ctx := loadCtx(t, repo, "todo")
			runs := 0
			repo.Underneath = func(run int) {
				runs = run
				if run == 1 {
					seed(t, repo, "todo", tc.underneath...)
				}
			}
			err := ctx.OnTask(domain.TaskRef{N: "2", Line: tc.line}, complete)
			if tc.wantErr != (err != nil) || (err != nil && !errors.Is(err, domain.ErrTaskChanged)) {
				t.Fatalf("err = %v, want an error %v (ErrTaskChanged)", err, tc.wantErr)
			}
			if !tc.wantErr && runs != 2 {
				t.Errorf("the change ran %d times, want 2: again after the file changed", runs)
			}
			wantLines(t, "todo", rawsOf(t, repo, "todo"), tc.want...)
			wantLines(t, "done", rawsOf(t, repo, domain.DoneContextName), tc.done...)
		})
	}
}

// OnTasks resolves every task before acting: one not there as expected
// stops the act, and nothing is saved.
func TestOnTasks_ResolvesEachOrActsOnNone(t *testing.T) {
	repo := newRepo(t)
	seed(t, repo, "todo", "alpha", "bravo", "charlie", "delta")
	nest := func(c *domain.Context, n []string) error { _, _, err := c.Nest(n[0], n[1]); return err }
	if _, err := loadCtx(t, repo, "todo").Complete("1", domain.SubtasksAsk); err != nil { // bravo: the rest move up
		t.Fatal(err)
	}
	refs := []domain.TaskRef{{N: "3", Line: "delta"}, {N: "0", Line: "gone"}}
	if err := loadCtx(t, repo, "todo").OnTasks(refs, nest); !errors.Is(err, domain.ErrTaskChanged) {
		t.Errorf("err = %v, want ErrTaskChanged", err)
	}
	wantLines(t, "todo", rawsOf(t, repo, "todo"), "alpha", "charlie", "delta")

	refs = []domain.TaskRef{{N: "3", Line: "delta"}, {N: "2", Line: "charlie"}}
	if err := loadCtx(t, repo, "todo").OnTasks(refs, nest); err != nil {
		t.Fatal(err)
	}
	wantLines(t, "todo", rawsOf(t, repo, "todo"), "alpha", "charlie id:1", "delta p:1")
}
