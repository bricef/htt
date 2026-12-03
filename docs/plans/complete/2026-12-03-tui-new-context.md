# TUI: create a new context

**Date:** 2026-12-03
**Status:** Complete (2026-12-03)

## Outcome

Built as planned on `feat/tui-new-context`: the plan, the feature
with its tests, these docs. The status lines read `Created context
NAME.`, `NAME already exists; switched to it.`, `done is htt's list
of completed tasks; pick another name.` (`Done is done, …` for another
case) and `"!!!" has no letter or digit (A-Z, a-z, 0-9) to name a
context by.`; a failure says what `failed` says for every action.
Beyond the plan:

- **A context the listing missed is never saved over.** The listing
  is a directory read the transaction's check doesn't cover, so the
  context's file is read inside the transaction and one holding tasks
  is taken as there already. A test with a repository whose listing
  misses everything pins it; no other test reached that guard.
- **The input's placeholder** reads "the new list's name", and the
  name input offers no tag completion.

**Mutations**, each made by hand and caught:

| Mutation | Caught by |
| --- | --- |
| no file created | `TestCreateContext_ANewNameIsSavedEmptyAndMadeCurrent`, `…WithFiles`; `TestNewContext_MakesItsFileAndTabAndPointsAtIt`; test/tui's `TestTUI_NewContext_MakesItsFileAndSwitchesToIt`; the e2e test |
| the pointer not set | those, and every test of an existing name |
| no reserved-name check | `TestNewContextName_RefusesHttsOwnAndNamesWithNoLetterOrDigit`, `TestCreateContext_ARefusedNameChangesNothing`, `TestNewContext_RefusesHttsOwnAndNamesWithNoLetterOrDigit` |
| an existing name saved over | `TestCreateContext_AnExistingNameIsMadeCurrentNotSaved`, `…AContextMadeUnderneathIsFoundNotEmptied`, `…WithFiles`; `TestNewContext_AnExistingNameSwitchesToIt` |
| a file the listing missed saved over | `TestCreateContext_AContextTheListingMissedIsntSavedOver` |
| another case of an existing name made again | `TestCreateContext_AnExistingNameIsMadeCurrentNotSaved/Work`, `…WithFiles`; `TestNewContext_AnExistingNameSwitchesToIt/Work` |
| the new tab appended, the tabs not listed afresh | `TestNewContext_MakesItsFileAndTabAndPointsAtIt`, every case of `TestNewContext_AnExistingNameSwitchesToIt` |
| no `c` key | every TUI test of the feature, test/tui's and the e2e test |

**Where the CLI differs**, left as it is (out of scope): `htt todo
context NAME` makes no file, so a context it names isn't a tab or in
`htt todo status` until its first task; it takes `done`, `archive`
and names of underscores alone; it doesn't trim the name (`work `
is `work_`); and it compares names as they are, so on Linux `Work`
beside `work` is a second context there.

## Motivation

The TUI's tabs are the context files in the data directory, and
nothing in it makes one. A new context today means leaving the TUI for
`htt todo context NAME` (which only moves the current-context pointer)
and then adding a task, since a context shows as a tab only once it
has a file. Brice asked for the ability to add a new context in the
TUI.

## Decisions captured

Defaults chosen for Brice in the brief (2026-12-03), and the choices
it left open:

1. **Key `c`, "new context".** It's free: neither htt's keymap nor
   the list's (`listKeys`) uses it. It opens the input at the bottom,
   as `n` does for a task, prompting `New context > `.

2. **The preview.** As you type, the line below shows the name htt
   will store, when that differs from what's typed: `weekend hacks!`
   shows `will be weekend_hacks_`. Nothing else is previewed; what
   Enter does is said on the status line.

3. **Enter:**
   - **A new name** creates the context with its empty file, and makes
     it the current context, as one transaction. The TUI shows its tab,
     empty, among the tabs at once, and says `Created context NAME.`
   - **A name that is an existing context** switches to that tab,
     setting the pointer as a tab switch does, and says `NAME already
     exists; switched to it.` The file isn't written.
   - **`done`, `archive`, or a name with no letter or digit** is
     refused on the status line, changing nothing; the input stays
     open with what was typed, to correct it.
   - **An empty input** closes it, doing nothing.

   `Esc` cancels. A failure (another htt busy with the files, a
   read-only directory) shows on the status line, as for any other
   action, and the input stays open to try again.

4. **The rule is the domain's**, so a later CLI change can share it:
   `domain.NewContextName(name)` is the name a new context would be
   stored by, or why it can't be; `domain.CreateContext(repo, name)`
   creates it (or finds it) and sets the pointer, inside one
   `Repository.Transact`. The empty file is the existing `Save` of a
   context with no tasks, through the transaction: no new writer, and
   nothing outside `internal/storage/transaction.go` writes.

5. **Choices the brief left open:**
   - **Spaces around the name are trimmed** before it's sanitised, as
     the task input trims a task: `work ` is `work`, not `work_`.
   - **"Sanitises to nothing" means no letter or digit.** Sanitising
     never empties a name (every other character becomes `_`), so a
     name of underscores alone, as `!!!` or `日本` give, is what the
     brief's "nothing" refuses.
   - **Names are compared regardless of case.** On macOS's and
     Windows' default file systems `Work.txt` is `work.txt`: saving an
     empty `Work` would empty `work`. So `Work` finds `work` and
     switches to it, and `Done` and `ARCHIVE` are refused as `done` and
     `archive` are. On Linux this means `Work` can't be made beside
     `work` from the TUI; the CLI still can.
   - **The file is read inside the transaction** before it's created,
     so a file another program makes meanwhile is seen by the check,
     and a context that already holds tasks is never saved over, even
     when the listing missed it.
   - **The tabs are listed again** after Enter, so a context another
     htt created since the TUI opened shows up too.

## Shape

- `internal/domain/new_context.go`: `ErrReservedContextName`,
  `NewContextName`, `CreateContext`.
- `internal/tui`: an `inputContext` input mode; the `NewContext`
  (`c`) and `CreateContext` (Enter) actions, the preview, and the
  input's help (`enter create`, `esc cancel`) in `newcontext.go`;
  `switchTo` split so a tab can be shown without setting the pointer
  again (`showTab`); the tab list built in one place (`tabs`).
- The CLI doesn't change.

## Tests

Tests first, seen failing.

- `internal/domain`: `NewContextName` (trimming, sanitising, reserved
  names in any case, names with no letter or digit); `CreateContext`
  on the memory repository (a new name saved empty and made current;
  an existing name, in any case, made current and not saved; a
  refused name changing nothing; a context saved underneath between
  the run and its check found on the run again, not emptied).
- `internal/tui`, driven through `Update` with real files:
  - creating a context makes its empty file, adds and selects its tab
    (and shows it), and sets the pointer;
  - an existing name switches to it, its file untouched, no tab
    doubled, no file made for another case of it; one created by
    another htt since the TUI opened gets its tab;
  - `done`, `archive`, their other cases and a name with no letter or
    digit are refused, the input open with what was typed, nothing
    made, the pointer and tabs as they were;
  - the preview shows the stored name only when it differs;
  - `Esc`, and Enter on an empty input, close it, doing nothing;
  - another htt busy, and a read-only data directory, say so on the
    status line, the TUI and the input staying open;
  - the full keymap lists `c`, and the input's help bar its keys.
- `test/tui`: the new file, through the package's public model.
- `test/e2e`: in a pseudo-terminal, `c`, a name, Enter, `q`; the file
  is there and `htt todo show` works in the new context.
- Mutations, each made by hand and caught: no file created; the
  pointer not set; no reserved-name check; an existing name saved
  over or given a second tab.

## Out of scope

- Changing `htt todo context NAME`: it still creates no file, and
  takes names the TUI refuses. The report says where the two differ.
- Renaming, deleting or merging contexts (TODO.md's "Manage
  contexts").
