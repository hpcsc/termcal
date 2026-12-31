# The termcal CLI

## Install

The installer downloads the latest release for your platform, verifies its checksum, and puts the
binary where you can start using it. It needs `sh`, `curl`, `jq`, `tar`, and `gzip`.

```shell
sh <(curl -fsSL https://raw.githubusercontent.com/hpcsc/termcal/main/scripts/install.sh)
```

It asks for the release channel and the install directory. To skip the questions on the command line:

```shell
sh <(curl ...) --channel release --dir ~/.local/bin
```

The channel is `release` (the latest stable release) or `prerelease` (the latest build of `main`).
Without `--dir`, the binary lands in `~/.local/bin` (or `$INSTALL_DIR`). When more than one version is
available in the channel, the installer lists them for you to pick.

`GITHUB_TOKEN` or `GH_TOKEN` gives access to a private repository.

`termcal update` also installs from a release, and it replaces this very binary, so the
installer and the update command do the same kind of job; use whichever you find convenient on a fresh
machine.

## Build

```shell
task build             # build ./bin/termcal
task cli -- --help     # run the CLI from the source, with the arguments after --
```

## The calendar

```shell
termcal                        # show your calendars by week and by day
termcal --sample               # show sample events, and never read or change your calendars
termcal calendars              # list the calendars, and show which ones are read-only
termcal --source google        # show the calendars of your Google accounts, and not of the macOS Calendar app
termcal login                  # sign in to a Google account
termcal logout <email>         # remove the sign-in of a Google account from this machine
```

| Key | Action |
| --- | --- |
| `h` `l` | The day before, and the next day |
| `j` `k` | The next event, and the one before |
| `[` `]` | The week before, and the next week |
| `t` | Today |
| `w` `d` | Week view, and day view |
| `c` | The calendars: `space` shows or hides one |
| `space` | Mark the event, or take the mark away |
| `A` | Mark all visible events of the day |
| `R` | Mark the instances of a recurring event between two dates |
| `u` | Take all marks away |
| `x` | Show the marked events, then `y` deletes them. With the source `google`, `e` selects if the guests get an email |
| `o` | Open the meeting link of the event in the browser |
| `r` | Read the calendars again |
| `?` `q` | All keys, and quit |

A delete removes only the marked instances of a recurring event. There is no undo in termcal.

termcal has two sources of calendars. The default is the macOS Calendar app. The source `google` reads your Google
accounts directly, and [google.md](google.md) tells how to set it up. The variable `TERMCAL_SOURCE` changes the
default.

`o` opens links of Google Meet, Zoom, Microsoft Teams and Webex. termcal takes the first link to join a meeting from the
fields of the event, and it never opens a different link. An event with a link has the sign `↗`.

With the macOS Calendar app, macOS sends a change to Google or to a different service at its next sync. In the same
way, termcal shows a new Google event only after macOS gets it. termcal cannot choose whether the service notifies the
guests of a deleted meeting. With the source `google`, you can choose it.

### Events that stay in Google

When a person changes a recurring event in Google with "This and following events", Google starts a new series for the
later instances. macOS cannot delete one instance of that new series in Google. The instance goes away on your Mac, but
it stays in Google, and macOS shows no error. The Calendar app of macOS has the same problem.

With the macOS Calendar app as the source, the list before a delete shows `!` at these events and tells how many there
are. Press `space` to keep them out of the delete, and delete them in Google Calendar.

### Access to the calendars of macOS

The first run installs the EventKit helper in `~/Library/Application Support/termcal`, and macOS asks you to give
termcal access to your calendars. To change the answer, go to System Settings > Privacy & Security > Calendars.

The access belongs to the helper and not to your terminal. The helper stays signed with the same identifier, so
macOS does not ask again after an update.

[eventkit.md](eventkit.md) explains how the helper works.

## Version and update

```shell
termcal version                # the tag of a release or a prerelease, or the commit of any other build
termcal update                 # install the latest release
termcal update --prerelease    # install the latest prerelease, a build of main
termcal update --check         # only tell you whether this build is the latest
```

`internal/cli/version` reports the version. A release build gets its tag from goreleaser, through
`-ldflags -X .../internal/cli/version.releaseTag`. Any other build reports the short commit sha that Go
keeps in the build information, with `-dirty` after it when the working tree had changes.

`termcal update` downloads the archive for your platform from a GitHub release, checks it
against the `checksums.txt` of that release, and then replaces the binary. It names each step on
stderr, and in a terminal it shows how much of the download has arrived. `GITHUB_TOKEN` or `GH_TOKEN`
gives access to a private repository.

Releases and prereleases are two channels. Each command installs the latest build of its channel when
this build is a different one, so `termcal update` on a prerelease goes back to the latest
release. A build from a commit is not a release or a prerelease, so `termcal update` does not
replace it unless you add `--force`.

## Release

GoReleaser builds the releases from `.goreleaser.yaml`. The job `helper` of the CI workflow,
`.github/workflows/ci.yml`, builds the EventKit helper on macOS, and the release jobs embed it. The workflow
publishes a release after its jobs `test`, `e2e` and `helper` pass:

- A push of a tag `v<major>.<minor>.<patch>` publishes a release.
- Each push to `main` publishes a prerelease. The job `prerelease` tags the commit with the next patch after the
  latest release, the run number and the commit, for example `v0.2.1-42.g4829f92`. It keeps only the 5 newest
  prereleases. A run whose commit is no longer the newest commit of `main` publishes nothing, so an older build
  never replaces a newer prerelease.
- A re-run of a `prerelease` job that pushed its tag fails at the tag. The next push to `main` publishes a new
  prerelease.
- When three pushes to `main` come close together, the newest commit can get no prerelease: the `prerelease` job
  of an older commit can cancel the pending `prerelease` job of the newest commit. The next push to `main`
  publishes a new prerelease.

```shell
git tag vX.X.X
git push origin vX.X.X
```

`task release:local` makes a snapshot build in `dist/`, and publishes nothing.

## E2E Test

The end-to-end tests run the built binary in a terminal, send keys to it, and read the screen. They are
in `e2e/`, and [e2e-tests.md](e2e-tests.md) tells how they work.

```shell
task test:e2e          # in Docker
task test:e2e:local    # on this machine, with Node
```
