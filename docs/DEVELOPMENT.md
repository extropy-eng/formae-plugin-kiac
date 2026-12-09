# Develop the plugin with `mise`

[mise](https://mise.jdx.dev) installs the toolchain and runs every development task.
It is the only entry point you need for build, test, lint, validation, install,
and conformance runs.

## Set up

```bash
mise trust
mise install
```

`mise trust` approves this repository's `mise` configuration and`mise install` installs:

- the pinned Go toolchain
- [Lisette](https://lisette.run/)
- [Pkl](https://pkl-lang.org/)

The configuration pins Go `1.26` on purpose. Lisette `0.13.0` generates Go bindings
against the Go `1.26` standard library. Go `1.27` changes `encoding/json.RawMessage`,
which the Lisette `bindgen` cannot resolve.

Plugin metadata is read from `formae-plugin.pkl`, so the binary name, version, and
schema version do not drift.

Additionally, running conformance tests requires:

- Apple's [container](https://github.com/apple/container) CLI
- [kiac](https://saiyam1814.github.io/kiac/docs/)
- [gotestsum](https://github.com/gotestyourself/gotestsum) as the test runner
- [jq](https://jqlang.org/)

These can be simply installed by running `mise --env=conformance install`.

## Project layout

| Path | Contents |
| --- | --- |
| `src/` | Lisette packages and colocated tests. |
| `src/main.lis` | Composition root. Starts the plugin with the formae SDK. |
| `src/domain/` | SDK-free models, resource specs, target config, failure vocabulary, and ID/text helpers. |
| `src/ports/` | Structural interfaces for outbound capabilities. |
| `src/application/` | Resource use cases, outcome types, status polling, and the operation registry. |
| `src/adapters/formae/` | SDK boundary, target/property codecs, result mapping, and resource dispatch. |
| `src/adapters/kiac/` | CLI arguments, JSON DTOs, process runner, async handles, and stderr classification. |
| `schema/pkl/` | Pkl schema for the six resource types and the target config. |
| `examples/basic/` | A complete project you can evaluate or apply. |
| `docs/` | Technical design and this document. |

## Common tasks

```bash
mise run check              # lint, tests, manifest, schema, and dependency guard
mise run build              # build the plugin binary and record schema/pkl/VERSION
mise run test               # transpile, build, and run the test suite
mise run typedefs           # generate the Go typedef cache without running tests
mise run lint               # typecheck and lint for darwin/arm64 and linux/amd64
mise run validate:manifest  # validate formae-plugin.pkl
mise run validate:schema    # validate the Pkl schema against formae conventions
mise run install            # build, check, and install into the local plugin directory
mise run clean              # remove bin/ and target/
```

`mise run check` is the task to run before a commit. It fans out to `lint`, `test`,
`validate:manifest`, `validate:schema`, and `check:deps`.

`check:deps` fails if the built plugin does not use the Platform Engineering Labs forks
of `ergo` and `actor/statemachine`. The upstream statemachine does not schedule the
status timer the formae agent relies on, which causes long-running creates to be marked as
missing in action.

## Task caching

The output is split between three owners:

- `emit` owns the generated Go tree and excludes `target/.lisette`, because
  Lisette's own state is not part of the emitted program.
- `typedefs` owns `target/.lisette/typedefs`. It runs the architecture-only
  typecheck after `emit`, so production and test typedefs live in one cache
  entry that mise restores after `mise run clean`.
- `lint` and `test` depend on `typedefs` and own only their marker files.

This keeps `mise run clean` destructive. A clean followed by `mise run test` or
`mise run check` restores the 25 ArchUnitGo typedefs instead of regenerating
them. The first build on a fresh checkout still pays the cold cost; the artifact
cache is local and experimental.

The install task depends on `check`, so it cannot install a stale or failing build.
It removes the previous local copy before writing the new binary, schema, and manifest.

## Install locally and use it from a project

```bash
mise run install
```

The plugin is installed under `${XDG_DATA_HOME:-$HOME/.pel}/formae/plugins/kiac/v<version>/`.

Restart the formae agent after installing the plugin.

Point a project at the local build:

```bash
formae project init --include kiac@local
```

The `@local` suffix tells formae to resolve the schema from the local plugin directory
instead of resolving it from the Formae Hub.

## Release a version

Update `CHANGELOG.md` and the `version` in `formae-plugin.pkl` first. The tag
message is taken from the matching `## [<version>]` section, with Markdown
headings, links, and emphasis removed because GitHub renders tag messages as
plain text.

```bash
mise run tag:release
```

The task requires a clean tracked worktree. It emits Go, creates a detached
worktree at `HEAD`, copies the generated Go into it, adds a generated Makefile,
commits, tags that child commit, removes the worktree, and pushes the tag.
Trunk stays Lisette-only; only the tagged commit carries root Go.

If a tag exists but its hub build failed before publishing, rebuild it from the
current trunk commit:

```bash
mise run tag:release --move vX.Y.Z
```

A tag that already published successfully must not be moved. Publish a new
version instead.

## Tests

The test suite uses a fake `kiac` shell script. It covers CLI argument construction,
JSON parsing, async operation state, status timeouts, error codes, and the fake subprocess
boundary without starting a VM.

The conformance test suite runs against a real kiac runtime on macOS. It installs the plugin
first, then exercises CRUD and discovery through the formae agent.

```bash
mise --env=conformance run test:conformance

# or using the corresponding shell alias
test-conformance
```

Run this task with the `--help` flag to understand available flags.
One of those is the `--type` flag which can be used for running narrower tests.

The `apple/container` system must be running first as the conformance test suite creates
real containers and cleans them up afterwards.

CI runs `mise run check` on Linux, and runs conformance tests on macOS
when triggered.
