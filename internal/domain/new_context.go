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
