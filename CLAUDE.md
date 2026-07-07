# CLAUDE.md (tui/)

Guidance for working in this directory specifically. This is a separate Go
module (`go.mod` here) from the Java CLI at the repo root — see `../CLAUDE.md`
for the overall project and `README.md` in this directory for usage.

## Project state

`kafka-offset-manager` is a Bubble Tea terminal UI covering the same feature set as
the Java CLI's `copy-offsets`, plus a couple of TUI-only extras: browse
consumer groups, view/export their committed offsets (including partitions
with no offset yet), copy/shift/reset offsets into a target group from
another group, a previously exported JSON file, or nothing at all (to insert
offsets for a brand-new group or fill gaps no group has ever covered), and
delete a group (blocked if it has active consumers). All of it goes through
a dry-run plan preview before anything is written. `internal/offsets` is
unit tested; `internal/kafka` (the franz-go/kadm wrapper) and `internal/ui`
(Bubble Tea screens) are exercised manually — see "Trying it without a real
cluster" below.

## Environment note

This machine builds/runs Go via WSL2, not native Windows — there is no Go
toolchain on the Windows side. From a Windows shell, invoke WSL with
**PowerShell**, not Git Bash: Git Bash's automatic path mangling rewrites
Unix-style paths in arguments (e.g. `/usr/local/go/bin/go`) before `wsl.exe`
ever sees them, which breaks invocations in confusing ways. Also note `go` is
on WSL's `PATH` only in an interactive login shell; from a script/one-off
command use the full path or export it first (`export
PATH="/usr/local/go/bin:$PATH"`).

For anything beyond a one-liner, write a `.sh` script to a file (e.g. under
`scripts/`) and invoke it as `wsl.exe bash /mnt/c/.../scripts/foo.sh` from
PowerShell, rather than nesting quotes inline — nested `bash -c "..."` quoting
across the PowerShell → wsl.exe → bash boundary is a common source of subtle
breakage. `scripts/wslbuild.sh` is a ready-to-use wrapper: it fixes `PATH`,
`cd`s into this module, and execs whatever command you pass it, e.g.:

```
wsl.exe bash "/mnt/c/.../kafka-offset-manager/scripts/wslbuild.sh" bash -c "go build ./... && go test ./..."
```

## Commands

```
go build ./...             # compile everything
go vet ./...
go test ./...              # internal/offsets unit tests
go run . --bootstrap-server localhost:9092
go build -o kafka-offset-manager .
```

### Trying it without a real cluster

`cmd/fakebroker` starts an in-memory fake Kafka cluster (franz-go's `kfake`)
seeded with topics/records/a consumer group, and prints the bootstrap address
to connect the TUI to:

```
go run ./cmd/fakebroker
# separately:
go run . --bootstrap-server <printed-address>
```

Driving the actual Bubble Tea UI end-to-end (not just `go build`/`go vet`) is
how the wizard flow (source → target → topics → mode → plan → apply) has
actually been verified — `tmux` works well for this from a script: start the
binary in a detached session, `tmux send-keys` to drive it, `tmux
capture-pane -p` to read the rendered screen.

Caveat: this machine's default tmux server is shared with the user's own
live, attached sessions. If tmux's `window-size` option is `latest` (common),
a *new* session's actual size can get resynced to whatever the user's
currently-focused client is using, ignoring `new-session -x/-y` — and
`capture-pane` against a busy shared server has occasionally returned empty
output for a frame that, per a `cat`'d log file, did render fine. If a
`tmux capture-pane` result looks suspiciously blank or a session seems to
have vanished, don't trust it as evidence of an app bug — reproduce on an
isolated server instead (`tmux -L sometestsocket new-session ...`, same
flag on every subsequent tmux call, `tmux -L sometestsocket kill-server`
when done) before concluding anything. If that's still ambiguous, ground
truth beats guessing: temporarily log `fmt.Sprintf("screen=%d msg=%#v",
a.screen, msg)` at the top of `App.Update` to a file and read that back —
this is what actually resolved a session where capture-pane made a
disconnect flow look like it silently quit the whole program (it didn't;
the "exit" was the test script's own `kill-session` tearing down the
still-running process, not an app bug — remove the instrumentation once the
question is answered).

## Architecture

- **`main.go`** — flag parsing (`--bootstrap-server`, `--command-config`, both optional). If
  either is set, `App.Init()` fires `connectCmd` immediately instead of waiting for `enter` on the
  connect screen (`App.autoConnect`) — a config file alone can be enough to connect since it may
  set `bootstrap.servers` itself. Starts the Bubble Tea program with `tea.WithAltScreen()`.
- **`internal/offsets`** — pure logic, no Kafka/UI dependency, mirroring the
  Java CLI's `TopicFilter`/`OffsetCalculator`/`OutputFormatter`:
  - `calculator.go` — `Calculate(mode, source, shift, earliest, latest)`, clamped to `[earliest, latest]`.
  - `filter.go` — `ResolveTopics` (all/explicit list/regex + exclude).
  - `model.go` — `Change`, `Entry`, `ExportedOffsets` types.
  - `io.go` — JSON export/import to/from a file (the on-disk format for "export" and "import from file").
- **`internal/kafka`** — the only package that imports franz-go directly:
  - `client.go` — `Client` wraps `kadm.Client` with just what the UI needs: `ListGroups`,
    `GroupOffsets`, `EarliestOffsets`, `LatestOffsets`, `CommitOffset`, `DeleteGroup`,
    `IsGroupEmpty`, plus cluster-metadata methods `ListTopicNames` and `TopicPartitions`.
    `GroupOffsets` treats `kerr.GroupIDNotFound` as "no committed offsets" (empty map) rather than
    an error — a brand-new target group is a normal, supported case, and this bit us once already
    (see git history). `ListTopicNames`/`TopicPartitions` are independent of any group's committed
    data (they hit cluster metadata, not `FetchOffsets`) — this is what lets the UI target a topic
    or partition nothing has ever committed an offset to. `IsGroupEmpty(state)` gates deletion: only
    `Empty`/`Dead` states have no active members; `Stable`/`PreparingRebalance`/`CompletingRebalance`
    do.
  - `config.go` — parses a `--command-config` properties file into franz-go `kgo.Opt`s (TLS via
    `ssl.ca.location`/`ssl.certificate.location`/`ssl.key.location`, SASL via
    `sasl.username`/`sasl.password` or PLAIN/SCRAM mechanisms). Falls back to extracting
    username/password from a Java-style `sasl.jaas.config` string if present, for interop with
    config files written for the Java CLI's `--command-config`. `ResolveBootstrapServers` (used by
    `BuildOpts`, and exported for the UI to call directly) lets the file's own `bootstrap.servers`
    stand in for the typed value — an explicit `--bootstrap-server`/typed value still always wins,
    matching the Java CLI's precedence. This is the whole mechanism behind "one config file per
    cluster (dev/test/prod)": the file alone is enough to connect.
  - `client.go`'s `Client.BootstrapServers()` returns whichever value actually resolved, so the UI
    can show it back to the user (see the cluster badge below) — critical once the bootstrap
    address might be hiding inside a config file rather than visibly typed.
- **`internal/ui`** — one root `App` struct (`app.go`) holds all state for every screen (connected
  client, fetched groups, wizard selections) rather than separate per-screen models — screens don't
  need data threaded between them this way. `Screen` enum + `app.go`'s `Update`/`View` dispatch to
  per-screen files (`screen_*.go`). `messages.go`/`commands.go` hold the async `tea.Msg` types and
  `tea.Cmd` factories wrapping blocking `internal/kafka` calls. `listitems.go` has the `list.Item`
  implementations, including a custom checkbox delegate for the topic multi-select screen
  (`topicItem.hasSource` marks topics the source has no offsets for — still selectable, but only
  reset modes can act on them). The copy/import wizard's topic list is built from
  `ListTopicNames`/`TopicPartitions` (cluster metadata) unioned with the source's coverage, not just
  the source's own topics — `computePlanCmd` in `commands.go` then skips (and reports — see
  `planComputedMsg.skipped`) any partition copy/shift can't act on for lack of a source offset,
  while reset-to-earliest/latest apply to every partition regardless. The mode list
  (`resetModeList` in `screen_wizard_mode.go`) only offers Copy/Shift when the source actually has
  offsets; matching the chosen mode is done by title, not list index (see gotcha below).
- **`cmd/fakebroker`** — dev-only in-memory Kafka cluster (kfake) for trying out the TUI; not part
  of the shipped `kafka-offset-manager` binary.
- **Global help overlay** (`screen_help.go`) — "?" anywhere (except while a list is mid-filter,
  see `App.isFilteringList`) opens a full keybinding reference in a scrollable `viewport.Model`
  (`App.helpViewport`); any of esc/?/q closes it, any other key scrolls it. Intercepted at the very
  top of `App.Update`, before dispatch to the current screen's handler.
- **Connect screen** — no path input: `listPropertiesFiles()` (`util.go`) lists `*.properties` in
  the current directory once at `NewApp()` time (`App.configFiles`); `screen_connect.go` filters
  that list live against `App.configFilterInput`'s value (substring, case-insensitive) and `enter`
  connects with whichever filtered entry is highlighted (`App.configSelected`). Zero files found is
  a distinct state (`viewConnect` short-circuits to a `warningStyle` message) rather than an empty
  list, since there's nothing to filter or select.
- **Target-group selection** — every wizard source (`c` copy, `i` import from file, `n` insert new
  on `screen_grouplist.go`) funnels through `enterWizardTarget`, which routes to
  `screenWizardTargetChoice` (two options: choose existing vs create new) when `a.groupList.Items()`
  is non-empty, or straight to `screenWizardTarget` (the free-text new-name screen) when it's empty
  — nothing to choose between yet. "Choose existing" goes to `screenWizardTargetExisting`, a
  `list.Model` of the same `groupItem`s as the group list (picking one sets `wizardTargetInput`'s
  value and proceeds exactly like typing that name used to). `sourceGroupLoadedMsg` (fired by `c`'s
  `loadSourceGroupCmd`) is handled globally in `App.Update`, not per-screen — it can arrive while
  the user is on any of the three target screens, and handling it only on one would silently drop
  it depending on which path the user took.
- **File-path autocomplete** — `pathSuggestions(partial string) []string` (`util.go`) lists the
  directory implied by whatever's typed after the last "/" (or "." if none yet), filtered by
  prefix, directories suffixed with "/" so completion can continue into them. Wired into every
  file-path field: `wizardSourceFileInput` (import from file), `exportPathInput` (export /
  save-plan) have `ShowSuggestions = true` and call `SetSuggestions(pathSuggestions(value))` after
  every `textinput.Update` in their own screen's `update*` function — recomputed on every keystroke
  since directory contents matter per-keystroke as the typed path changes.
- **Cluster badge** — `App.renderHeader` (a method, not the old free function — every call site
  needed the receiver) appends `cluster: <bootstrap servers>` under the title on every screen once
  `App.client != nil`, using `App.connectedBootstrap` (set from `Client.BootstrapServers()` on
  successful connect, cleared on disconnect in `screen_grouplist.go`). Point: once bootstrap servers
  can come from an invisible config file instead of a typed value, showing which cluster is actually
  live matters — this is a safety rail against running something destructive (delete a group, reset
  offsets) against the wrong environment while switching between dev/test/prod.

## Known gotchas (learned the hard way)

- `list.Model`'s default keymap binds **both "q" and "esc" to `tea.Quit`** (see
  `bubbles/list/keys.go`). Any screen whose key-handling switch doesn't `return` on every branch
  falls through to the list's own `Update` at the bottom of the function — and an unhandled "esc"
  or "q" there silently quits the entire program instead of doing whatever that screen intended.
  Two defenses, both applied: call `.DisableQuitKeybindings()` on every `list.Model` in `NewApp`
  (belt), and make sure every case in a list-screen's key switch explicitly returns rather than
  falling through (suspenders) — `screen_grouplist.go`'s switch was rewritten so every branch
  returns for exactly this reason.

- `list.Model` cursor position persists across reuses of the same `list.Model` instance. Reset it
  explicitly (`list.Select(0)`) whenever re-entering a screen fresh, or a stale cursor from a
  previous run silently selects the wrong item — this happened with the mode-selection list between
  separate copy-wizard runs. Prefer matching a selection by a stable field (e.g. `modeItem.title`)
  over list index, since the mode list's item count now varies (2 vs 4 items) depending on whether
  a source is present.
- Fetching offsets for a consumer group that doesn't exist yet must not be treated as fatal — it's
  exactly the "copy into a brand-new target group" case. See `GroupOffsets` above.
- `App.status` (the transient success-message field, e.g. "Exported N offsets", "Deleted group X")
  is shared across every screen. Clear it (`a.status = ""`) at every screen-transition point that
  doesn't itself set a fresh one, or a stale message from a previous unrelated action bleeds into
  the next screen — this happened twice: a group-detail "N partitions have no offset" message
  showing up on the plan-preview screen, and a "deleted group" success message lingering next to an
  unrelated delete-blocked error.
- textinput's own default keymap claims "tab" (accept suggestion), "down"/"ctrl+n" (next
  suggestion), and "up"/"ctrl+p" (prev suggestion). Any screen that ALSO binds one of those keys
  itself (the connect screen used "tab"/"shift+tab"/"down"/"up" to switch between its two fields)
  intercepts the keypress first and the textinput never sees it — suggestion accept/cycle silently
  does nothing. Fixed by only intercepting "tab" for field-switching when there's no live
  suggestion to accept first (`screen_connect.go`), dropping down/up from the field-switch
  entirely. The check has to compare `CurrentSuggestion()` against the field's current `Value()`,
  not just check it's non-empty — `CurrentSuggestion()` still returns the (unhelpful, identical)
  match once the typed value already exactly equals a suggestion, which if treated as "still
  something to accept" permanently blocks ever switching focus away once any filename happens to
  match.
