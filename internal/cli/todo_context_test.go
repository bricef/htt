package cli

import (
	"errors"
	"strings"
	"testing"

	"github.com/bricef/htt/internal/domain"
)

// contextNamed finds the context --context names, as htt todo context
// resolves names, but only an existing one: it never makes one.
func TestContextNamed(t *testing.T) {
	repo := withMemoryRepo(t)
	for _, name := range []string{"work", "Home", "my_list"} {
		if err := repo.Save(domain.NewContext(repo, name)); err != nil {
			t.Fatal(err)
		}
	}
	if err := repo.SetCurrent("fresh"); err != nil { // the current context, with no file yet
		t.Fatal(err)
	}
	for typed, want := range map[string]string{
		"work":      "work",
		"WORK":      "work",
		"  work  ":  "work",
		"home":      "Home", // as stored
		"my list":   "my_list",
		"fresh":     "fresh",
		"done":      "done", // htt's own, whether or not their files exist
		"Archive":   "archive",
		" DONE ":    "done",
		"Fresh":     "fresh",
		"my_list  ": "my_list",
	} {
		got, err := contextNamed(repo, typed)
		if err != nil || got != want {
			t.Errorf("contextNamed(%q) = %q, %v; want %q", typed, got, err, want)
		}
	}
	for typed, says := range map[string]string{
		"wrok":     `no context named "wrok"; htt todo context wrok makes one`,
		" wrok ":   `no context named "wrok"; htt todo context wrok makes one`,
		"my list!": `no context named "my list!"; htt todo context my_list_ makes one`,
		"!!!":      "no letter or digit",
	} {
		got, err := contextNamed(repo, typed)
		if err == nil || !strings.Contains(err.Error(), says) {
			t.Errorf("contextNamed(%q) = %q, %v; want an error saying %q", typed, got, err, says)
		}
	}
	if _, err := contextNamed(repo, "!!!"); !errors.Is(err, domain.ErrInvalidContextName) {
		t.Errorf("contextNamed(!!!) = %v, want ErrInvalidContextName", err)
	}
	if names, _ := repo.ContextNames(); len(names) != 3 {
		t.Errorf("contexts now %q: contextNamed made one", names)
	}
	if current, _ := repo.CurrentContextName(); current != "fresh" {
		t.Errorf("current context %q, want fresh as it was", current)
	}
}
