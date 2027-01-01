# Routine Clock parent preview

Run `go run -tags sqlite_fts5 ./cmd/routine-clock -demo` from the repository root and open the printed loopback URL on this computer. Stop with Control-C to discard the temporary SQLite database. The demo uses a simulated parent. Only displays deliberately connected to this preview see its changes.

1. Start **Get dressed** for 15 minutes.
2. Start **Breakfast** while dressing is active. The page shows who started the current step, when it began, its deadline and time remaining.
3. Choose **Keep** to leave everything unchanged, **Replace** to change the active step or **Queue** to add breakfast after the current routine.
4. Open two tabs. Change the routine in one and try to confirm the old request in the other. The page should ask you to review the changed routine.

Use **Refresh** for an updated snapshot. Departure dates and times use Hong Kong time. Durations range from one minute to 24 hours. A queued departure needs to fall after the preceding steps. The page consumes missed transitions when a request arrives. Automatic browser updates and undo are pending. The private service supports manual tablet enrollment.

## Private service boundary

The non-demo process listens on 127.0.0.1 port 8085. It expects a dedicated absolute SQLite path in `ROUTINE_DB`, a single HTTPS origin without a trailing slash in `ROUTINE_ORIGIN` and comma-separated parent logins in `ROUTINE_PARENTS`.

Only run it on a trusted host behind a private Tailscale Serve proxy that supplies the authenticated identity and strips caller-supplied identity headers. A local caller with access to the listener can impersonate a parent. Keep it off the LAN and public internet. Keep the clock on a separate origin from the memory editor. See the [isolated container configuration](clock-container.md) for deployment prerequisites.

See D073 in [the decision log](../decisions/README.md) for the verification boundary and remaining release checks.

## Read-only display preview

The Android debug preview reads `GET /v1/display` through an emulator loopback connection. The disposable demo accepts the public test header `Authorization: Bearer local-preview-only`. That value cannot authorize parent operations.

Outside the demo the route is disabled by default. A separate random `ROUTINE_DISPLAY_TOKEN` of at least 32 bytes enables it for private HTTPS use behind the trusted proxy. Keep credentials out of URLs, logs and source control. This initial read-only interface does not yet support individual device revocation or offline edits.

## Enroll a tablet

The private service enables offline and command routes only when a dedicated device file is configured. Use the [private container instructions](clock-container.md) for the file format and permissions. A direct process can use an absolute path in `ROUTINE_TABLETS_FILE` and override the loopback port with `ROUTINE_PORT`. The default is 8085. Port zero chooses a temporary port for integration tests.

The tablet uses a different line from the server file. Give the parent the private HTTPS origin, read token and command token separated by single spaces. Keep this line out of messages, URLs and logs. In the idle clock's PIN-protected settings choose **Link to NAS**. The tablet checks both credentials against the same database and device before saving. Each read token permits display and seven-day reads. Each command token permits parent review and fixed-deadline timer commands. Neither grants parent web access. The live clock accepts MCP calls through the authorized NAS connector.

Remove the device row and restart the private service to revoke access. Remove the file setting entirely when disabling the last device. Revocation stops new requests. Offline copies can keep running until expiry. Disconnect in the tablet parent panel to remove its saved link and cached week.

## Two-way local test

A disposable demo uses public test credentials. Its parent review endpoint is `GET /v1/review`. The preview sends one fixed deadline at a time to `POST /v1/commands`. Commands carry the demo instance, UUID, expected revision, choice, activity and absolute deadline. The service checks the revision at commit. Retrying the same payload after a lost reply returns the receipt. A new demo requires fresh confirmation. A queued edit must finish after all earlier steps. The persistent service requires an enrolled tablet for these endpoints.

## Weekly planner

Open `/planner` on the parent origin. Save a named template with up to 12 steps, choose weekdays and enter a finish time. The seven-day view uses Hong Kong time. For example, 15 minutes to dress, 20 for breakfast and two to brush teeth begin at 7:10 for a 7:47 departure. Midnight as a finish means the end of that day.

Saving the same template name updates all its uses. Remove schedules before deleting their template. Date exceptions can replace part of a day or mark the entire day off. Overlapping entries at the same priority are rejected. A change that interrupts a running scheduled step must wait until that step ends.

Use **Refresh holidays** to import public dates from 1823. Only schedules with holiday skipping enabled use the saved dates. A failed refresh preserves the previous list. Use **Refresh school breaks** for the [Australian International School Hong Kong calendar](https://www.aishk.edu.hk/about-aishk/calendar). Enable **Skip AISHK school breaks** on each weekly schedule that should stop during vacations and staff days. Enable both checkboxes for school mornings that also skip Hong Kong public holidays. Date exceptions remain independent. Existing rules keep their prior behaviour until edited.

The school list uses general student dates for 2026 and 2027. The 216 dates include weekends within breaks. In January 2027 the general return is on the 25th. Reception and Prep have orientation on the 26th and start classes on the 27th. Add date exceptions to adjust individual starts. No pupil information is stored by the importer.

Refresh is manual. Both links and PDF digests must match the reviewed versions. If the school revises a file or removes a link, the last saved dates stay in place. Check the school's current page and use date exceptions until the new calendar is reviewed. No dates are extrapolated into 2028. The demo uses fictional personal events.

The demo database disappears when the process stops. The debug display receives resolved steps while connected. It can continue through the cached week without calculating recurrence locally.

## Live planner and timers through the NAS connector

After upgrading an enrolled NAS, reconnect your NAS connector and review the family clock permission. Existing planner grants retain schedule access. Live timers require a new sign-in that explicitly includes timer access. The OAuth connector offers six tools. The private file token and the tablet credentials do not grant connector access.

1. Read `routine_week` for saved templates, rules and the current revision.
2. Use `routine_template` to save ordered steps. Reusing a name changes all its schedules. Read the week again to get the new revision.
3. Use `routine_schedule` with index -1 for a new rule. For example, mask 127 and end_minute 1200 finish every day at 8 pm Hong Kong time. Read the week again to confirm the result. Review a stale or conflicting change before trying again.

4. Read `routine_state` for the current timer, remaining minutes, queue and live revision. Use this revision for timer commands.
5. Use `routine_timer` with a unique ID, choice `start` and a name. For TV time supply `minutes` such as 20. For Leave home supply `finish_hk` such as `2027-01-04 08:15`. If another activity is running, ask the parent whether to keep it, replace it or queue the request. To keep it, stop. Otherwise return the confirmation with the same request and the chosen action.
6. Use `routine_adjust` with a fresh ID and action `extend` plus whole minutes, or `cancel` without minutes. Extensions apply only to duration timers. Cancellation advances the queue or resumes the schedule. Neither changes weekly rules.

After a stale revision or overlap, read the state and review the change with the parent. An extension that would displace a future routine is refused in full. Retry a lost response with the original command ID and unchanged input.

The installer binds only the dedicated planner socket directory into the search container. It adds no network listener. There is no need to paste the tablet pairing line into a chat.

## Local MCP preview

The disposable demo can share its temporary SQLite database with a local MCP client. Calendar imports through MCP remain limited to this demo.

Generate a fresh random credential of at least 32 bytes in a local secret manager. Supply it to the demo process as `ROUTINE_DEMO_MCP_TOKEN`. Start the demo as above and point a local Streamable HTTP client to `/mcp` on its printed loopback origin. Configure the client to send the same secret as a bearer token. Keep it out of URLs and logs. Without a suitable token the route stays disabled. Browser origins are rejected. This setup does not make the service reachable from a hosted assistant.

| Tool | How to use it |
| --- | --- |
| routine_state | Read the live revision, current activity, initiator and remaining minutes. Times are Unix milliseconds. |
| routine_timer | Send a unique id, revision, name, choice of start and either minutes or deadline_ms. For a lost response retry the identical request. |
| routine_week | Read seven local days, templates, rule indices, holiday count and the separate planner revision. |
| routine_template | Supply expected planner revision, action save or delete and name. Include ordered steps with name and minutes for save. |
| routine_schedule | Supply expected planner revision, action and index. Append with -1. For a weekly save include template, mask and end_minute. Monday to Friday uses 31. For a day off use date and an explicit empty template. |
| routine_calendar | List the fictional preview candidates and saved copies. |
| routine_import | Supply expected and action. Save needs key, start_ms, end_ms and a label for timed activities. Set follow only with parent consent. Freeze and delete need the key. Refresh checks all followed events without a key. |
| routine_school | Supply expected planner revision to verify both AISHK calendars and import school closures. Set skip_school on weekly rules independently of skip_holidays. |
| routine_holidays | Supply expected planner revision to refresh the public 1823 list. This makes an external request. |

On a timer conflict, tell the parent who started the activity, its start time, deadline and remaining minutes. Ask whether to keep, replace or queue. Keep requires no further request. For the other choices retain the returned confirmation and original command details, changing only the choice. If stale, read again and ask for a fresh decision. The credential authorizes all nine demo tools. The server checks the conflict was returned for this request. The client must obtain the human decision.

## Disconnected display preview

The loopback demo serves `GET /v1/offline` to its display client. One response contains the current state, preview instance, live and planner revisions, and ordered activity intervals through the end of the seventh Hong Kong calendar date including today. Empty gaps are idle. The response omits initiators, command IDs and template names. The public demo token must never be used for real household data.

The service reads the plan and live journal together. The active step and any queued commands run first. The original schedule resumes where the queue finishes. The debug tablet retains one snapshot per preview port across app restarts on the same boot. After a reboot, reopening the app can restore an unexpired week if automatic time is enabled and the new boot began at or after the saved server observation. If those checks fail, reconnect to refresh the schedule. Android automatic time is an assumption about clock accuracy. It cannot establish the true time while offline. The private service shares the same offline response format with enrolled tablets.

## Selected Google Calendar events

Open **Calendar** from the weekly planner. The disposable demo always uses fictional events, even when the machine has Google settings. Try the swimming lesson and choose a short display name. Check the weekly planner, then remove the saved copy. All-day events can mark days off. Removing a copy leaves the source event unchanged.

The service rechecks your selection before saving a fixed copy by default. Choose to follow an occurrence to accept time changes and explicit cancellations. Stop following to keep its current times. The parent label stays the same when an event moves.

Use **Refresh followed events** in the demo. The private service also checks every 15 minutes while any followed occurrence has time left. Its last automatic result is shown until restart. If an occurrence disappears, falls outside the import window or switches between timed and all-day, review it. The service keeps the whole batch unchanged. Freeze or remove the affected copy to unblock the others. Expired copies stay in the planner until removed.

A parent exception can override the affected interval. A selected timed activity can run on an imported day off. Overlapping selections of the same kind are rejected. A running step is protected. The calendar page lists saved copies even when the source is unavailable.

### Private service configuration

Only configure the persistent service on the trusted host described above. Both allowed parents can see the source titles on the calendar page. Choose a calendar they may both read.

On a Mac connected to the same tailnet as the clock, open the private calendar page as an allowed parent. Check that it mentions the Mac helper before you begin.

1. Enable the Google Calendar API in your Google Cloud project. Configure consent and create a [Desktop app OAuth client](https://developers.google.com/identity/protocols/oauth2/native-app). Download its JSON outside the checkout. Keep it private.
2. In Google Calendar settings, choose the calendar and copy **Integrate calendar → Calendar ID**. Use the explicit ID, even for your own calendar.
3. From the NAS repository on the Mac, run the command below. Substitute your file, trusted clock origin without a trailing slash, and calendar ID. Verify the hostname before signing in.

```sh
go run ./cmd/clock-calendar-connect \
  --client "$HOME/Downloads/client_secret_clock.json" \
  --origin 'https://HOST.TAILNET.ts.net:8445' \
  --calendar 'family@group.calendar.google.com'
```

Approve access in the browser within five minutes. Check Terminal for success, reload **Calendar**, then select the events to import. Connecting alone adds nothing to the planner. The [read-only events permission](https://developers.google.com/workspace/calendar/api/auth) covers events across the account. The clock reads just the specified calendar via [Events.list](https://developers.google.com/workspace/calendar/api/v3/reference/events/list). For narrower access, use an account that can only see the intended calendar.

The Mac sends the desktop client credentials, calendar ID and refresh token to the private clock over HTTPS. The clock checks calendar access before replacing any connection. It stores these values in a private file beside the database (`<ROUTINE_DB>.google`, mode 0600). Protect that directory and any filesystem snapshots. The SQLite backup excludes this file. Access tokens stay in memory and renew on demand. If Google revokes access or a [testing grant expires](https://developers.google.com/identity/protocols/oauth2#expiration), repeat setup.

**Disconnect Google Calendar** removes local credentials and keeps saved copies. To revoke permission at Google, remove the app in your Google Account as well. If switching calendars, freeze any followed events from the old calendar first.

Legacy deployments can still supply both `ROUTINE_GOOGLE_CALENDAR_ID` and `ROUTINE_GOOGLE_ACCESS_TOKEN` as private server settings. Either setting disables managed sign-in. Remove both and restart the service to use the helper.

### Import limits

- The list covers today and six more Hong Kong dates. It requests individual occurrences, keeps confirmed events on whole-minute boundaries and limits each event to 31 days. A date-only end excludes the return day. Each fetch allows eight pages of 250 results, one MiB per page and six seconds in total. Oversized or incomplete reads fail without replacing saved data.
- The planner keeps up to 128 selections. The journal retains previous versions after removal. A stored selection contains a calendar-scoped key, times, kind, follow preference and chosen label. The display receives the resolved times and chosen label. A label can still disclose information if the parent enters it.

The Google adapter has been tested with simulated replies. No live account or NAS deployment was used.

## Private tablet updates

An allowed parent can open **/tablet-update** on the private clock origin to download the current Android package. The first installation needs this browser download or the private GitHub release. Future paired installs can fetch updates in the app. No GitHub credentials belong on the tablets or the NAS.

Publish from the signing Mac with the Android repository's `tools/publish_tablet_update.py --origin https://HOST.TAILNET.ts.net:8445` using Python 3. It verifies the release locally before upload. The private parent route accepts a same-origin POST with APK content type, known length up to 32 MiB, X-Clock-Version and X-Clock-SHA256. A new upload replaces the previous download. Keep the parent identity and host trusted. The server checks the transfer digest, not the signing certificate. Use the verified publisher for every upload.

The server stores one private file next to the database with a .apk suffix and a metadata header. Use the HTTP endpoint to retrieve an installable APK. A tablet read credential permits GET /v1/update and GET /v1/update.apk only for update access. The app checks version, package identity, release flag and signing certificate before offering an update. The clock can continue without an update if the server has no file.
