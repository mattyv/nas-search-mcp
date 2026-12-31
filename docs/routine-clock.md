# Routine Clock parent preview

Run `go run -tags sqlite_fts5 ./cmd/routine-clock -demo` from the repository root and open the printed loopback URL on this computer. Stop with Control-C to discard the temporary SQLite database. The demo uses a simulated parent. It cannot affect a tablet or a live routine.

1. Start **Get dressed** for 15 minutes.
2. Start **Breakfast** while dressing is active. The page shows who started the current step, when it began, its deadline and time remaining.
3. Choose **Keep** to leave everything unchanged, **Replace** to change the active step or **Queue** to add breakfast after the current routine.
4. Open two tabs. Change the routine in one and try to confirm the old request in the other. The page should ask you to review the changed routine.

Use **Refresh** for an updated snapshot. Departure dates and times use Hong Kong time. Durations range from one minute to 24 hours. A queued departure needs to fall after the preceding steps. The page consumes missed transitions when a request arrives. Live updates, tablet enrollment, calendar feeds, editing a week, undo and MCP commands are pending.

## Private service boundary

The non-demo process listens on 127.0.0.1 port 8085. It expects a dedicated absolute SQLite path in `ROUTINE_DB`, a single HTTPS origin without a trailing slash in `ROUTINE_ORIGIN` and comma-separated parent logins in `ROUTINE_PARENTS`.

Only run it on a trusted host behind a private Tailscale Serve proxy that supplies the authenticated identity and strips caller-supplied identity headers. A local caller with access to the listener can impersonate a parent. Keep it off the LAN and public internet. Keep the clock on a separate origin from the memory editor. No deployment configuration is included in this preview.

See D073 in [the decision log](../decisions/README.md) for the verification boundary and remaining release checks.

## Read-only display preview

The Android debug preview reads `GET /v1/display` through an emulator loopback connection. The disposable demo accepts the public test header `Authorization: Bearer local-preview-only`. That value cannot authorize parent operations.

Outside the demo the route is disabled by default. A separate random `ROUTINE_DISPLAY_TOKEN` of at least 32 bytes enables it for private HTTPS use behind the trusted proxy. Keep credentials out of URLs, logs and source control. This initial read-only interface does not yet support individual device revocation or offline edits.

## Two-way local test

Only a disposable demo accepts tablet commands. Its parent review endpoint is `GET /v1/review`. The preview sends one fixed deadline at a time to `POST /v1/commands`. Commands carry the demo instance, UUID, expected revision, choice, activity and absolute deadline. The service checks the revision at commit. Retrying the same payload after a lost reply returns the receipt. A new demo requires fresh confirmation. A queued edit must finish after all earlier steps. Neither endpoint is enabled in the persistent service.

## Weekly planner

Open `/planner` on the parent origin. Save a named template with up to 12 steps, choose weekdays and enter a departure time. The seven-day view uses Hong Kong time. For example, 15 minutes to dress, 20 for breakfast and two to brush teeth begin at 7:10 for a 7:47 departure. Midnight as a finish means the end of that day.

Saving the same template name updates all its uses. Remove schedules before deleting their template. Date exceptions can replace part of a day or mark the entire day off. Overlapping entries at the same priority are rejected. A change that interrupts a running scheduled step must wait until that step ends.

Use **Refresh holidays** to import public dates from 1823. Only schedules with holiday skipping enabled use the saved dates. A failed refresh preserves the previous list. Add school closures as date exceptions. Refresh is manual. There is no school or personal calendar connection in this preview.

The demo database disappears when the process stops. The display learns scheduled steps while connected. It cannot calculate a future week independently while disconnected.
