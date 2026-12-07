package domain

import (
	"errors"
	"fmt"
	"slices"
	"strings"
)

// Making a context: the TUI's c. A context is its file, so a new one
// is a file with no tasks in it, which makes it a tab at once, where
// pointing at a name (SetCurrent, `htt todo context NAME`) makes no
// file until a task is added.

// ErrReservedContextName is a new context named as one of htt's own
// lists, done or archive, in any case of it: on macOS's and Windows'
// default file systems, Done is done's file.
var ErrReservedContextName = errors.New("htt keeps its own tasks under that name")

// NewContextName is the name a new context called name is stored by:
// name without the spaces around it, made a file name
// (ContextFileName). A name with no letter or digit (nothing but
// characters that become underscores) is ErrInvalidContextName, and
// done or archive, in any case, ErrReservedContextName.
func NewContextName(name string) (string, error) {
	stored := ContextFileName(strings.TrimSpace(name))
	if strings.Trim(stored, "_") == "" {
		return "", fmt.Errorf("%w: %q has no letter or digit", ErrInvalidContextName, name)
	}
	if own, ok := OwnContextName(name); ok {
		return "", fmt.Errorf("%w: %s is %s", ErrReservedContextName, stored, own)
	}
	return stored, nil
}

// OwnContextName reports whether name, trimmed and stored as
// NewContextName stores it, is one of htt's own files, done or archive,
// in any case, and which. They can be switched to, but no context is
// made under their names.
func OwnContextName(name string) (string, bool) {
	stored := ContextFileName(strings.TrimSpace(name))
	for _, own := range []string{DoneContextName, ArchiveContextName} {
		if strings.EqualFold(stored, own) {
			return own, true
		}
	}
	return "", false
}

// CreateContext makes a context called name, stored by NewContextName's
// name for it, with an empty file, and makes it the current context:
// one transaction (Repository.Transact). When a context of that name is
// there already, compared regardless of case (Work is work's file on
// macOS and Windows), it is made the current context and nothing is
// saved; existed says so. stored is the context's name as stored: the
// one there already, when it is. A name NewContextName refuses changes
// nothing.
//
// The context's file is read in the transaction before it's saved, so
// a context made meanwhile by another program is seen, and one that
// holds tasks is never saved over.
func CreateContext(r Repository, name string) (stored string, existed bool, err error) {
	wanted, err := NewContextName(name)
	if err != nil {
		return "", false, err
	}
	err = r.Transact(func(tx Repository) error {
		stored, existed = wanted, false
		names, err := tx.ContextNames()
		if err != nil {
			return err
		}
		if found, ok := sameContextName(names, wanted); ok {
			stored, existed = found, true
		} else {
			ctx, err := tx.Context(wanted)
			if err != nil {
				return err
			}
			if existed = len(ctx.Tasks) > 0; !existed {
				if err := tx.Save(ctx); err != nil {
					return err
				}
			}
		}
		return tx.SetCurrent(stored)
	})
	if err != nil {
		return "", false, err
	}
	return stored, existed, nil
}

// ContextTarget is the context a task sent to the context called typed
// goes to (the TUI's m), among the contexts names lists, by the rule
// the TUI's c names contexts by:
//   - done or archive, in any case: htt's own file of that name;
//   - a context names lists, compared regardless of case (Work is
//     work's file on macOS and Windows), its spaces trimmed and made a
//     file name as NewContextName makes it: that context, by its own
//     name, itself first, else the first in another case;
//   - any other name: NewContextName's name for it, a new context, or
//     its refusal (ErrInvalidContextName).
//
// exists says whether it's htt's own file or a context names lists.
// names is a listing (Repository.ContextNames): a move reads it inside
// its transaction (Context.MoveToTarget), so a context another htt made
// meanwhile is found; a view previewing what typing would do can list
// them once.
func ContextTarget(names []string, typed string) (name string, exists bool, err error) {
	if own, ok := OwnContextName(typed); ok {
		return own, true, nil
	}
	if found, ok := sameContextName(names, ContextFileName(strings.TrimSpace(typed))); ok {
		return found, true, nil
	}
	name, err = NewContextName(typed)
	if err != nil {
		return "", false, err
	}
	return name, false, nil
}

// MovesToDone reports whether a task sent to the context called typed
// goes to the done file: done in any case, spaces around it aside, as
// ContextTarget names it. Such a task is completed, as `htt todo do` and
// the TUI's x complete it, rather than moved (Brice's decision,
// 2026-12-07: "moving to done should have the same semantics as 'x'"):
// the CLI's move and the TUI's m ask this before they move it.
func MovesToDone(typed string) bool {
	own, ok := OwnContextName(typed)
	return ok && own == DoneContextName
}

// TransactTarget runs body as one transaction of r
// (Repository.Transact) on the context ContextTarget names for typed
// among the contexts the transaction lists, loaded in it (`htt todo
// add-to`): a context another htt made meanwhile, in another case, is
// the one body gets. Since body may run more than once, it decides from
// the context alone; the persistent methods it calls on it are part of
// the transaction. A name ContextTarget refuses changes nothing, body
// not run. Afterwards the context, returned, is r's, holding what body
// left it, as a context r loaded would.
func TransactTarget(r Repository, typed string, body func(c *Context) error) (*Context, error) {
	var ctx *Context
	err := r.Transact(func(tx Repository) error {
		names, err := tx.ContextNames()
		if err != nil {
			return err
		}
		name, _, err := ContextTarget(names, typed)
		if err != nil {
			return err
		}
		if ctx, err = tx.Context(name); err != nil {
			return err
		}
		return body(ctx)
	})
	if err != nil {
		return nil, err
	}
	ctx.repo = r
	return ctx, nil
}

// sameContextName finds name among names: itself, or else the first
// that differs from it only in case.
func sameContextName(names []string, name string) (string, bool) {
	if slices.Contains(names, name) {
		return name, true
	}
	for _, n := range names {
		if strings.EqualFold(n, name) {
			return n, true
		}
	}
	return "", false
}
