package domain_test

// AddCompleted (`htt todo add-to done`): a task added to the done file
// completed, as if added to the context and completed at once
// (docs/plans/complete/2026-12-07-move-to-done.md).

import (
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/bricef/htt/internal/domain"
	"github.com/bricef/htt/internal/storage"
)

// AddCompleted leaves the done file as AddTask then Complete leave it,
// for tasks typed with and without a priority, dates and annotations,
// and leaves the context as it was.
func TestAddCompleted_IsAddThenComplete(t *testing.T) {
	for _, typed := range []string{
		"call the bank",
		"(B) call the bank +money due:2026-12-10",
		"2026-12-01 write the letter",
	} {
		t.Run(typed, func(t *testing.T) {
			added, direct := newRepo(t), newRepo(t)
			for _, repo := range []*storage.MemoryRepository{added, direct} {
				seed(t, repo, "work", "Plan id:1", "Write p:1", "Other")
				seed(t, repo, "done", "x 2026-01-01 Old context:work")
			}

			ctx := loadCtx(t, added, "work")
			task := mustTask(t, typed)
			if err := ctx.AddTask(task); err != nil {
				t.Fatal(err)
			}
			if _, err := ctx.Complete(strconv.Itoa(slices.Index(ctx.Tasks, task)), domain.SubtasksAsk); err != nil {
				t.Fatal(err)
			}

			got := mustTask(t, typed)
			if err := domain.AddCompleted(direct, "work", got); err != nil {
				t.Fatalf("AddCompleted: %v", err)
			}

			want := rawsOf(t, added, "done")
			wantLines(t, "done", rawsOf(t, direct, "done"), want...)
			if last := want[len(want)-1]; got.Raw != last || !strings.HasPrefix(last, "x ") || !strings.HasSuffix(last, " context:work") {
				t.Errorf("the task is %q; want it completed, from work, as done holds it: %q", got.Raw, last)
			}
			wantLines(t, "work", rawsOf(t, direct, "work"), "Plan id:1", "Write p:1", "Other")
		})
	}
}

// A task typed already completed goes into done as it is, as IntoDone
// sends one: its dates and annotations kept, no created date stamped,
// and context: added, naming the context, only when it has none.
func TestAddCompleted_ACompletedTaskGoesAsItIs(t *testing.T) {
	for typed, want := range map[string]string{
		"x 2026-01-02 2026-01-01 done before context:home": "x 2026-01-02 2026-01-01 done before context:home",
		"x 2026-01-02 2026-01-01 done before":              "x 2026-01-02 2026-01-01 done before context:work",
		"x 2026-01-02 done before +money":                  "x 2026-01-02 done before +money context:work",
		"x done before":                                    "x done before context:work",
	} {
		t.Run(typed, func(t *testing.T) {
			repo := newRepo(t)
			seed(t, repo, "work", "Plan")
			seed(t, repo, "done", "x 2026-01-01 Old context:work")
			task := mustTask(t, typed)
			if err := domain.AddCompleted(repo, "work", task); err != nil {
				t.Fatalf("AddCompleted: %v", err)
			}
			if task.Raw != want {
				t.Errorf("the task is %q, want %q", task.Raw, want)
			}
			wantLines(t, "done", rawsOf(t, repo, "done"), "x 2026-01-01 Old context:work", want)
			wantLines(t, "work", rawsOf(t, repo, "work"), "Plan")
		})
	}
}

// From the done file itself there's no context the task was done in,
// and Complete refuses there: AddCompleted refuses too, changing
// nothing.
func TestAddCompleted_RefusedInDone(t *testing.T) {
	repo := newRepo(t)
	seed(t, repo, "done", "x 2026-01-01 Old context:work")
	if err := domain.AddCompleted(repo, "done", mustTask(t, "call the bank")); err == nil {
		t.Fatal("AddCompleted in done: no error")
	}
	wantLines(t, "done", rawsOf(t, repo, "done"), "x 2026-01-01 Old context:work")
}
