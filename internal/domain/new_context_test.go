package domain_test

// Creating a context (the TUI's c): the name it's stored by, the names
// refused, and the transaction that makes its empty file and points at
// it, or points at the context of that name already there.

import (
	"errors"
	"os"
	"slices"
	"testing"

	"github.com/bricef/htt/internal/domain"
	"github.com/bricef/htt/internal/storage"
)

func TestNewContextName_IsTheNameStored(t *testing.T) {
	cases := map[string]string{
		"garden":         "garden",
		"weekend hacks!": "weekend_hacks_",
		"  work  ":       "work",  // the spaces around it trimmed, not made underscores
		"café":           "caf_",  // ASCII letters only, as file names have always been
		"done_":          "done_", // not done
		"archives":       "archives",
		"_x":             "_x",
	}
	for typed, want := range cases {
		got, err := domain.NewContextName(typed)
		if err != nil || got != want {
			t.Errorf("NewContextName(%q) = %q, %v; want %q", typed, got, err, want)
		}
	}
}

func TestNewContextName_RefusesHttsOwnAndNamesWithNoLetterOrDigit(t *testing.T) {
	cases := map[string]error{
		"":        domain.ErrInvalidContextName,
		"   ":     domain.ErrInvalidContextName,
		"!!!":     domain.ErrInvalidContextName, // ___
		"日本":      domain.ErrInvalidContextName, // __
		"_":       domain.ErrInvalidContextName,
		"done":    domain.ErrReservedContextName,
		" done ":  domain.ErrReservedContextName,
		"Done":    domain.ErrReservedContextName, // done.txt on macOS and Windows
		"archive": domain.ErrReservedContextName,
		"ARCHIVE": domain.ErrReservedContextName,
	}
	for typed, want := range cases {
		got, err := domain.NewContextName(typed)
		if !errors.Is(err, want) {
			t.Errorf("NewContextName(%q) = %q, %v; want %v", typed, got, err, want)
		}
	}
}

func TestOwnContextName(t *testing.T) {
	cases := map[string]string{ // typed → htt's own file, "" if none
		"done":         "done",
		" Done ":       "done",
		"DONE":         "done",
		"archive":      "archive",
		"Archive":      "archive",
		"work":         "",
		"done list":    "", // done_list
		"undone":       "",
		"archive_2025": "",
	}
	for typed, want := range cases {
		got, ok := domain.OwnContextName(typed)
		if got != want || ok != (want != "") {
			t.Errorf("OwnContextName(%q) = %q, %v; want %q", typed, got, ok, want)
		}
	}
}

// contextNames is the repository's list of contexts.
func contextNames(t *testing.T, repo domain.Repository) []string {
	t.Helper()
	names, err := repo.ContextNames()
	if err != nil {
		t.Fatal(err)
	}
	return names
}

func currentName(t *testing.T, repo domain.Repository) string {
	t.Helper()
	name, err := repo.CurrentContextName()
	if err != nil {
		t.Fatal(err)
	}
	return name
}

func TestCreateContext_ANewNameIsSavedEmptyAndMadeCurrent(t *testing.T) {
	repo := newRepo(t)
	seed(t, repo, "todo", "first")

	name, existed, err := domain.CreateContext(repo, "weekend hacks!")
	if err != nil || name != "weekend_hacks_" || existed {
		t.Fatalf("CreateContext = %q, existed %v, %v; want weekend_hacks_, created", name, existed, err)
	}
	if got := contextNames(t, repo); !slices.Equal(got, []string{"todo", "weekend_hacks_"}) {
		t.Errorf("contexts = %q", got)
	}
	if got := rawsOf(t, repo, "weekend_hacks_"); len(got) != 0 {
		t.Errorf("weekend_hacks_ = %q, want it empty", got)
	}
	if got := currentName(t, repo); got != "weekend_hacks_" {
		t.Errorf("current = %s", got)
	}
}

// A context there already, by its name or in another case of it, is
// made current; its tasks stay, and no other context is made.
func TestCreateContext_AnExistingNameIsMadeCurrentNotSaved(t *testing.T) {
	for _, typed := range []string{"work", " work ", "Work", "WORK"} {
		t.Run(typed, func(t *testing.T) {
			repo := newRepo(t)
			seed(t, repo, "todo", "first")
			seed(t, repo, "work", "in work")

			name, existed, err := domain.CreateContext(repo, typed)
			if err != nil || name != "work" || !existed {
				t.Fatalf("CreateContext = %q, existed %v, %v; want work, existed", name, existed, err)
			}
			wantLines(t, "work", rawsOf(t, repo, "work"), "in work")
			if got := contextNames(t, repo); !slices.Equal(got, []string{"todo", "work"}) {
				t.Errorf("contexts = %q", got)
			}
			if got := currentName(t, repo); got != "work" {
				t.Errorf("current = %s", got)
			}
		})
	}
}

func TestCreateContext_ARefusedNameChangesNothing(t *testing.T) {
	for _, typed := range []string{"done", "Archive", "!!!", ""} {
		t.Run(typed, func(t *testing.T) {
			repo := newRepo(t)
			seed(t, repo, "todo", "first")
			seed(t, repo, domain.DoneContextName, "x done")
			if err := repo.SetCurrent("todo"); err != nil {
				t.Fatal(err)
			}

			if _, _, err := domain.CreateContext(repo, typed); err == nil {
				t.Fatal("CreateContext made it")
			}
			if got := contextNames(t, repo); !slices.Equal(got, []string{"done", "todo"}) {
				t.Errorf("contexts = %q", got)
			}
			wantLines(t, "done", rawsOf(t, repo, domain.DoneContextName), "x done")
			if got := currentName(t, repo); got != "todo" {
				t.Errorf("current = %s", got)
			}
		})
	}
}

// Another htt making the context between the transaction's run and its
// check: the run again finds it, and its task stays.
func TestCreateContext_AContextMadeUnderneathIsFoundNotEmptied(t *testing.T) {
	repo := newRepo(t)
	seed(t, repo, "todo", "first")
	runs := underneathOnce(t, repo, func() { seed(t, repo, "garden", "2026-01-01 plant beans") })

	name, existed, err := domain.CreateContext(repo, "garden")
	if err != nil || name != "garden" || !existed {
		t.Fatalf("CreateContext = %q, existed %v, %v; want garden, existed", name, existed, err)
	}
	if *runs != 2 {
		t.Errorf("ran %d times, want 2", *runs)
	}
	wantLines(t, "garden", rawsOf(t, repo, "garden"), "2026-01-01 plant beans")
	if got := currentName(t, repo); got != "garden" {
		t.Errorf("current = %s", got)
	}
}

// unlisted is a repository whose listing misses every context, as a
// listing made just before another program wrote one's file would.
type unlisted struct{ domain.Repository }

func (unlisted) ContextNames() ([]string, error) { return []string{}, nil }

func (r unlisted) Transact(change func(domain.Repository) error) error {
	return r.Repository.Transact(func(tx domain.Repository) error { return change(unlisted{tx}) })
}

// A context the listing missed is read before anything is saved: its
// tasks stay, and it's made current as one listed would be.
func TestCreateContext_AContextTheListingMissedIsntSavedOver(t *testing.T) {
	repo := newRepo(t)
	seed(t, repo, "work", "in work")

	name, existed, err := domain.CreateContext(unlisted{repo}, "work")
	if err != nil || name != "work" || !existed {
		t.Fatalf("CreateContext = %q, existed %v, %v; want work, existed", name, existed, err)
	}
	wantLines(t, "work", rawsOf(t, repo, "work"), "in work")
	if got := currentName(t, repo); got != "work" {
		t.Errorf("current = %s", got)
	}
}

// With files: the context's file is made, empty, and the pointer names
// it; on a file system that tells cases apart, another case of a
// context there finds it and makes no file of its own.
func TestCreateContext_WithFiles(t *testing.T) {
	dir := t.TempDir()
	repo := storage.NewFileRepository(dir, dir)
	if err := repo.Save(&domain.Context{Name: "work", Tasks: []*domain.Task{mustTask(t, "in work")}}); err != nil {
		t.Fatal(err)
	}

	if _, _, err := domain.CreateContext(repo, "garden"); err != nil {
		t.Fatal(err)
	}
	if info, err := os.Stat(repo.ContextPath("garden")); err != nil || info.Size() != 0 {
		t.Errorf("garden's file: %v, %v; want it there, empty", info, err)
	}
	if _, _, err := domain.CreateContext(repo, "Work"); err != nil {
		t.Fatal(err)
	}
	if got := contextNames(t, repo); !slices.Equal(got, []string{"garden", "work"}) {
		t.Errorf("contexts = %q", got)
	}
	if got := currentName(t, repo); got != "work" {
		t.Errorf("current = %s", got)
	}
	lines, err := repo.ContextLines("work")
	if err != nil {
		t.Fatal(err)
	}
	wantLines(t, "work", lines, "in work")
}
