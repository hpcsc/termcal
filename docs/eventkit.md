# How termcal reads the macOS calendars

termcal is a Go program, but EventKit, the calendar API of macOS, is for Swift and Objective-C. So termcal contains
a second, small program: the **EventKit helper**, `termcal-eventkit`. The helper is written in Swift. termcal starts
it for each question, for example "which events are in this year?", and reads the answer as JSON.

```mermaid
flowchart LR
    subgraph mac["your Mac"]
        UI["termcal<br/>(Go)"] -- "arguments, stdin" --> H["termcal-eventkit<br/>(Swift)"]
        H -- "JSON on stdout" --> UI
        H <-- "EventKit" --> DB[("calendar data<br/>of macOS")]
        APP["Calendar app"] <--> DB
    end
    DB <-- "sync by macOS" --> G["Google, iCloud,<br/>Exchange"]
```

termcal never talks to Google. macOS does the sync, so a delete reaches Google at the next sync, and a new Google
event shows in termcal only after macOS gets it.

| Part | File |
| --- | --- |
| The helper | `eventkit/main.swift`, `eventkit/Info.plist` |
| The build of the helper | the task `build:helper` in `Taskfile.cli.yml` |
| The code that installs the helper | `internal/calendar/store/helper.go` |
| The code that starts the helper and reads its answers | `internal/calendar/store/eventkit.go`, `event_record.go` |

## Why a separate program

Go can call EventKit directly only through cgo. The releases build with `CGO_ENABLED=0` on Linux, for four platforms,
and the installer and `termcal update` handle exactly one binary. A separate helper keeps all of that.

The helper also solves a second problem: macOS gives calendar access to an app, and a terminal is often the wrong
app. [Calendar access](#calendar-access) tells more.

## From the source to the disk

```mermaid
flowchart TB
    subgraph build["task build:helper, on macOS"]
        SRC["main.swift + Info.plist"] --> ARM["swiftc for arm64"]
        SRC --> INTEL["swiftc for x86_64"]
        ARM --> LIPO["lipo: one file for both"]
        INTEL --> LIPO
        LIPO --> SIGN["codesign"]
    end
    SIGN --> DIR["internal/calendar/store/helper/"]
    DIR -- "go:embed" --> BIN["the termcal binary"]
    BIN -- "first run, or a new helper" --> DISK["~/Library/<br/>Application Support/<br/>termcal/termcal-eventkit"]
```

1. `swiftc` puts `Info.plist` into the program itself, because a program with no app bundle has no other place for it.
2. `go:embed` puts the helper into termcal. Git ignores the built helper, so a new clone has none. termcal still
   builds then, but it stops with a message that tells you to run `task build`.
3. At each start, `InstallHelper` compares the file on the disk with the embedded helper. When they are different, it
   writes a temporary file and renames it over the old one, so the helper is never half written.

Linux cannot build the helper. In the CI workflow, the job `helper` builds it on macOS, and the release jobs download
it before GoReleaser starts. GoReleaser stops when the helper is missing.

## Calendar access

macOS asks the user one time if an app can read the calendars. For a program in a terminal, macOS normally asks for
the app that started it: the terminal. This does not work for each terminal, because the app must have the key
`NSCalendarsFullAccessUsageDescription` in its `Info.plist`. WezTerm, for example, has only the older key
`NSCalendarsUsageDescription`.

So the helper asks as itself. It has its own `Info.plist` with that key, and it starts itself again as its own app:

```mermaid
sequenceDiagram
    participant T as termcal
    participant H as helper
    participant M as macOS
    actor U as you
    T->>H: start, as a part of the terminal
    H->>H: replace itself with a new start, as its own app
    H->>M: requestFullAccessToEvents
    opt first time
        M->>U: "termcal" wants full access to your calendars
        U-->>M: Allow Full Access
    end
    M-->>H: access
    H-->>T: the answer as JSON
```

- **The new start** uses `posix_spawn` with the flag `POSIX_SPAWN_SETEXEC`. The flag replaces the process and keeps
  its process id, so termcal can still stop the helper.
- **"As its own app"** is the function `responsibility_spawnattrs_setdisclaim`. Apple does not document it. When a
  later macOS does not have it, the helper continues as a part of the terminal, and the access then depends on the
  terminal.
- **The variable** `TERMCAL_EVENTKIT_STARTED` tells the helper that the new start is done. Without it, the helper
  starts itself again and again.

### Why the signature names no exact build

macOS remembers the access together with a requirement from the signature of the helper. The default requirement of a
local signature is the hash of the exact build. These are the results of a test on macOS 27:

| Signature | Change | Access |
| --- | --- | --- |
| Default | The same build at a different path | Lost, macOS asks again |
| Default | A changed build at the same path | Lost, macOS asks again |
| `identifier "com.github.hpcsc.termcal"` | A changed build at the same path | Kept |

So `build:helper` signs with a requirement that names only the identifier, and termcal always installs the helper at
the same path. Do not change the identifier or the path without a reason: each user then gets the question again.

## The commands of the helper

| Command | Input | Output |
| --- | --- | --- |
| `calendars` | None | One JSON list of calendars |
| `events <start> <end>` | Two times, in seconds since 1970 | One JSON list of events |
| `delete` | A JSON list of event ids on stdin | One JSON object on its own line for each event, when it is done |

An event looks like this:

```json
{
  "id": "1799793000|1799793000|8F2C01:abc123@google.com",
  "calendar": "41D7E2",
  "title": "Stand-up",
  "start": 1799793000,
  "end": 1799793900,
  "allDay": false,
  "guests": 6,
  "organizer": "Priya",
  "organizedByMe": false,
  "url": "",
  "location": "Room 4",
  "notes": "Join with Google Meet: https://meet.google.com/abc-defg-hij",
  "series": "41D7E2|abc123@google.com",
  "recurrence": { "frequency": "weekly", "interval": 1, "weekdays": [1, 2, 3, 4, 5] }
}
```

termcal looks for the meeting link in `url`, `location` and `notes`, in this order. In `weekdays`, 0 is Sunday, as in
Go. EventKit gives one event for each instance of a recurring event.

When the helper cannot answer, it writes a message to stderr and stops with exit code 1. termcal shows that message.
A problem with one event in `delete` is not an error of the helper: it is in the field `problem` of that event.

## The id and the series of an event

In EventKit, all unchanged instances of a recurring event have the same identifier. The identifier alone cannot tell
which instance to delete, so the helper makes its own `id` from three parts:

```mermaid
flowchart LR
    ID["1799796600 |<br/>1799793000 |<br/>8F2C01:abc123@google.com"]
    ID --> A["start<br/>when the instance starts now"]
    ID --> B["occurrence<br/>when the series planned it"]
    ID --> C["identifier<br/>from EventKit"]
```

The start and the occurrence are different when a person moved that instance. The Go code reads
only one thing from the `id`: `_R<date>` in the identifier, which tells that [the event stays in Google](#a-delete).

`series` is the opposite: it must be the same for all instances, because `R` finds the instances with it. Two cases
give an instance a different identifier, and the helper removes the added part:

```mermaid
flowchart LR
    A["abc123@google.com"] --> S["the series<br/>abc123@google.com"]
    B["abc123@google.com<b>/RID=821485800</b><br/>EventKit: one changed instance"] --> S
    C["abc123<b>_R20270201T223000</b>@google.com<br/>Google: this and following events"] --> S
```

The id of the calendar comes before the series, because the same event can be in two calendars.

## A delete

```mermaid
sequenceDiagram
    actor U as you
    participant T as termcal
    participant H as helper
    participant E as EventKit
    U->>T: y
    T->>H: delete, with the ids on stdin
    loop for each id
        H->>E: which events are at this start?
        E-->>H: the events
        H->>H: find the event with exactly this id
        H->>E: remove, only this event
        H-->>T: the id and the problem, which is empty after a delete
        T->>U: the progress
    end
    T->>H: events, to read the calendar again
```

- **Only this event:** the helper always uses the span `.thisEvent`. The other span, `.futureEvents`, also deletes
  all later instances.
- **An event that changed:** when an event moved after termcal read it, no event has this id. The helper then deletes
  nothing and reports "The event is not in the calendar now."
- **An event that stays in Google:** macOS cannot delete one instance of a series with `_R<date>` in its identifier.
  EventKit reports no problem, so the helper cannot know it. termcal warns before the delete.
- **One failure:** the helper saves each delete alone, so a failure does not stop the events after it. A failed event
  keeps its mark on the screen.
- **Stop:** `esc` stops the helper. The events that it did not delete stay. termcal then reads the calendar again,
  because the last delete can be complete with no report.

## Work on the helper

Build it, and then start termcal one time to install it:

```shell
task build
./bin/termcal calendars
```

You can also start the installed helper alone. Use the installed one and not the one in `bin/`, because macOS gives
the access to one path:

```shell
helper="$HOME/Library/Application Support/termcal/termcal-eventkit"
"$helper" calendars | jq
"$helper" events "$(date +%s)" "$(($(date +%s) + 7 * 86400))" | jq '.[].title'
```

`delete` changes your real calendar, and it does not ask first. Use a test event for it.

The Go tests use a shell script in place of the helper, so they also run on Linux. No automatic test runs the Swift
code: check a change of `main.swift` by hand, with a recurring test event.
