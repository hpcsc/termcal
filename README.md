# termcal

A calendar for the terminal. It shows your calendars by day and by week, and deletes many events in one step.
It does not create or change events.

```sh
termcal            # your calendars
termcal --sample   # sample events, to try the keys and the delete
```

termcal reads the calendars of the macOS Calendar app. To see a Google calendar, add the account in System
Settings > Internet Accounts.

## Requirements

[mise](https://mise.jdx.dev/) installs Go and the tools that the tasks use: Task, gotestsum, ShellCheck and
govulncheck. `mise.toml` gives their versions.

```sh
mise install
```

On macOS, `task build` also needs the Swift compiler. `xcode-select --install` installs it.

## Test

```sh
task test:unit              # the unit tests, with the race detector and coverage
task test:shellcheck        # the shell scripts and the hooks
task test:vulnerabilities   # the known vulnerabilities of the module and of its dependencies
```

The unit tests have the `unit` build tag, so `go test ./...` without `-tags unit` runs none of them.

## Set Up the Hook

```sh
task hook:setup
```

Before a push, the hook `hooks/pre-push` runs `task test:shellcheck` when the push changes a shell script or a
hook, and `task hook:validate-go-changes` when the push changes a Go file. For a new branch, it compares the branch
with the main branch. Set `SKIP_PREPUSH_HOOK=true` to skip the hook for one push.

## Layout

| Path | Contents |
| --- | --- |
| `eventkit` | The EventKit helper, a Swift program that reads the calendars of macOS. |
| `internal/calendar` | The calendar types, and the interface `calendar.Store`. |
| `internal/calendar/store` | The implementations of `calendar.Store`. `task build` puts the EventKit helper in `helper/`, and termcal embeds it. |
| `internal/cli` | The commands. [docs/cli.md](docs/cli.md) tells how to use them. |
| `internal/ui` | The screens. `canvas.go` is the grid of terminal cells that all of them draw on. |
| `internal/sample` | The sample events of `termcal --sample`. |
| `internal/settings` | The file that keeps the hidden calendars. |
| `internal/greeting` | An example package with unit tests. |
| `docs/mockup.html` | The interactive mockup of the screens, with sample events. |
| `hooks/pre-push`, `scripts/libs/git-hook-prepush.sh` | The pre-push hook. |
| `.github/workflows/ci.yml` | The CI workflow. On each push, it checks the shell scripts, builds the module, and runs the unit tests and the check for vulnerabilities. |
| `Taskfile.yml`, `Taskfile.test.yml` | The tasks. |
