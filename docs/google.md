# Google Calendar without the macOS Calendar app

termcal can read your calendars from two sources:

| | `macos`, the default | `google` |
| --- | --- | --- |
| Where the events come from | The Calendar app of macOS | The Google Calendar API |
| Works on | macOS | macOS and Linux |
| Setup | Add the account in System Settings | An OAuth client in Google Cloud, and `termcal login` |
| Calendars | Google, iCloud, Exchange and others | Google only |
| A delete reaches Google | At the next sync of macOS, but [not for each event](cli.md#events-that-stay-in-google) | Immediately |
| Email to the guests of a deleted event | Google decides | You decide |

Use `google` on Linux, or on a Mac that must not have the Google account in System Settings.

## Set up

You do this one time. All your Google accounts can use the same OAuth client.

1. Create a project in the [Google Cloud console](https://console.cloud.google.com/projectcreate).
2. Enable the [Google Calendar API](https://console.cloud.google.com/apis/library/calendar-json.googleapis.com) in it.
3. Go to **Google Auth platform > Branding**, click **Get Started**, and fill in a name and your email address. For
   the audience, select one of these:
   - **Internal**, when all your accounts are in the Google Workspace of the project.
   - **External**, for all other accounts. Then go to **Audience** and click **Publish app**. With the status
     "Testing", Google ends each sign-in after 7 days.
4. Go to **Google Auth platform > Clients**, click **Create Client**, and select the type **Desktop app**. Download
   the JSON file when Google shows the new client.
5. Sign in:

   ```shell
   termcal login --client-file ~/Downloads/client_secret_….json
   ```

   The browser opens. For an app of the type External, Google says that it did not verify the app. This is your own
   app, so click **Advanced** and continue. Select both permissions.

You can delete the JSON file after the first sign-in: termcal keeps the OAuth client together with the account.

In a Google Workspace, the admin can block the access of an app. Google then shows this in the browser.

## Use

```shell
termcal --source google              # the calendars of all accounts that you signed in to
termcal --source google calendars    # the list of these calendars
termcal login                        # add one more account
termcal logout me@example.com        # remove the sign-in of an account from this machine
```

To use Google each time, set `TERMCAL_SOURCE=google` in your shell. On Linux, `google` is the default.

`termcal logout` does not take the access away at Google, because that also signs out all other tools that use the same
Google Cloud project. To do it, go to [your connections](https://myaccount.google.com/connections).

## How the sign-in works

```mermaid
sequenceDiagram
    actor U as you
    participant T as termcal
    participant B as browser
    participant G as Google
    T->>T: listen on 127.0.0.1, on a free port
    T->>B: open the sign-in page
    U->>B: select the account and both permissions
    B->>G: consent
    G-->>B: go to 127.0.0.1 with a code
    B->>T: the code
    T->>G: the code and the PKCE verifier
    G-->>T: a refresh token
    T->>G: what is the main calendar?
    G-->>T: me@example.com
    T->>T: save the account
```

- **PKCE:** termcal sends the hash of a random text with the first request, and the text itself with the code. A
  program that steals the code cannot use it.
- **State:** termcal ignores an answer that does not have the random value of this sign-in.
- **Permissions:** termcal asks for two, `calendar.events` and `calendar.calendarlist.readonly`. It cannot create or
  delete a calendar, or see your email.
- **Where the sign-in is:** on macOS in the login Keychain, as the item `termcal`. On Linux in
  `~/.config/termcal/google-accounts.json`, which only you can read.

## Differences from the macOS source

- **Guests:** the list before a delete says if the guests get an email. The key `e` changes it. With no email, guests
  who do not use Google Calendar do not learn that you deleted the event.
- **Working locations:** termcal does not show them.
- **Hidden calendars:** each source has its own list, because the calendars have different ids.

## When it does not work

| Message | What to do |
| --- | --- |
| `Google does not accept the sign-in of … anymore` | Run `termcal login` again. When this happens each week, the app has the status "Testing": publish it. |
| `termcal needs both permissions` | Run `termcal login` again, and select both permissions in the browser. |
| `… is not the file of an OAuth client of the type "Desktop app"` | Create a new client with the type "Desktop app". |
| `Google answered: … has not been used in project … or it is disabled (403)` | Enable the Google Calendar API in the project. |
| `access_denied` in the browser | The app has the status "Testing" and your account is not a test user, or your admin blocks the app. |
