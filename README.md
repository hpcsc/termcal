# termcal

A calendar for the terminal. It shows your calendars by day and by week, and deletes many events in one step. For
example, you can delete the instances of a recurring event between two dates, and keep all the others.

termcal shows the calendars of the macOS Calendar app: Google, iCloud, Exchange and others. It can also read your
Google calendars directly. It does not create or change events.

<img width="2290" height="1274" alt="image" src="https://github.com/user-attachments/assets/949e6042-837a-4be3-ad9b-64d4fdb56477" />

## Install

termcal needs macOS 14 or later. On Linux, it works only with [Google Calendar](docs/google.md). The install script also
needs `jq`.

```sh
sh <(curl -fsSL https://raw.githubusercontent.com/hpcsc/termcal/main/scripts/install.sh)
```

The script asks for the release channel, the version and the directory. The default directory is `~/.local/bin`, and
the script tells you when that directory is not in your `PATH`. To answer the questions about the channel and the
directory on the command line:

```sh
sh <(curl -fsSL https://raw.githubusercontent.com/hpcsc/termcal/main/scripts/install.sh) --channel release --dir ~/.local/bin
```

To install a newer version later, run `termcal update`.

## Quick start

1. To try the keys first, run `termcal --sample`. It shows sample events, and never reads or changes your calendars.
2. Open the macOS Calendar app. If your Google events are not there, add the account in System Settings > Internet
   Accounts.
3. Run `termcal`. On the first run, macOS asks you to give termcal access to your calendars. Choose **Allow Full
   Access**.

To use Google Calendar without the macOS Calendar app, follow [docs/google.md](docs/google.md). You need an OAuth client
in Google Cloud for it.

### Join a meeting

Go to the event and press `o`. termcal opens the link of Google Meet, Zoom, Microsoft Teams or Webex in your browser. An
event with a link has the sign `↗`.

### Delete a recurring event between two dates

1. Go to one instance of the event: `h` and `l` change the day, `j` and `k` change the event, and `[` and `]` change
   the week.
2. Press `R`. Type the first date, press `tab`, and type the last date. Then press `enter` to mark the instances.
3. Press `x` to see the list of the marked events. Press `y` to delete them, or `esc` to go back.

There is no undo in termcal.

### Delete many events of one day

1. Press `space` to mark one event, or `A` to mark all events of the day. To leave out a calendar, press `c` and hide
   it with `space` before you press `A`.
2. Press `x`, check the list, and press `y`.

Marks stay when you go to a different day or week, so one delete can take events of many days. Press `?` to see all
keys.

## More

[docs/cli.md](docs/cli.md) describes all keys and commands, the access to your calendars, and updates.
