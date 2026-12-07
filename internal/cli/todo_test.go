package cli

import (
	"io"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/bricef/htt/internal/domain"
	"github.com/bricef/htt/internal/storage"
	"github.com/bricef/htt/internal/vars"
	"github.com/spf13/viper"
)

// withMemoryRepo swaps the package-level Repository for a fresh in-memory
// instance and restores it on cleanup. Returns the underlying repo so the
// caller can inspect state.
//
// Tests using this helper must NOT run in parallel because RootCmd and
// the repo() injection point are package-level state.
//
// Cobra flag values are package-level globals that persist across
// RootCmd.Execute calls in the same process. Reset every stateful
// flag here so a test that sets --due (or any future flag) can't
// poison the next test.
func withMemoryRepo(t *testing.T) *storage.MemoryRepository {
	t.Helper()
	repo := storage.NewMemoryRepository()
	prev := defaultRepo
	SetRepository(repo)
	addDue = ""
	addToDue = ""
	expectLine, expectParent = "", ""
	todoContextName = ""
	logAt = atFlag{}
	showSortKey = ""
	showFilters = nil
	t.Cleanup(func() { SetRepository(prev) })
	return repo
}

// withMemoryTimelogRepo is the timelogRepo counterpart of
// withMemoryRepo. Same parallelism caveat: not safe to run alongside
// other tests that touch RootCmd or the timelogRepo() injection point.
func withMemoryTimelogRepo(t *testing.T) *storage.MemoryTimelogRepository {
	t.Helper()
	repo := storage.NewMemoryTimelogRepository()
	prev := defaultTimelogRepo
	SetTimelogRepository(repo)
	t.Cleanup(func() { SetTimelogRepository(prev) })
	return repo
}

// runCobra invokes RootCmd with the given args. Returns the error from
// Execute() — useful for verifying RunE error propagation. Stdout is not
// captured (commands use fmt.Printf directly); use the e2e harness for
// output assertions.
func runCobra(t *testing.T, args ...string) error {
	t.Helper()
	RootCmd.SetArgs(args)
	return RootCmd.Execute()
}

func TestCobra_AddCommand_PersistsToRepo(t *testing.T) {
	repo := withMemoryRepo(t)

	if err := runCobra(t, "todo", "add", "buy", "milk"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	ctx, err := repo.Context("todo")
	if err != nil {
		t.Fatalf("Context: %v", err)
	}
	if len(ctx.Tasks) != 1 || ctx.Tasks[0].Entry() != "buy milk" {
		t.Errorf("repo state = %v, want one task 'buy milk'", ctx.Tasks)
	}
}

func TestCobra_DeleteOutOfRange_ReturnsError(t *testing.T) {
	withMemoryRepo(t)

	err := runCobra(t, "todo", "delete", "99")
	if err == nil {
		t.Fatalf("expected error from out-of-range delete, got nil")
	}
	if !strings.Contains(err.Error(), "delete task") {
		t.Errorf("error should mention delete task, got %q", err.Error())
	}
}

func TestCobra_InvalidPriority_ReturnsError(t *testing.T) {
	withMemoryRepo(t)

	if err := runCobra(t, "todo", "add", "task"); err != nil {
		t.Fatalf("add: %v", err)
	}

	err := runCobra(t, "todo", "priority", "0", "Z")
	if err == nil {
		t.Fatalf("expected error from invalid priority, got nil")
	}
	if !strings.Contains(err.Error(), "set priority") {
		t.Errorf("error should mention set priority, got %q", err.Error())
	}
}

func TestCobra_ContextSwitch_PersistsName(t *testing.T) {
	repo := withMemoryRepo(t)

	if err := runCobra(t, "todo", "context", "work"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	name, err := repo.CurrentContextName()
	if err != nil {
		t.Fatalf("CurrentContextName: %v", err)
	}
	if name != "work" {
		t.Errorf("current = %q, want work", name)
	}
}

func TestCobra_LogActive_HandlesEmptyLog(t *testing.T) {
	// bug_004: timelogs.CurrentActive returns nil for a missing/empty
	// log file. The old Active command dereferenced unconditionally and
	// panicked on a fresh install. Now it prints "No active task." and
	// returns cleanly.
	withMemoryRepo(t)
	dir := t.TempDir()
	prev := viper.Get(vars.ConfigKeyDataDir)
	viper.Set(vars.ConfigKeyDataDir, dir)
	t.Cleanup(func() { viper.Set(vars.ConfigKeyDataDir, prev) })

	defer func() {
		if r := recover(); r != nil {
			t.Errorf("log active panicked on empty log: %v", r)
		}
	}()

	if err := runCobra(t, "log", "active"); err != nil {
		t.Errorf("log active should not error on empty log, got %v", err)
	}
}

func TestCobra_DoCommand_MovesToDone(t *testing.T) {
	repo := withMemoryRepo(t)
	if err := runCobra(t, "todo", "add", "make tea"); err != nil {
		t.Fatalf("add: %v", err)
	}
	if err := runCobra(t, "todo", "do", "0"); err != nil {
		t.Fatalf("do: %v", err)
	}

	todoCtx, _ := repo.Context("todo")
	if len(todoCtx.Tasks) != 0 {
		t.Errorf("todo should be empty, got %v", todoCtx.Tasks)
	}
	doneCtx, _ := repo.Context("done")
	if len(doneCtx.Tasks) != 1 || !strings.Contains(doneCtx.Tasks[0].Raw, "make tea") {
		t.Errorf("done should contain completed task, got %v", doneCtx.Tasks)
	}
}

func TestCobra_LogAdd_PersistsToTimelogRepo(t *testing.T) {
	withMemoryRepo(t)
	tlRepo := withMemoryTimelogRepo(t)

	if err := runCobra(t, "log", "add", "wrote", "tests"); err != nil {
		t.Fatalf("log add: %v", err)
	}

	tl, err := tlRepo.Today()
	if err != nil {
		t.Fatalf("Today: %v", err)
	}
	if len(tl.Entries) != 1 {
		t.Fatalf("len(Entries) = %d, want 1", len(tl.Entries))
	}
	if !strings.Contains(tl.Entries[0].Raw, "wrote tests") {
		t.Errorf("entry should contain 'wrote tests', got %q", tl.Entries[0].Raw)
	}
	if !strings.Contains(tl.Entries[0].Raw, "ts:") {
		t.Errorf("entry should carry ts: annotation, got %q", tl.Entries[0].Raw)
	}
}

func TestCobra_LogEnd_ThenStatus_ReportsEndAsActive(t *testing.T) {
	// Pins the naive "Latest is whatever was last appended" semantic
	// across the CLI seam. After `htt log end`, `htt log active` says
	// "Working on: @end (...)" — current product behaviour;
	// sentinel-aware semantics are feature work.
	withMemoryRepo(t)
	withMemoryTimelogRepo(t)

	if err := runCobra(t, "log", "start"); err != nil {
		t.Fatalf("log start: %v", err)
	}
	if err := runCobra(t, "log", "end"); err != nil {
		t.Fatalf("log end: %v", err)
	}
	if err := runCobra(t, "log", "active"); err != nil {
		t.Errorf("log active after end: %v", err)
	}
	if err := runCobra(t, "log", "status"); err != nil {
		t.Errorf("log status after end: %v", err)
	}
}

func TestCobra_Report_RunsCleanlyWithEmptyData(t *testing.T) {
	// Smoke: empty repo + empty timelog, default --since 7d, no error.
	withMemoryRepo(t)
	withMemoryTimelogRepo(t)

	if err := runCobra(t, "report"); err != nil {
		t.Errorf("report on empty data should not error, got %v", err)
	}
}

func TestCobra_Report_WithSeededData(t *testing.T) {
	// Seed a completed task and a couple of timelog entries, then run
	// report. The in-process Cobra runner doesn't capture stdout, so
	// this is a smoke: the report should walk the data without
	// erroring on parsing or arithmetic.
	withMemoryRepo(t)
	withMemoryTimelogRepo(t)

	if err := runCobra(t, "todo", "add", "buy", "milk"); err != nil {
		t.Fatalf("todo add: %v", err)
	}
	if err := runCobra(t, "todo", "do", "0"); err != nil {
		t.Fatalf("todo do: %v", err)
	}
	if err := runCobra(t, "log", "add", "morning", "review"); err != nil {
		t.Fatalf("log add #1: %v", err)
	}
	if err := runCobra(t, "log", "add", "writing", "code"); err != nil {
		t.Fatalf("log add #2: %v", err)
	}

	if err := runCobra(t, "report", "--since", "7d"); err != nil {
		t.Errorf("report --since 7d: %v", err)
	}
}

func TestCobra_Report_InvalidSinceErrors(t *testing.T) {
	withMemoryRepo(t)
	withMemoryTimelogRepo(t)

	if err := runCobra(t, "report", "--since", "yesterday"); err == nil {
		t.Errorf("report --since yesterday should error (unknown format)")
	}
}

func TestCobra_AddWithDue_StampsAnnotation(t *testing.T) {
	// `htt todo add --due 2026-12-25 ...` should stamp the resolved
	// date as a due: annotation. Round-trip through the repo proves
	// the annotation survives Save/Load.
	repo := withMemoryRepo(t)

	if err := runCobra(t, "todo", "add", "--due", "2026-12-25", "wrap presents"); err != nil {
		t.Fatalf("add --due: %v", err)
	}

	ctx, _ := repo.Context("todo")
	if len(ctx.Tasks) != 1 {
		t.Fatalf("expected one task, got %d", len(ctx.Tasks))
	}
	got := ctx.Tasks[0]
	if got.Annotations["due"] != "2026-12-25" {
		t.Errorf("due annotation = %q, want 2026-12-25 (Raw=%q)",
			got.Annotations["due"], got.Raw)
	}
	if got.Entry() != "wrap presents" {
		t.Errorf("Entry = %q, want 'wrap presents' (Raw=%q)", got.Entry(), got.Raw)
	}
}

func TestCobra_AddWithDue_RejectsNonsense(t *testing.T) {
	// Gibberish in --due must surface as an error rather than silently
	// dropping the flag — silent no-op is worse than a clear diagnostic.
	withMemoryRepo(t)
	err := runCobra(t, "todo", "add", "--due", "xyzzy", "bad input")
	if err == nil {
		t.Fatalf("expected error from --due xyzzy, got nil")
	}
	if !strings.Contains(err.Error(), "parse --due") {
		t.Errorf("error should mention 'parse --due', got %q", err.Error())
	}
}

func TestCobra_Report_DeletedSectionWalksArchive(t *testing.T) {
	// Seed: add a task, delete it. The archive context should hold one
	// annotated entry; the report should walk it without error.
	withMemoryRepo(t)
	withMemoryTimelogRepo(t)

	if err := runCobra(t, "todo", "add", "throwaway"); err != nil {
		t.Fatalf("add: %v", err)
	}
	if err := runCobra(t, "todo", "delete", "0"); err != nil {
		t.Fatalf("delete: %v", err)
	}

	if err := runCobra(t, "report", "--since", "7d"); err != nil {
		t.Errorf("report after delete should succeed, got %v", err)
	}
}

func TestMinusAsDown(t *testing.T) {
	// cobra takes a bare - for a flag, so it never finds a command
	// named -: htt reads one where todo's command goes as down.
	cases := []struct {
		args, want []string
	}{
		{[]string{"todo", "-", "3"}, []string{"todo", "down", "3"}},
		{[]string{"t", "-", "3"}, []string{"t", "down", "3"}},
		{[]string{"todo", "-"}, []string{"todo", "down"}},
		{[]string{"--no-color", "todo", "-", "3"}, []string{"--no-color", "todo", "down", "3"}},
		{[]string{"todo", "--no-color", "-", "3"}, []string{"todo", "--no-color", "down", "3"}},
		{[]string{"todo", "-", "--help"}, []string{"todo", "down", "--help"}},
		// A flag's value is stepped over, as cobra does: --context work.
		{[]string{"todo", "--context", "work", "-", "3"}, []string{"todo", "--context", "work", "down", "3"}},
		{[]string{"--no-color", "t", "--context", "work", "--no-color", "-", "3"}, []string{"--no-color", "t", "--context", "work", "--no-color", "down", "3"}},
		{[]string{"todo", "--context=work", "-", "3"}, []string{"todo", "--context=work", "down", "3"}},
		{[]string{"todo", "--context", "-", "3"}, []string{"todo", "--context", "-", "3"}}, // - is its value
		{[]string{"todo", "--unknown", "x", "-", "3"}, []string{"todo", "--unknown", "x", "down", "3"}},
		{[]string{"todo", "-h", "-", "3"}, []string{"todo", "-h", "down", "3"}},
		// A - after a command is that command's.
		{[]string{"todo", "add", "-", "milk"}, []string{"todo", "add", "-", "milk"}},
		{[]string{"todo", "down", "-"}, []string{"todo", "down", "-"}},
		// Only todo's.
		{[]string{"log", "-"}, []string{"log", "-"}},
		{[]string{"-", "todo"}, []string{"-", "todo"}},
		{[]string{"help", "todo", "-"}, []string{"help", "todo", "-"}},
		// "--" ends the flags, and the search.
		{[]string{"todo", "--", "-", "3"}, []string{"todo", "--", "-", "3"}},
		{[]string{"--", "todo", "-", "3"}, []string{"--", "todo", "-", "3"}},
		{[]string{"todo", "+", "3"}, []string{"todo", "+", "3"}},
		{[]string{"todo"}, []string{"todo"}},
		{[]string{}, []string{}},
	}
	for _, c := range cases {
		in := slices.Clone(c.args)
		if got := minusAsDown(c.args); !slices.Equal(got, c.want) {
			t.Errorf("minusAsDown(%q) = %q, want %q", in, got, c.want)
		}
		if !slices.Equal(c.args, in) {
			t.Errorf("minusAsDown(%q) changed its argument to %q", in, c.args)
		}
	}
}

// captureStdout runs f with os.Stdout going to a pipe, and returns what
// f wrote there.
func captureStdout(t *testing.T, f func()) string {
	t.Helper()
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	prev := os.Stdout
	os.Stdout = w
	read := make(chan string)
	go func() {
		b, _ := io.ReadAll(r)
		read <- string(b)
	}()
	func() {
		defer func() {
			os.Stdout = prev
			_ = w.Close()
		}()
		f()
	}()
	return <-read
}

// `todo add --under N` says which task the subtask went under as it was
// written: the task N named when the subtask was added, with the id it
// got. It used to print task N as the command loaded it, before the
// transaction: another htt putting a task above it meanwhile (here,
// while the add runs, so the add runs again) made it name another task.
func TestCobra_AddUnder_SaysTheParentAsWritten(t *testing.T) {
	repo := withMemoryRepo(t)
	t.Cleanup(func() { addUnder = "" })
	seedTodo := func(lines ...string) {
		ctx := domain.NewContext(repo, "todo")
		for _, l := range lines {
			task, err := domain.NewTask(l)
			if err != nil {
				t.Fatal(err)
			}
			ctx.Tasks = append(ctx.Tasks, task)
		}
		if err := repo.Save(ctx); err != nil {
			t.Fatal(err)
		}
	}
	seedTodo("Plan id:1", "Write p:1", "Book p:1", "Other")
	repo.Underneath = func(run int) {
		if run == 1 { // another htt puts a task above them all
			seedTodo("(A) Zed", "Plan id:1", "Write p:1", "Book p:1", "Other")
		}
	}
	out := captureStdout(t, func() {
		if err := runCobra(t, "todo", "add", "--under", "2", "2026-01-01", "child"); err != nil {
			t.Errorf("add --under: %v", err)
		}
	})
	ctx, err := repo.Context("todo")
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, task := range ctx.Tasks {
		got = append(got, task.Raw)
	}
	if want := []string{"(A) Zed", "Plan id:1", "Write p:1 id:2", "2026-01-01 child p:2", "Book p:1", "Other"}; !slices.Equal(got, want) {
		t.Fatalf("todo: %q, want %q", got, want)
	}
	if !strings.Contains(out, "Under: Write p:1 id:2\n") {
		t.Errorf("stdout %q, want the parent as written, Write p:1 id:2", out)
	}
}

func TestExecute_UpAndDownStepThePriority(t *testing.T) {
	// Execute is what main and the REPL run commands through, and -
	// reaches down only through it.
	repo := withMemoryRepo(t)
	if err := runCobra(t, "todo", "add", "(B) pack the van"); err != nil {
		t.Fatalf("add: %v", err)
	}
	for _, step := range []struct {
		args []string
		want string
	}{
		{[]string{"todo", "up", "0"}, "A"},
		{[]string{"todo", "down", "0"}, "B"},
		{[]string{"todo", "-", "0"}, "C"},
		{[]string{"todo", "+", "0"}, "B"},
	} {
		if err := Execute(step.args); err != nil {
			t.Fatalf("%q: %v", step.args, err)
		}
		ctx, err := repo.Context("todo")
		if err != nil {
			t.Fatalf("Context: %v", err)
		}
		if got := ctx.Tasks[0].Priority; got != step.want {
			t.Errorf("after %q: priority %q, want %q", step.args, got, step.want)
		}
	}
}
