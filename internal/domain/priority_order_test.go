package domain

import (
	"fmt"
	"slices"
	"testing"
)

// Every list in priority order (docs/design/subtasks.md, "Order in the
// file"): at every level, the top level as every parent's subtasks,
// (A) first, then (B) and on, then tasks without a priority, tasks of
// the same priority in the order they came; each subtree right below
// its parent. The done file and the archive stay as they were written.

// arrangedRaws arranges the lines as the named context's tasks and
// returns them in their new order, failing if a task isn't numbered
// where it is.
func arrangedRaws(t *testing.T, name string, lines ...string) []string {
	t.Helper()
	c := &Context{Name: name, Tasks: tasksOf(t, lines...)}
	c.Arrange()
	out := make([]string, len(c.Tasks))
	for i, task := range c.Tasks {
		if task.Line != i {
			t.Errorf("%q is at %d, numbered %d", task.Raw, i, task.Line)
		}
		out[i] = task.Raw
	}
	return out
}

func TestArrange_TheTopLevelInPriorityOrder(t *testing.T) {
	cases := []struct {
		name        string
		lines, want []string
	}{
		{"Brice's case: the (A) task first at once",
			[]string{"(C) write the report", "call the bank", "(A) pay the rent", "(C) book the dentist"},
			[]string{"(A) pay the rent", "(C) write the report", "(C) book the dentist", "call the bank"}},
		{"(A) to (Z), then none",
			[]string{"none", "(Z) z", "(B) b", "(A) a"},
			[]string{"(A) a", "(B) b", "(Z) z", "none"}},
		{"in order already: as it was",
			[]string{"(A) a", "(A) another", "(B) b", "plain", "another plain"},
			[]string{"(A) a", "(A) another", "(B) b", "plain", "another plain"}},
		{"each subtree under its parent, moving with it",
			[]string{
				"Pack the van",
				"Plan the launch id:1",
				"(B) Book the venue p:1 id:2",
				"Call three venues p:2",
				"(A) Pay the deposit id:3",
				"Transfer the money p:3",
				"Write the announcement p:1",
			},
			[]string{
				"(A) Pay the deposit id:3",
				"Transfer the money p:3",
				"Pack the van",
				"Plan the launch id:1",
				"(B) Book the venue p:1 id:2",
				"Call three venues p:2",
				"Write the announcement p:1",
			}},
		{"a subtask's priority doesn't lift its parent",
			[]string{"(C) other", "parent id:1", "(A) urgent p:1"},
			[]string{"(C) other", "parent id:1", "(A) urgent p:1"}},
		{"a task at the top level for a broken link takes its place by priority",
			[]string{"other", "(B) lost p:9"},
			[]string{"(B) lost p:9", "other"}},
		{"completed lines by their priority, as any other line",
			[]string{"plain", "x 2026-01-03 2026-01-01 done plain", "x (B) 2026-01-03 done b", "(C) c"},
			[]string{"x (B) 2026-01-03 done b", "(C) c", "plain", "x 2026-01-03 2026-01-01 done plain"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := arrangedRaws(t, "work", tc.lines...); !slices.Equal(got, tc.want) {
				t.Errorf("arranged:\n  %q\nwant:\n  %q", got, tc.want)
			}
		})
	}
}

// Tasks of the same priority keep the order they came in, at the top
// level and among a parent's subtasks. The lists are longer than twelve
// tasks: up to that length Go's unstable sort is an insertion sort,
// which is stable, and wouldn't tell.
func TestArrange_EqualPrioritiesKeepTheirOrder(t *testing.T) {
	var lines []string
	for i := range 40 {
		lines = append(lines, fmt.Sprintf("(%c) task %02d", "ABZ"[i%3], i))
		lines = append(lines, fmt.Sprintf("plain %02d", i))
	}
	lines = append(lines, "parent id:1")
	for i := range 40 {
		lines = append(lines, fmt.Sprintf("(%c) sub %02d p:1", "BA"[i%2], i))
	}
	c := &Context{Name: "work", Tasks: tasksOf(t, lines...)}
	c.Arrange()

	// The two levels, in the arranged list's order: the subtasks are
	// the lines naming p:1, right below their parent.
	var top, subs []*Task
	for _, task := range c.Tasks {
		if len(task.ParentIDs()) > 0 {
			subs = append(subs, task)
		} else {
			top = append(top, task)
		}
	}
	at := slices.IndexFunc(c.Tasks, func(task *Task) bool { return task.Raw == "parent id:1" })
	if len(c.Tasks) != len(lines) || at < 0 || !slices.Equal(c.Tasks[at+1:at+1+len(subs)], subs) {
		t.Fatal("the subtasks aren't right below their parent")
	}
	for _, level := range [][]*Task{top, subs} {
		for k := 1; k < len(level); k++ {
			a, b := level[k-1], level[k]
			c := comparePriority(a.Priority, b.Priority)
			if c > 0 || c == 0 && slices.Index(lines, a.Raw) > slices.Index(lines, b.Raw) {
				t.Fatalf("%q arranged before %q", a.Raw, b.Raw)
			}
		}
	}
}

// The done file and the archive collect tasks from every context: they
// are only numbered, in the order they were written.
func TestArrange_TheDoneFileAndTheArchiveAsWritten(t *testing.T) {
	lines := []string{
		"x 2026-01-03 plain context:work",
		"x (A) 2026-01-02 urgent context:work",
		"(C) deleted archived-from:home deleted-on:2026-01-04",
		"x (B) 2026-01-01 parent id:1 context:work",
		"x 2026-01-01 child p:1 context:work",
	}
	for _, name := range []string{DoneContextName, ArchiveContextName} {
		if got := arrangedRaws(t, name, lines...); !slices.Equal(got, lines) {
			t.Errorf("%s arranged:\n  %q\nwant it as written:\n  %q", name, got, lines)
		}
	}
}

// A task added with a priority lands at its place, after the tasks of
// its priority, and is saved there: nothing else moves.
func TestAddTask_LandsAtItsPriority(t *testing.T) {
	repo := newFakeRepo()
	repo.files["work"] = tasksOf(t, "(A) a", "(B) b id:1", "sub p:1", "(C) c", "plain")
	c, _ := repo.Context("work")
	added := mustTask(t, "(B) 2026-01-01 new")
	if err := c.AddTask(added); err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, task := range repo.files["work"] {
		got = append(got, task.Raw)
	}
	want := []string{"(A) a", "(B) b id:1", "sub p:1", "(B) 2026-01-01 new", "(C) c", "plain"}
	if !slices.Equal(got, want) {
		t.Errorf("saved:\n  %q\nwant:\n  %q", got, want)
	}
	if added.Line != 3 || c.Tasks[3] != added {
		t.Errorf("the task added is numbered %d, want 3, where it is", added.Line)
	}
}

// A priority change in the done file or the archive changes the task's
// line and nothing else: those lists keep the order they were written
// in, as arranging leaves them.
func TestPriorityChange_TheDoneFileAndTheArchiveKeepTheirOrder(t *testing.T) {
	lines := []string{
		"x 2026-01-03 plain context:work",
		"x (A) 2026-01-02 urgent context:work",
		"(C) 2026-01-01 deleted archived-from:home deleted-on:2026-01-04",
		"x (B) 2026-01-01 b context:work",
	}
	for _, name := range []string{DoneContextName, ArchiveContextName} {
		for _, change := range []struct {
			label string
			do    func(c *Context) (*Task, *Task, error)
			at    int // the line changed
			want  string
		}{
			{"priority 0 A", func(c *Context) (*Task, *Task, error) { return c.SetPriority("0", "A") }, 0, "x (A) 2026-01-03 plain context:work"},
			{"up 0", func(c *Context) (*Task, *Task, error) { return c.IncreasePriority("0") }, 0, "x (C) 2026-01-03 plain context:work"},
			{"down 1", func(c *Context) (*Task, *Task, error) { return c.DecreasePriority("1") }, 1, "x (B) 2026-01-02 urgent context:work"},
		} {
			repo := newFakeRepo()
			repo.files[name] = tasksOf(t, lines...)
			c, _ := repo.Context(name)
			if _, _, err := change.do(c); err != nil {
				t.Fatalf("%s in %s: %v", change.label, name, err)
			}
			want := slices.Clone(lines)
			want[change.at] = change.want
			var got []string
			for _, task := range repo.files[name] {
				got = append(got, task.Raw)
			}
			if !slices.Equal(got, want) {
				t.Errorf("%s in %s saved:\n  %q\nwant:\n  %q", change.label, name, got, want)
			}
		}
	}
}
