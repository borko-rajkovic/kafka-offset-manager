<div align="center">

# kafka-offset-manager

**An interactive terminal UI for browsing Kafka consumer groups and copying,
shifting, or resetting their committed offsets — with a dry-run plan preview
before anything is ever written.**

![Go](https://img.shields.io/badge/Go-1.25-00ADD8?logo=go&logoColor=white)
![License](https://img.shields.io/badge/license-Apache%202.0-blue)
![Bubble Tea](https://img.shields.io/badge/UI-Bubble%20Tea-ff69b4)

</div>

---

Browse groups, view committed/latest offsets and lag in a table, then
copy/shift/reset offsets into a target group — sourced from another group, a
previously exported JSON file, or nothing at all. Every write goes through a
plan preview first, so you always see exactly what's about to change before
it does.

Built with [Bubble Tea](https://github.com/charmbracelet/bubbletea) /
[Bubbles](https://github.com/charmbracelet/bubbles) /
[Lip Gloss](https://github.com/charmbracelet/lipgloss) for the UI, and
[franz-go](https://github.com/twmb/franz-go)'s `kadm` admin client for Kafka
access.

## Contents

- [Features](#features)
- [Build & run](#build--run)
- [Connecting to a cluster](#connecting-to-a-cluster)
- [Screens & keybindings](#screens--keybindings)
- [Authenticating to a secured cluster (SASL/SSL)](#authenticating-to-a-secured-cluster-sasltls)
- [Trying it out without a real cluster](#trying-it-out-without-a-real-cluster)
- [Development](#development)
- [Project layout](#project-layout)

## Features

- 🔍 **Browse** every consumer group on the cluster, with live state (`Empty`, `Stable`, ...).
- 📊 **Inspect** a group's committed offsets, latest offsets, and lag in a table — including
  partitions with no committed offset yet.
- 🔁 **Copy, shift, or reset** offsets into a target group — an existing one, picked from a list,
  or a brand-new name you type.
- 📄 **Export/import** offsets to and from a JSON file, for backups or moving offsets between
  clusters.
- 🧪 **Dry-run plan preview** — every write shows the full before/after table first; save it to a
  file instead of applying it, if you just want the diff.
- 🌐 **Multi-cluster friendly** — one `*.properties` file per cluster (dev/test/prod); the header
  always shows which one you're connected to.
- ⌨️ Full keyboard-driven workflow, with a searchable, scrollable help overlay on `?` from
  anywhere.

## Build & run

```sh
go build -o kafka-offset-manager .
./kafka-offset-manager
```

Or run directly:

```sh
go run .
```

Press **`?`** anywhere for a full, scrollable reference of every keybinding.

## Connecting to a cluster

There's no address or config-path prompt to type into — the connect screen
lists every `*.properties` file in the current directory, and you filter it
by typing:

```properties
# dev.properties
bootstrap.servers=dev-kafka.internal:9092
```

```properties
# prod.properties
bootstrap.servers=prod-kafka.internal:9092
security.protocol=SASL_SSL
sasl.mechanism=SCRAM-SHA-512
sasl.username=my-user
sasl.password=my-password
```

Type to narrow the list, `↑`/`↓` (or `ctrl+n`/`ctrl+p`) to move the
selection, `enter` to connect with the highlighted file. Switching clusters
is just running from a directory with a different file, or filtering to it.
Once connected, every screen's header shows **which cluster you're on**
(`config: dev.properties`) — worth a glance before running anything
destructive, especially when juggling multiple environments.

If no `*.properties` file is found, the connect screen shows a warning with
a minimal example to get started — a file needs at least
`bootstrap.servers`; credentials are optional.

> `*.properties` is git-ignored repo-wide, since these files often carry
> credentials — keep dev/test/prod config files wherever's convenient (a
> per-project directory works well, since the file list is read from
> wherever `kafka-offset-manager` is run from).

## Screens & keybindings

| Screen | What it does |
|---|---|
| **Connect** | Filter and pick a `*.properties` file, `enter` to connect. |
| **Consumer groups** | `enter`/`v` view offsets · `c` copy/shift/reset from this group · `i` same, sourced from an exported JSON file · `n` insert offsets with no source (reset-to-earliest/latest only) · `d` delete (blocked while it has active consumers) · `r` refresh · `esc` disconnect. |
| **Group detail** | Table of every partition's committed offset, latest offset, and lag. `e` exports it to a JSON file. |
| **Target group** | Choose an existing group from a list, or type a brand-new name — Kafka creates it lazily on first commit. Skipped straight to "new name" if no groups exist yet. |
| **Topics** | `space` toggle a topic, `a` toggle all — every topic on the cluster is selectable, not just ones the source already covers. Selected topics float to the top; both groups stay alphabetical. |
| **Mode** | Copy (as-is) / Shift (±N) / Reset-to-earliest / Reset-to-latest. Copy and Shift only appear when there's a source to copy from. |
| **Plan preview** | Every partition's source/current-target/new offset, before anything is written. Skipped partitions (no source offset for copy/shift) are reported, not silently dropped. `x` executes it (with a progress bar), `s` saves the plan to a JSON file instead, `esc` cancels. |

Every action that can fail — connecting, loading, exporting, computing a
plan, applying it, deleting a group — shows the actual error message on
screen rather than failing silently; a failed apply also lists which
specific partitions failed and why on the results screen.

Copied and shifted offsets are always clamped to each partition's
`[earliest, latest]` range, so a stale source offset or an aggressive shift
can never produce an offset Kafka would reject. Reset-to-earliest/latest
need no source offset at all, so they're what let you set offsets for
partitions nothing has ever committed to (a brand-new group, or a topic that
gained partitions after a group started consuming).

## Authenticating to a secured cluster (SASL/TLS)

Add the relevant properties to your cluster's config file:

```properties
security.protocol=SASL_SSL
sasl.mechanism=PLAIN
sasl.username=my-user
sasl.password=my-password
```

Supported `sasl.mechanism` values: `PLAIN` (default), `SCRAM-SHA-256`,
`SCRAM-SHA-512`. `security.protocol` may be `PLAINTEXT` (default), `SSL`,
`SASL_PLAINTEXT`, or `SASL_SSL`. For mTLS/custom CAs:

```properties
ssl.ca.location=/path/to/ca.pem
ssl.certificate.location=/path/to/client-cert.pem
ssl.key.location=/path/to/client-key.pem
```

As a convenience, if `sasl.username`/`sasl.password` aren't set but
`sasl.jaas.config` is (the format Java Kafka CLIs' `--command-config` uses),
the username/password are extracted from it, so the same file often works
for both tools.

## Trying it out without a real cluster

`cmd/fakebroker` runs an in-memory fake Kafka cluster
([kfake](https://pkg.go.dev/github.com/twmb/franz-go/pkg/kfake)) seeded with
a few topics, some records, and an `old-group` consumer group with committed
offsets — handy for exercising the TUI without standing up real Kafka:

```sh
go run ./cmd/fakebroker
# it prints its bootstrap address; point a properties file at it, e.g.:
echo "bootstrap.servers=<printed-address>" > dev.properties
# in another terminal, from the same directory:
go run .
```

## Development

```sh
go test ./...              # unit tests for internal/offsets (pure logic, no broker needed)
go vet ./...
```

`internal/kafka` wraps franz-go's `kadm` client and isn't unit tested
directly — it's exercised against a real (or fake, see above) cluster.

## Project layout

```
main.go                     entrypoint, starts the Bubble Tea program
internal/offsets/           pure offset-selection/calculation logic + JSON export/import (unit tested)
internal/kafka/             franz-go/kadm client wrapper + client-config-file parsing
internal/ui/                Bubble Tea screens (connect, group list, detail, copy wizard, plan, apply)
cmd/fakebroker/             dev-only in-memory Kafka cluster for trying out the TUI
```
