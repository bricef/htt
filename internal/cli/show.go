package cli

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/bricef/htt/internal/domain"
	"github.com/spf13/cobra"
)

var (
	showSortKey string
	showFilters []string
	showFlat    bool
)

var show = &cobra.Command{
	Use:     "show",
	Aliases: []string{"s", "ls", "l"},
	Short:   "Show the current tasklist.",
	Long: `Show the current tasklist.

With no flags, tasks are listed in the list's order, the order htt
writes the file in: by priority, (A) first, then tasks without one,
tasks of a priority in the order they came; each subtask indented
under its parent, two spaces a level, after its number. A task whose
parent was completed (it names a task in the done file) shows at the
top level, marked "(parent done)". The id: and p: tags that link them
stay in the lines, as in the file.

--flat lists the tasks as they are, without indenting them. --sort and
--filter narrow and reorder the list instead, also without indenting:
the tags still say what belongs to what.

  --sort KEY      priority, created or due. Prefix with - to reverse
                  (-created lists the newest first). Tasks with no
                  created date or no due date stay at the bottom in
                  either direction.
  --filter EXPR   overdue, due-soon (due in the next 7 days), no-due,
                  has-tag:NAME (matches @NAME, +NAME or #NAME; write
                  has-tag:+NAME for one kind only) or priority:A|B|C.
                  Repeat the flag to combine filters: a task must
                  match all of them.

The number beside each task is its position in the full list, not in
the view, so "htt todo do 3" or "htt todo delete 3" still targets the
task you see however the view is sorted.

Examples:
  htt todo show --sort -created
  htt todo show --filter overdue --sort due
  htt todo show --filter priority:A --filter due-soon`,
	RunE: func(cmd *cobra.Command, args []string) error {
		ctx, err := todoContext()
		if err != nil {
			return err
		}
		if showSortKey == "" && len(showFilters) == 0 {
			printContext(ctx, showFlat)
			return nil
		}
		view, err := buildView(ctx, showSortKey, showFilters, time.Now())
		if err != nil {
			return err
		}
		printView(ctx, view)
		return nil
	},
}

func init() {
	show.Flags().StringVar(&showSortKey, "sort", "",
		"Order by priority, created or due; prefix with - to reverse")
	show.Flags().StringSliceVar(&showFilters, "filter", nil,
		"Keep only tasks matching: overdue, due-soon, no-due, has-tag:NAME, priority:A|B|C (repeatable)")
	show.Flags().BoolVar(&showFlat, "flat", false, "List the tasks without indenting subtasks under their parents")
}

// printContext prints ctx's tasks with their numbers: as a tree, each
// subtask indented two spaces a level after its number and a task whose
// parent is in the done file marked "(parent done)", or, flat, as the
// plain list. The done file and the archive are always flat. A done
// file htt can't read (its warning is on stderr) leaves the tree
// without done marks.
func printContext(ctx *domain.Context, flat bool) {
	if len(ctx.Tasks) == 0 {
		fmt.Printf("(%s): Context is empty.\n", ctx.ConsoleString())
		return
	}
	tree, err := ctx.Tree()
	if err != nil {
		tree = domain.NewTree(ctx.Tasks, nil)
	}
	fmt.Println()
	for _, n := range tree.Order() {
		indent, mark := strings.Repeat("  ", n.Depth), ""
		if n.DoneParent {
			mark = "  (parent done)"
		}
		if flat {
			indent, mark = "", ""
		}
		fmt.Printf("%3d %s%s%s\n", n.Index, indent, n.Task.ConsoleString(), mark)
	}
	fmt.Println()
	fmt.Printf("(%s): %d tasks\n", ctx.ConsoleString(), len(ctx.Tasks))
}

// buildView returns the tasks in ctx that match every filter
// expression, ordered by sortKey (file order when sortKey is empty).
// ctx.Tasks is left untouched. The tasks keep their Line, which is
// what printView shows as each task's index.
func buildView(ctx *domain.Context, sortKey string, filters []string, now time.Time) ([]*domain.Task, error) {
	var compare func(a, b *domain.Task) int
	if sortKey != "" {
		c, err := parseSortKey(sortKey)
		if err != nil {
			return nil, err
		}
		compare = c
	}

	predicates := make([]func(*domain.Task) bool, 0, len(filters))
	for _, expr := range filters {
		p, err := parseFilter(expr, now)
		if err != nil {
			return nil, err
		}
		predicates = append(predicates, p)
	}

	view := ctx.Search(func(t *domain.Task) bool {
		for _, p := range predicates {
			if !p(t) {
				return false
			}
		}
		return true
	})
	if compare != nil {
		slices.SortStableFunc(view, compare)
	}
	return view, nil
}

// printView renders a view in the same row format as Context.Show,
// with a footer saying how much of the list the view covers.
func printView(ctx *domain.Context, view []*domain.Task) {
	if len(ctx.Tasks) == 0 {
		printContext(ctx, true)
		return
	}
	if len(view) == 0 {
		fmt.Printf("(%s): No tasks matched query.\n", ctx.ConsoleString())
		return
	}
	fmt.Println()
	for _, t := range view {
		fmt.Printf("%3d %s\n", t.Line, t.ConsoleString())
	}
	fmt.Println()
	fmt.Printf("(%s): %d of %d tasks shown.\n", ctx.ConsoleString(), len(view), len(ctx.Tasks))
}

// sortAxis is one --sort key. has reports whether a task carries a
// value on the axis; compare orders two tasks that both do.
type sortAxis struct {
	has     func(*domain.Task) bool
	compare func(a, b *domain.Task) int
}

var sortAxes = map[string]sortAxis{
	// No priority ranks below C, as in the list's own order
	// (domain.NewTree). Every task has a value on this axis, so
	// -priority puts unprioritised tasks first.
	"priority": {
		has: func(*domain.Task) bool { return true },
		compare: func(a, b *domain.Task) int {
			return strings.Compare(priorityRank(a.Priority), priorityRank(b.Priority))
		},
	},
	"created": {
		has: func(t *domain.Task) bool { return !t.CreatedOn.IsZero() },
		compare: func(a, b *domain.Task) int {
			return a.CreatedOn.Compare(b.CreatedOn)
		},
	},
	"due": {
		has: func(t *domain.Task) bool {
			_, ok := t.Due()
			return ok
		},
		compare: func(a, b *domain.Task) int {
			ad, _ := a.Due()
			bd, _ := b.Due()
			return ad.Compare(bd)
		},
	},
}

// parseSortKey resolves a --sort value into a comparator for
// slices.SortStableFunc. A leading "-" reverses the order of tasks
// that have a value; tasks without one sort last in both directions,
// so "-due" lists the furthest deadline first and still leaves
// undated tasks at the bottom.
func parseSortKey(key string) (func(a, b *domain.Task) int, error) {
	name, descending := strings.CutPrefix(key, "-")
	axis, ok := sortAxes[name]
	if !ok {
		return nil, fmt.Errorf("invalid --sort %q (want priority, created or due, optionally prefixed with -)", key)
	}
	return func(a, b *domain.Task) int {
		aHas, bHas := axis.has(a), axis.has(b)
		switch {
		case aHas && bHas:
			if descending {
				return axis.compare(b, a)
			}
			return axis.compare(a, b)
		case aHas:
			return -1
		case bHas:
			return 1
		default:
			return 0
		}
	}, nil
}

// parseFilter resolves a --filter expression into a predicate (see
// domain.ParseFilter), wording an unknown expression as a flag error.
func parseFilter(expr string, now time.Time) (func(*domain.Task) bool, error) {
	f, err := domain.ParseFilter(expr, now)
	if errors.Is(err, domain.ErrUnknownFilter) {
		return nil, fmt.Errorf("invalid --filter %q (want overdue, due-soon, no-due, has-tag:NAME or priority:A|B|C)", expr)
	}
	return f, err
}

func priorityRank(p string) string {
	if p == "" {
		return "Z"
	}
	return p
}
