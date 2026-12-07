package e2e

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// Moving a task into done completes it, as `htt todo do` does
// (docs/plans/complete/2026-12-07-move-to-done.md): `htt todo move N
// done` runs do's own code.

// lockFile is the lock htt makes in the data directory for its first
// change, a refused one too.
const lockFile = ".htt.lock"

// dataState is everything in the data directory, but the entries named
// in without: each entry's path, by the names the directory lists
// (never a lookup in another case, which a case-insensitive file system
// answers), its kind and permissions, and a file's contents. The .bak
// files and the lock are part of it.
func (e *env) dataState(without ...string) string {
	e.t.Helper()
	var b strings.Builder
	err := filepath.WalkDir(e.dataDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(e.dataDir, path)
		if err != nil {
			return err
		}
		if slices.Contains(without, filepath.ToSlash(rel)) {
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		fmt.Fprintf(&b, "== %s %s\n", filepath.ToSlash(rel), info.Mode())
		if d.Type().IsRegular() {
			content, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			b.Write(content)
		}
		return nil
	})
	if err != nil {
		e.t.Fatalf("read the data directory: %v", err)
	}
	return b.String()
}

// sameAsDo runs `htt todo do` with doArgs in one data directory and
// `htt todo move` with moveArgs in another, both seeded by seed, and
// checks the two leave the directories, the output and the exit code
// the same. It returns do's run, for the caller to check that it did
// what it should.
func sameAsDo(t *testing.T, seed func(e *env), doArgs, moveArgs []string) runResult {
	t.Helper()
	did, moved := newEnv(t), newEnv(t)
	seed(did)
	seed(moved)
	if did.dataState() != moved.dataState() {
		t.Fatal("the two data directories were seeded differently")
	}
	d := did.run(append([]string{"todo", "do"}, doArgs...)...)
	m := moved.run(append([]string{"todo", "move"}, moveArgs...)...)
	assertEqual(t, "stdout, do vs move", m.stdout, d.stdout)
	assertEqual(t, "stderr, do vs move", m.stderr, d.stderr)
	if m.exitCode != d.exitCode {
		t.Errorf("exit: move %d, do %d", m.exitCode, d.exitCode)
	}
	if got, want := moved.dataState(), did.dataState(); got != want {
		t.Errorf("the data directory after move:\n%s\nafter do:\n%s", got, want)
	}
	return d
}

func TestMoveToDone_IsDo(t *testing.T) {
	d := today()
	launch := func(e *env) { e.writeData("todo.txt", launchTodo) }
	cases := []struct {
		name           string
		seed           func(e *env)
		doArgs, mvArgs []string
		exit           int
		says           string // in do's stdout, or its stderr when it fails
	}{
		{"a plain task", launch, []string{"4"}, []string{"4", "done"},
			0, "Completed: x " + d + " Pack the van context:todo\n"},
		{"a task whose subtasks are done", func(e *env) {
			e.writeData("todo.txt", "Plan id:1\nx 2026-01-01 Book p:1\nOther\n")
			e.writeData("done.txt", "x 2026-01-01 Write p:1 context:todo\n")
		}, []string{"0"}, []string{"0", "done"},
			0, "Completed: x " + d + " Plan id:1 context:todo\n"},
		{"open subtasks, --leave-subtasks", launch,
			[]string{"0", "--leave-subtasks"}, []string{"0", "done", "--leave-subtasks"},
			0, "Completed: x (A) " + d + " Plan the launch +work id:1 context:todo\n"},
		{"open subtasks, --with-subtasks", launch,
			[]string{"--with-subtasks", "0"}, []string{"--with-subtasks", "0", "done"},
			0, "Completed: x " + d + " Call three venues p:2 context:todo\n"},
		{"open subtasks, no flag and no terminal", launch, []string{"0"}, []string{"0", "done"},
			1, "task 0 has 3 open subtasks, and there's no terminal to ask on: give --leave-subtasks"},
		{"both flags", launch,
			[]string{"0", "--leave-subtasks", "--with-subtasks"}, []string{"0", "done", "--leave-subtasks", "--with-subtasks"},
			1, "--leave-subtasks and --with-subtasks exclude each other"},
		{"a subtask", launch, []string{"3"}, []string{"3", "done"},
			0, "Completed: x " + d + " Call three venues p:2 context:todo\n"},
		{"--expect after the numbers shifted", func(e *env) {
			// Listed as launchTodo, then another htt put a task above.
			e.writeData("todo.txt", "(A) Zed\n"+launchTodo)
		}, []string{"4", "--expect", "Pack the van"}, []string{"4", "done", "--expect", "Pack the van"},
			0, "Completed: x " + d + " Pack the van context:todo\n"},
		{"--expect naming a task that went", launch,
			[]string{"4", "--expect", "Paint the van"}, []string{"4", "done", "--expect", "Paint the van"},
			1, `task 4 isn't "Paint the van"`},
		{"--context", func(e *env) {
			e.writeData("todo.txt", "at home\n")
			e.writeData("work.txt", launchTodo)
		}, []string{"--context", "Work", "1"}, []string{"--context", "Work", "1", "done"},
			0, "Completed: x " + d + " Write the announcement p:1 +work context:work\n"},
		{"Done", launch, []string{"4"}, []string{"4", "Done"},
			0, "Completed: x " + d + " Pack the van context:todo\n"},
		{"' DONE '", launch, []string{"4"}, []string{"4", " DONE "},
			0, "Completed: x " + d + " Pack the van context:todo\n"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			r := sameAsDo(t, c.seed, c.doArgs, c.mvArgs)
			out := r.stdout
			if c.exit != 0 {
				out = r.stderr
			}
			if r.exitCode != c.exit || !strings.Contains(out, c.says) {
				t.Errorf("do: exit %d, stdout %q, stderr %q; want exit %d saying %q", r.exitCode, r.stdout, r.stderr, c.exit, c.says)
			}
		})
	}
}

// A task already completed goes into done as it is, rather than being
// completed again: its dates and annotations kept (the archive's
// too, so a done task deleted to the archive is restored as it was),
// and context: added, naming the context it came from, only when it has
// none. It goes alone, without the question about open subtasks, which
// stay where they are, naming it; --with-subtasks completes them and
// takes them along. It says it moved, as a move does.
func TestMoveToDone_ACompletedTaskGoesAsItIs(t *testing.T) {
	d := today()
	cases := []struct {
		name        string
		file, lines string // the file it's in, and its lines
		args        []string
		stdout      string
		done, left  string // done.txt and the file after
	}{
		{"its context kept", "todo.txt", "x 2026-01-02 2026-01-01 Old context:work\nOther\n",
			[]string{"todo", "move", "0", "done"},
			"Moved x 2026-01-02 2026-01-01 Old context:work from todo to done.\n",
			"x 2026-01-02 2026-01-01 Old context:work\n", "Other\n"},
		{"no context: gets its own", "todo.txt", "Other\nx 2026-01-02 Old +money\n",
			[]string{"todo", "move", "1", "Done"},
			"Moved x 2026-01-02 Old +money context:todo from todo to done.\n",
			"x 2026-01-02 Old +money context:todo\n", "Other\n"},
		{"restored from the archive", "archive.txt", "x 2026-01-02 Restored context:work archived-from:done deleted-on:2026-03-01\nopen archived-from:todo deleted-on:2026-03-01\n",
			[]string{"todo", "move", "--context", "archive", "0", "done"},
			"Moved x 2026-01-02 Restored context:work archived-from:done deleted-on:2026-03-01 from archive to done.\n",
			"x 2026-01-02 Restored context:work archived-from:done deleted-on:2026-03-01\n",
			"open archived-from:todo deleted-on:2026-03-01\n"},
		{"its subtasks stay, with no terminal and no flag", "todo.txt", "x 2026-01-05 Plan id:1\nBook p:1\nx 2026-01-06 Call p:1\nOther\n",
			[]string{"todo", "move", "0", "done"},
			"Moved x 2026-01-05 Plan id:1 context:todo from todo to done.\n",
			"x 2026-01-05 Plan id:1 context:todo\n", "Book p:1\nx 2026-01-06 Call p:1\nOther\n"},
		{"--with-subtasks completes the open ones too", "todo.txt", "x 2026-01-05 Plan id:1\nBook p:1\nx 2026-01-06 Call p:1\nOther\n",
			[]string{"todo", "move", "0", "done", "--with-subtasks"},
			"Moved x 2026-01-05 Plan id:1 context:todo from todo to done.\nCompleted: x " + d + " Book p:1 context:todo\n",
			"x 2026-01-05 Plan id:1 context:todo\nx " + d + " Book p:1 context:todo\n", "x 2026-01-06 Call p:1\nOther\n"},
		{"--expect after the numbers shifted", "todo.txt", "(A) Zed\nx 2026-01-02 Old\n",
			[]string{"todo", "move", "0", "done", "--expect", "x 2026-01-02 Old"},
			"Moved x 2026-01-02 Old context:todo from todo to done.\n",
			"x 2026-01-02 Old context:todo\n", "(A) Zed\n"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			e := newEnv(t)
			e.writeData(c.file, c.lines)
			r := e.mustRun(c.args...)
			assertEqual(t, "stdout", r.stdout, c.stdout)
			assertEqual(t, "stderr", r.stderr, "")
			assertEqual(t, "done.txt", e.readData("done.txt"), c.done)
			assertEqual(t, c.file, e.readData(c.file), c.left)
		})
	}

	// do, by contrast, completes it again, as it always has.
	e := newEnv(t)
	e.writeData("todo.txt", "x 2026-01-02 2026-01-01 Old context:work\n")
	r := e.mustRun("todo", "do", "0")
	assertEqual(t, "do: stdout", r.stdout, "Completed: x "+d+" 2026-01-01 Old context:todo\n")
}

// From the done file itself, done is the task's own context: refused,
// as a move to its own context is, flags or not.
func TestMoveToDone_FromDoneIsRefused(t *testing.T) {
	e := newEnv(t)
	e.writeData("done.txt", "x 2026-01-02 Plan context:todo\n")
	before := e.dataState(lockFile)
	for _, args := range [][]string{
		{"todo", "move", "--context", "done", "0", "done"},
		{"todo", "move", "--context", "done", "0", "Done", "--with-subtasks"},
	} {
		r := e.run(args...)
		assertEqual(t, strings.Join(args, " ")+": stderr", r.stderr,
			"❌ move task: cannot move task to its current context \"done\"\n")
	}
	if after := e.dataState(lockFile); after != before {
		t.Errorf("the data directory changed:\n%s", after)
	}
}

// --leave-subtasks and --with-subtasks are for a move into done: with
// another target they're refused, nothing changed.
func TestMoveToDone_TheFlagsAreForDoneOnly(t *testing.T) {
	for _, target := range []string{"work", "archive", "todo"} {
		for _, flag := range []string{"--leave-subtasks", "--with-subtasks"} {
			t.Run(target+" "+flag, func(t *testing.T) {
				e := newEnv(t)
				e.writeData("todo.txt", launchTodo)
				e.writeData("work.txt", "in work\n")
				before := e.dataState()
				r := e.run("todo", "move", "0", target, flag)
				assertEqual(t, "stderr", r.stderr,
					"❌ --leave-subtasks and --with-subtasks are for a move into done, which completes the task as htt todo do does\n")
				if r.exitCode == 0 {
					t.Error("exit 0")
				}
				if e.dataState() != before {
					t.Errorf("the data directory changed:\n%s", e.dataState())
				}
			})
		}
	}
}

// Moving into the archive is as it was: the task and its subtasks go
// as they are.
func TestMoveToDone_TheArchiveIsUnchanged(t *testing.T) {
	e := newEnv(t)
	e.writeData("todo.txt", launchTodo)
	r := e.mustRun("todo", "move", "2", "Archive")
	assertEqual(t, "stdout", r.stdout,
		"Moved Book the venue p:1 id:2 from todo to archive.\nMoved Call three venues p:2 from todo to archive.\n")
	assertEqual(t, "archive.txt", e.readData("archive.txt"), "Book the venue p:1 id:2\nCall three venues p:2\n")
	assertEqual(t, "todo.txt", e.readData("todo.txt"),
		"(A) Plan the launch +work id:1\nWrite the announcement p:1 +work\nPack the van\n")
	if got := e.dataFilesNamed("done.txt"); len(got) != 0 {
		t.Errorf("done.txt was made: %q", got)
	}
}

// A task moved into done moves back out as one completed with do does:
// it links up again in the context it came from.
func TestMoveToDone_AndBackLinksUp(t *testing.T) {
	e := newEnv(t)
	d := today()
	e.writeData("todo.txt", "Plan id:1\nWrite p:1\nOther\n")
	e.mustRun("todo", "move", "0", "done", "--leave-subtasks")
	assertEqual(t, "done.txt", e.readData("done.txt"), "x "+d+" Plan id:1 context:todo\n")

	r := e.mustRun("todo", "move", "--context", "done", "0", "todo")
	assertEqual(t, "move back: stdout", r.stdout, "Moved x "+d+" Plan id:1 context:todo from done to todo.\n")
	assertEqual(t, "todo.txt", e.readData("todo.txt"), "Other\nx "+d+" Plan id:1 context:todo\nWrite p:1\n")
	assertEqual(t, "done.txt", e.readData("done.txt"), "")
}

// The agent guide (htt help agents) says a move into done completes an
// open task, as do does, and needs do's answer about open subtasks, and
// that a task already completed moves as it is.
func TestMoveToDone_TheAgentGuideSaysSo(t *testing.T) {
	guide := strings.Join(strings.Fields(repoText(t, "docs/agents.md")), " ")
	for _, want := range []string{
		"Moving an open task to `done` completes it, exactly as `do` does",
		"a task already completed moves there as it is",
		"`do` (or `move` to `done`) on a task with open subtasks needs `--leave-subtasks`",
	} {
		if !strings.Contains(guide, want) {
			t.Errorf("the agent guide should say %q", want)
		}
	}
}

// The help says what a move into done does.
func TestMoveToDone_Help(t *testing.T) {
	e := newEnv(t)
	move := e.mustRun("todo", "move", "--help").stdout
	for _, want := range []string{"completes it", "htt todo do", "--leave-subtasks", "--with-subtasks", "already completed goes as it is"} {
		if !strings.Contains(move, want) {
			t.Errorf("move's help should say %q:\n%s", want, move)
		}
	}
}
