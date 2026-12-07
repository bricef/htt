package cli

import (
	"errors"
	"fmt"
	"strings"

	"github.com/bricef/htt/internal/domain"
)

// --context NAME: a todo command, or workon, acts on the context NAME
// names instead of the current one, without switching to it: the
// current context is a pointer the TUI and every other command follow,
// so a script or an agent that switched it would switch the user's.
// Only one command runs at a time, so they share the value;
// resetReplFlags clears it.
var todoContextName string

// contextFlag is a flag that takes a context's name, spaces around it
// trimmed, and refuses an empty one: an empty --context would read as
// none, and act on the current context.
type contextFlag struct{ value *string }

func (f contextFlag) String() string {
	if f.value == nil { // pflag's zero value, for its help
		return ""
	}
	return *f.value
}

func (f contextFlag) Set(s string) error {
	s = strings.TrimSpace(s)
	if s == "" {
		return errors.New("give a context's name; not empty")
	}
	*f.value = s
	return nil
}

func (f contextFlag) Type() string { return "string" }

// todoContext loads the context a command acts on: the one --context
// names (contextNamed), or else the current context.
func todoContext() (*domain.Context, error) {
	if todoContextName == "" {
		ctx, err := repo().CurrentContext()
		if err != nil {
			return nil, fmt.Errorf("load current context: %w", err)
		}
		return ctx, nil
	}
	name, err := contextNamed(repo(), todoContextName)
	if err != nil {
		return nil, fmt.Errorf("--context: %w", err)
	}
	ctx, err := repo().Context(name)
	if err != nil {
		return nil, fmt.Errorf("load context %s: %w", name, err)
	}
	return ctx, nil
}

// contextNamed is the name of the existing context name names, by the
// rule htt todo context, add-to and move name contexts by
// (domain.ContextTarget): done and archive, in any case, are htt's own;
// any other name, trimmed and made a file name, is the context of that
// name, compared regardless of case, as macOS's and Windows' file
// systems compare them. The contexts are the store's listing, never a
// lookup of another case, and the current context, which has no file
// until its first task. It never makes a context: a name no context has
// is an error naming the command that makes one, and a name with no
// letter or digit is refused as ContextTarget refuses it.
//
// The listing is read before the command's own transaction: a name
// resolved then names a context that is still there when the command
// acts, as htt never removes one.
func contextNamed(r domain.Repository, name string) (string, error) {
	names, err := r.ContextNames()
	if err != nil {
		return "", fmt.Errorf("list contexts: %w", err)
	}
	current, err := r.CurrentContextName()
	if err != nil {
		return "", fmt.Errorf("read the current context: %w", err)
	}
	found, exists, err := domain.ContextTarget(append(names, current), name)
	if err != nil {
		return "", err
	}
	if !exists {
		return "", fmt.Errorf("no context named %q; htt todo context %s makes one", strings.TrimSpace(name), found)
	}
	return found, nil
}

// noContextFlag refuses --context for a command it doesn't apply to,
// saying why.
func noContextFlag(why string) error {
	if todoContextName == "" {
		return nil
	}
	return fmt.Errorf("--context doesn't apply here: %s", why)
}

func init() {
	TodoCommand.PersistentFlags().Var(contextFlag{&todoContextName}, "context",
		"Act on the context `NAME` instead of the current one, without switching to it")
	Begin.Flags().Var(contextFlag{&todoContextName}, "context",
		"Log a task of the context `NAME` instead of the current one, without switching to it")
}
