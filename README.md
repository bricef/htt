# Hypothetical Tasks & Time Tracker (htt)

[![CI](https://github.com/bricef/htt/actions/workflows/ci.yml/badge.svg)](https://github.com/bricef/htt/actions/workflows/ci.yml)

`htt` is a [todo.txt](http://todotxt.org/)-compatible command-line todo
list manager and time tracker. Tasks live in plain-text files you can
also edit by hand.

https://github.com/user-attachments/assets/c389c282-1bff-4bbe-af93-c2b3115cfcfe

A two-minute tour, recorded from htt itself
([how it's made](docs/demo/README.md)).

- **Todo lists** in todo.txt format, split into contexts (`work`,
  `home`, …), kept in priority order, with natural-language due dates
  (`--due "next Friday"`), search, and sorted or filtered views.
- **Subtasks**, nested as deep as you like, recorded with the `id:`
  and `p:` tags topydo writes, so the files stay todo.txt and topydo
  reads the same tree. `htt todo show` and the TUI show the tree, and a
  subtree moves, nests, is deleted and is completed as one, with a
  question first before its open subtasks are left or done.
- **A time log**: a timestamped record of what you worked on each day,
  with breaks, day ends and categories by tag, and entries logged after
  the fact (`htt log end --at "yesterday 17:30"`).
- **Reports**: what you completed, added and deleted, and how long you
  worked, per category, over any period.
- **The time log in your browser** (`htt gui`): each day as a timeline
  coloured by category, the week's totals, and a month's report with
  weekly averages and category trends, served by htt from the binary,
  on your computer only.
- **Three ways in**: one-shot commands, a todo-mode shell (`htt repl`)
  and a full-screen TUI (`htt interactive`) with search, in-place
  editing with a live preview and tag completion, new contexts made
  in place (`c`), tasks moved to another context with their subtasks
  (`m`), subtasks folded and nested a level at a time
  (`Tab`, `Shift-Tab`), task lines coloured by priority, tag and
  date, nine colour themes (see
  [TUI themes](#tui-themes)) and per-colour config.
- **Scripts and LLM agents**: `--context NAME` acts on a list without
  switching to it, `--expect LINE` makes each change find the task it
  meant or change nothing, and `htt help agents` is the guide an agent
  such as Claude Code follows (see
  [Using htt with an LLM agent](#using-htt-with-an-llm-agent)).

![htt gui's week view: each day's time log as a timeline coloured by category, then the week's totals with breaks](docs/screenshot/gui-week.png)

New to `htt`? [`GETTING-STARTED.md`](GETTING-STARTED.md) is a
fifteen-minute walkthrough of the realistic workflow — add a task,
prioritise it, complete it, organise with contexts, log time against
it — and the reference for every command.

## Installation

### Download a binary

Every [release](https://github.com/bricef/htt/releases) from v0.3.0
on has a ready-to-run `htt` for Linux and macOS, and every release
after v0.4.0 has one for Windows, so you don't need Go. Pick the
archive for your machine (`uname -sm` tells you which you have):

| Machine | `uname -sm` | Archive |
| --- | --- | --- |
| Linux on Intel or AMD | `Linux x86_64` | `htt_vX.Y.Z_linux_amd64.tar.gz` |
| Linux on 64-bit ARM | `Linux aarch64` | `htt_vX.Y.Z_linux_arm64.tar.gz` |
| Mac with Apple silicon | `Darwin arm64` | `htt_vX.Y.Z_darwin_arm64.tar.gz` |
| Mac with an Intel processor | `Darwin x86_64` | `htt_vX.Y.Z_darwin_amd64.tar.gz` |

On Windows, pick `htt_vX.Y.Z_windows_amd64.zip` for an Intel or AMD
processor, or `htt_vX.Y.Z_windows_arm64.zip` for an ARM one. Settings
› System › About says which you have, under "System type".

Windows support is best effort: Linux and macOS are htt's primary
targets. Windows builds are built and tested in CI, but htt isn't
developed or used day to day there, so expect rough edges, and please
report any you find.

Download it and the checksums file, `htt_vX.Y.Z_SHA256SUMS`, from the
release page, or with [gh](https://cli.github.com/) (v0.3.0 on an
Apple silicon Mac, say):

```shell
gh release download v0.3.0 --repo bricef/htt \
  --pattern htt_v0.3.0_darwin_arm64.tar.gz --pattern htt_v0.3.0_SHA256SUMS
```

Check the archive against the checksums file. It should say `OK`:

```shell
grep htt_v0.3.0_darwin_arm64.tar.gz htt_v0.3.0_SHA256SUMS | shasum -a 256 -c   # macOS
grep htt_v0.3.0_linux_amd64.tar.gz htt_v0.3.0_SHA256SUMS | sha256sum -c        # Linux
```

On Windows, `Get-FileHash` in PowerShell prints the zip's SHA-256. It
should match the zip's line in the checksums file (in capitals):

```powershell
Get-FileHash htt_vX.Y.Z_windows_amd64.zip
```

Each archive also has a signed build-provenance attestation, which
shows it was built by htt's release workflow from htt's repository.
gh checks it:

```shell
gh attestation verify htt_v0.3.0_darwin_arm64.tar.gz --repo bricef/htt
```

Then unpack `htt` and put it somewhere on your `PATH`:

```shell
tar -xzf htt_v0.3.0_darwin_arm64.tar.gz htt
mv htt ~/.local/bin/
htt --version
```

On Windows, unpack the zip and put `htt.exe` in a folder on your
`PATH`. In PowerShell, to unpack it into `%LOCALAPPDATA%\Programs\htt`
and add that folder to your `PATH`:

```powershell
Expand-Archive htt_vX.Y.Z_windows_amd64.zip "$env:LOCALAPPDATA\Programs\htt"
$userPath = [Environment]::GetEnvironmentVariable("Path", "User")
[Environment]::SetEnvironmentVariable("Path", "$userPath;$env:LOCALAPPDATA\Programs\htt", "User")
```

Terminals opened after that have the new `PATH`. In a new one,
`htt --version` says which version you have.

On macOS, a file downloaded with a web browser is quarantined, and
macOS won't run a quarantined program that isn't signed by an Apple
developer, which htt isn't: it says Apple can't verify that "htt" is
free of malware. Clear the quarantine flag to run it:

```shell
xattr -d com.apple.quarantine ~/.local/bin/htt
```

(Downloads made with `gh` or `curl` aren't quarantined.)

To update, download the new release the same way; the update notice
links to it. On Windows, `Expand-Archive -Force` replaces the old
`htt.exe`.

### With Go

With a working Go toolchain:

```
go install github.com/bricef/htt/cmd/htt@latest
```

Make sure `$(go env GOBIN)` (or `$(go env GOPATH)/bin` if `GOBIN` is
unset) is on your `PATH`. On Windows, this needs a release after
v0.4.0: v0.4.0 and earlier don't build there.

htt needs Go 1.26.11 or newer, because earlier releases have
standard-library vulnerabilities its network code can reach. With an
older Go, `go install` downloads 1.26.11 for the build by itself,
unless you've set `GOTOOLCHAIN=local`.

Releases are listed on the
[releases page](https://github.com/bricef/htt/releases);
`htt --version` tells you which one you have.

### From source

htt takes its version from git: `go install …@vX.Y.Z`, or a build in a
clone checked out at a release tag, knows it. A build from a source
archive (the `.tar.gz` GitHub offers for each release, as a package
manager uses) has no git information, so pass the version in, or
`htt --version` says "unknown" and the update check stays off:

```
go build -ldflags "-X github.com/bricef/htt/internal/update.version=v0.3.1" -o htt ./cmd/htt
```

The `v` is optional (`version=0.3.1` works too), and a version given
this way wins over anything git says.

## Usage

```
$ htt help
htt is a command line todo list manager and time tracker

Usage:
  htt [flags]
  htt [command]

Available Commands:
  completion  Generate the autocompletion script for the specified shell
  config      Manage configuration.
  gui         See the time log in your browser.
  help        Help about any command
  interactive Enter interactive mode
  log         Manage the activity log.
  repl        Interactive todo-mode shell.
  report      Summarise activity in a time period.
  status      Show the status of the tasklist and time log.
  todo        Manage todo lists.
  workon      Log that work has begun on numbered item in the current context.

Flags:
  -h, --help       help for htt
      --no-color   Disable color output for coloured commands

Additional help topics:
  htt agents      How LLM agents and scripts should read and change your tasks

Use "htt [command] --help" for more information about a command.
```

### Tips

Aliases keep the most-used subcommands close at hand:

```shell
alias t="htt t"      # htt todo
alias jnl="htt l"    # htt log
```

`htt completion --help` explains how to install tab completion for
bash, zsh, fish or PowerShell. `htt --version` prints the version you
have.

### TUI themes

`htt interactive` colours its screen with a theme. Pick one by name in
the config file (`htt config dir` says where it is):

```yaml
tui:
  theme: nord
```

| Theme | What it is |
| --- | --- |
| `default` | htt's own palette, light text on dark teal; used when none is set |
| `dracula` | Dracula |
| `gruvbox` | Gruvbox, dark |
| `monokai` | Monokai |
| `nord` | Nord |
| `solarized-dark` | Solarized, dark |
| `solarized-light` | Solarized, light |
| `vscode` | VS Code's Dark+ |
| `vscode-light` | VS Code's Light+ |

`htt interactive --help` lists them too. To change single colours,
set them by role under `tui.colors`;
[GETTING-STARTED](GETTING-STARTED.md#colours-and-themes) lists the
roles.

## Using htt with an LLM agent

An LLM agent, such as Claude Code, can review your tasks with you and
make the changes you approve by running htt's commands.
`htt help agents` prints the guide it should follow
([`docs/agents.md`](docs/agents.md)): read the files freely, propose
changes and wait for your approval, and make them only through htt,
each command with `--context NAME`, so your current context never
moves, and `--expect LINE`, so each change finds the task it meant
however the changes before it moved the numbers, or changes nothing.
Scripts can use the same flags (see
[Scripts and agents](GETTING-STARTED.md#scripts-and-agents)).

For Claude Code, install the skill in [`skills/htt`](skills/htt),
which tells Claude to read that guide, from the htt you have, whenever
you ask about your tasks. Every release archive from v1.3.0 on holds
it, at `skills/htt`, as does a clone of this repository. From the
folder you unpacked the archive into, or the clone:

```shell
mkdir -p ~/.claude/skills
cp -r skills/htt ~/.claude/skills/htt
```

(On Windows, copy `skills\htt` to `%USERPROFILE%\.claude\skills\htt`.)

Then ask Claude to review your todos.

## Online activity

htt works offline. It reaches the network for one thing only, the
update check below, and never sends your tasks or time logs anywhere.
`htt gui` serves its page on 127.0.0.1 only, and the page fetches
nothing from elsewhere: its chart library and fonts are in the binary.

### Update check

htt checks whether a newer release exists, so you hear about fixes.

- **What it contacts:** one URL,
  `https://api.github.com/repos/bricef/htt/releases/latest`, which
  answers with the newest published htt release. Nothing else is
  contacted, and a redirect to another host is refused.
- **What it sends:** a plain `GET` with a `User-Agent: htt/<your
  version>` header. No account, token, task data or settings. Like any
  request, it shows GitHub your IP address (see
  [GitHub's privacy statement](https://docs.github.com/site-policy/privacy-policies/github-general-privacy-statement)).
- **When:** at most once a day, and only when you're there to see the
  answer: a command run at a terminal, or the TUI. Scripts, pipes, cron
  jobs, shell tab completion and `help` never check, and neither do
  builds without a version (`htt --version` says "unknown").
- **What you see:** if the release is newer than yours, a notice after
  the command (on stderr) or on the TUI's status line, at most once a
  day. It gives both ways to update, since htt can't tell how you
  installed it: the release page to download it from, and the
  `go install` command:

  ```
  A new version of htt is available: v0.4.0 (you have v0.3.0).
    Download it:  https://github.com/bricef/htt/releases/tag/v0.4.0
    Or with Go:   go install github.com/bricef/htt/cmd/htt@latest
  Turn this check off with check_for_updates: false in your config file.
  ```

  htt never downloads or installs anything itself.
- **If it fails** (offline, a timeout, a rate limit, any error):
  nothing. The command runs exactly as it would have, and nothing is
  printed; the TUI's `--log-file` records why. The request runs in the
  background, and a command waits at most a second for it, only on the
  day's checking run.
- **What it stores:** `update-check.json` in your user cache directory
  (`~/.cache/htt/` on Linux, `%LOCALAPPDATA%\htt\` on Windows): when
  it last checked, and the latest release it saw.
- **Turning it off:** set `check_for_updates: false` in your config
  file (`~/.config/htt/config.yaml`).

There is nothing else: no telemetry, no analytics, no other servers.
(Installing with `go install` downloads htt through the Go module
proxy; that's the Go toolchain, before htt ever runs.)

## Architecture

Layered around a domain package that owns the contracts and storage
implementations that satisfy them. CLI (cobra), TUI (bubble tea) and
the GUI's server (a local web page) sit at the top.

```
cli ─────────────► tui, gui
 │                  │
 ▼                  ▼
storage ─────────► domain
```

The full tour — domain types, repository interfaces, storage impls,
how features flow through the layers, and how to add one — lives at
[`docs/architecture.md`](docs/architecture.md). Historical design
docs are under [`docs/plans/`](docs/plans/).

## Development

`justfile` is the source of truth for build / test / lint commands.
`just` with no arguments lists every recipe:

```shell
$ just
Available recipes:
    build                    # Build the htt binary into ./bin/htt.
    check                    # Lint with golangci-lint.
    clean                    # Remove build artifacts and the in-repo Go cache.
    default                  # Default: list recipes.
    dist version             # Build the release archives for tag VERSION into dist/, as releases do.
    install                  # Install the htt binary into $GOBIN / $GOPATH/bin.
    mod-download             # Populate the module cache.
    release version notes    # Release main as VERSION with NOTES: check, tag, publish, verify.
    release-binaries version # Rebuild the binaries of the published release VERSION, and check them.
    release-check version    # Check main is ready to release as VERSION (vX.Y.Z); changes nothing.
    test                     # Run every test suite (e2e, TUI, internal packages).
    test-e2e                 # Run just the e2e CLI harness.
    test-pkg pkg             # Run one package, e.g. `just test-pkg internal/storage`.
    test-tui                 # Run just the TUI snapshot harness.
    test-unit                # Run all internal/* tests (domain, storage, usecase, todo, ...).
    vet                      # Static analysis across the module.
```

Releases are made with `just release`; see
[`docs/releasing.md`](docs/releasing.md). Publishing one runs
[`release-binaries.yml`](.github/workflows/release-binaries.yml),
which builds the binaries with `scripts/dist.sh` and attaches them to
the release; `just dist vX.Y.Z` builds the same archives locally.

CI ([`.github/workflows/ci.yml`](.github/workflows/ci.yml)) runs the
same recipes on every push to any branch: `go mod tidy -diff`,
`just test`, `just vet` and `just check` (golangci-lint v2.15.0),
plus govulncheck, and it builds, vets and tests htt on Windows. A
separate workflow,
[`weekly.yml`](.github/workflows/weekly.yml), runs govulncheck on
Mondays, so a vulnerability published while htt is quiet still shows
up. GitHub pauses a scheduled workflow after 60 days without activity
and doesn't resume it by itself; turn it back on with
`gh workflow enable weekly.yml` (`just release-check` warns when it's
off). The workflows' actions are pinned to
commits, and Dependabot updates them monthly.

Quick dev loop for the TUI. It never writes to the terminal outside
its own screen; `--log-file` appends its diagnostics to a file, at
debug level unless `--log-level` (`debug`, `info`, `warn`, `error`)
says otherwise:

```shell
$ go run cmd/htt/main.go interactive --log-file debug.log
# in another shell:
$ tail -f debug.log
```

## Wishlist and known issues

[`TODO.md`](TODO.md) holds the wishlist of unscoped ideas and a list of
known issues. Work that's been scoped lives in
[GitHub Issues](https://github.com/bricef/htt/issues).

## Prior art

- https://github.com/google/go-github — Github API client
- https://github.com/gammons/todolist — Also in Go, similar idea with good query parsing
- http://jrnl.sh/ — Command-line journaling
- https://github.com/VladimirMarkelov/ttdl — Terminal Todo List Manager in Rust
- https://github.com/hugokernel/todofi.sh — todotxt with [Rofi](https://github.com/davatorium/rofi)
- https://xwmx.github.io/nb/
- https://github.com/yuucu/todotui
- https://codeberg.org/pter/pter
- https://github.com/Fanteria/todotxt-tui
- http://todotxt.org/
- https://www.solidtime.io/ / https://github.com/solidtime-io/solidtime

## License

htt is released under the [MIT License](LICENSE).
