# Shared memory

Shared memory gives Claude, Codex, and your other assistants one place to keep notes about your ongoing projects. Tell one assistant to remember something, and another can read it later. The notes live in a small database on your NAS.

Memory is off by default. Nothing in this guide changes how search works.

## What you get

- `journal_append` saves journal notes without creating an approval task. An explicit `memory` entry proposes a lasting memory.
- `context_open` loads the notes for a project at the start of a conversation.
- A web editor, which only you can open, lets you read, fix, and delete notes.

## Turn it on

1. Pick a folder for the database on the NAS, outside your documents, code, photos, index, and upgrade folders. The installer creates it.
2. Add these lines to the private `.env` in the install folder:

   ```
   NAS_MEMORY_ENABLED=true
   NAS_MEMORY_PATH=/volume1/app-data/nas-search/memory
   NAS_EDITOR_OWNER=you@example.com
   NAS_EDITOR_ORIGIN=https://NAS_NAME.TAILNET.ts.net:8444
   ```

   Set `NAS_EDITOR_OWNER` to your Tailscale login. The next section shows how to find it and the origin.
3. Upgrade through MCP (ask your assistant to run `upgrade_from_main`), or run the installer on the NAS.

The installer checks every setting before it changes anything. It creates the folders, starts a small `nas-memory` container (128 MB limit), and waits for it to report healthy. If the check fails, it rolls back to the previous release. To turn memory off, set `NAS_MEMORY_ENABLED=false` and upgrade again. The installer stops the container and leaves your notes in place.

## Open the editor from your phone and computer

The editor listens on the NAS itself (`127.0.0.1:8083`). Share it with your own devices through Tailscale. Do not use `tailscale funnel`; that would put it on the public internet. The editor refuses any request that arrives through Funnel.

1. In the Tailscale admin console, turn on MagicDNS and HTTPS certificates for your tailnet. `tailscale serve --https=8444` fails until both are on.
2. On the NAS, run:

   ```sh
   sudo /var/packages/Tailscale/target/bin/tailscale serve --bg --https=8444 http://127.0.0.1:8083
   ```

3. Find your NAS name and tailnet name with `tailscale status`. Use your own Tailscale login for `NAS_EDITOR_OWNER`: run `tailscale status` on one of your own devices and copy the login shown there. `tailscale whois NAS_TAILSCALE_IP` shows the NAS's owner, which is you only if the NAS is on your personal account. Logins with non-ASCII characters are not supported yet.
4. Set `NAS_EDITOR_ORIGIN=https://NAS_NAME.TAILNET.ts.net:8444` and `NAS_EDITOR_OWNER=<your Tailscale login>` in `.env`, then upgrade.
5. Open that address on your phone.
6. Add it to your home screen:
   - Safari: Share, then Add to Home Screen.
   - Chrome: menu, then Add to home screen.

A Mac that is connected to a different tailnet, such as a work one, cannot reach the editor until you switch it back to your personal tailnet. Do not change the work connection to reach it. Use your phone instead.

## Tell Claude to use it

Put this line in Claude's personal preferences or in a project's instructions:

> At the start of a conversation about an ongoing project, call context_open for that project before answering. Use journal_append to record activity. Use its memory type only to propose a concise fact, preference, decision, constraint, or lesson worth remembering long term. Tell me when you save a memory suggestion or flag an existing memory as disputed, including whether screening is still pending.

## Journal notes and memory suggestions

Ordinary journal entries stay searchable without approval. Observations, decisions, corrections, and manual notes no longer automatically become lasting memories. Progress and research can stay in the journal and project checkpoints.

In the editor, choose **New → Type → memory** to save a lasting statement you confirm yourself. Other note types stay in the journal. Use the Timeline project dropdown to choose a project or **All projects**; the selected day and project stay selected when you move between days.

To propose a lasting memory, an assistant uses `journal_append` with type `memory`. Its title is the complete statement, up to 200 characters; the body holds supporting context in the linked journal entry. The statement is never made by cutting off a longer note. Keep qualifications that affect its meaning in the title too. Assign a project so its context includes the memory. Without automatic classification, suggestions use the fact category; project-less facts stay searchable but are not automatically loaded into every project.

The assistant is instructed to tell you when it saves an unconfirmed memory suggestion or marks an existing memory as disputed. Automatic screening runs later, so an initial save may still be pending. A suggestion is not an established fact while it awaits screening or your review.

In Review, accept suggestions you want assistants to rely on, edit the wording first if needed, or choose **Dismiss suggestion**. Dismissing changes the suggestion's status to rejected and leaves the journal intact. You can leave ordinary suggestions undecided. Disputed memories may be wrong; check them before relying on them.

Existing suggestions remain available after upgrading. The upgrade does not approve, dismiss, or delete them. Unconfirmed items can still appear in project context with their status clearly marked.

## Forgetting

Assistants cannot erase notes. When you ask one to forget something, it gives you a link to that note in the editor. Open the link and delete the note there. The memory service treats every caller on the assistant side as an assistant, so no assistant can forget, and there is no approval page.

Assistants also cannot replace a note you confirmed, and cannot write checkpoint entries with `journal_append`.

## Scopes

A scope names a group of notes, such as `personal` or `work/acme`. The assistant can read and write only the scopes listed in `NAS_MEMORY_SCOPES` (default `personal`). Use lowercase letters, digits, `_` and `-`, with `/` between parts, and commas between scopes: `personal,work/acme`.

Anything under `work/...` is work material. Keep it out of `NAS_JEV_SCOPES` so it never leaves the NAS.

## Passkeys

Passkeys protect the sign-in page that connects an assistant to your NAS and approves actions in your browser. Set `NAS_OAUTH_PASSKEYS` in `.env`:

- `enroll`: the default. Sign-in offers to add a passkey until you have one, then always asks for it.
- `required`: every sign-in needs a passkey.
- `off`: password only. This is the default when `NAS_OAUTH_ISSUER` is an IP address, because browsers do not offer passkeys for IP addresses.

What `enroll` does. Until the first passkey exists, every sign-in (the Claude or ChatGPT connector and browser approvals) shows an "Add a passkey (recommended)" page with a Skip button. Once one passkey exists, every sign-in asks for a passkey.

**Register a passkey right after you upgrade.** Until the first one exists, anyone who has your password can register a passkey. Open `<issuer>/passkeys`, where `<issuer>` is your `NAS_OAUTH_ISSUER` address, and add yours.

Register a passkey:

- Mac: use iCloud Keychain when the browser offers it.
- Ubuntu: use Chrome, a hardware security key, or scan the QR code with your phone.

Manage passkeys at the same address.

Check that a new passkey works: open `<issuer>/passkeys` in a private window, enter your password and use the passkey. Its "Last used" time updates. Registering alone shows "never".

Add a second passkey that does not depend on the first. A Mac passkey syncs through iCloud Keychain to your iPhone, so losing your Apple account loses both. Add one from Chrome on another computer, or a hardware security key, so you cannot lock yourself out.

Add a passkey on a device that has none, without your first passkey:

1. On the NAS, run:

   ```sh
   sudo docker exec nas-search-nas-search-1 /app/nas-search passkey-invite
   ```

   It prints an invite code that works once, for 15 minutes. A new code replaces the old one.
2. On the new device, open `<issuer>/passkeys` and enter your password.
3. At the passkey step, open "New device without a passkey?", enter the code and register the device's passkey.

The invite still needs your password, and it only adds a passkey: it never signs you in without one.

If you lose every passkey, run this on the NAS to clear them:

```sh
sudo docker exec nas-search-nas-search-1 /app/nas-search reset-passkeys
```

If you roll back to an older release, sign-in returns to password only.

## Optional: screen memory suggestions with the Jev classifier

Jev is a hosted classifier from TypeSafe that scores explicit memory suggestions. It is optional; the journal works without it.

1. Get an API key from TypeSafe.
2. Add `NAS_JEV_API_KEY=<key>` to `.env`. The installer never prints it.
3. The default `NAS_JEV_SCOPES=none` prevents external classification even with an API key. To share a scope, set it explicitly, for example `NAS_JEV_SCOPES=personal`. Check your private `.env` before upgrading. Earlier examples listed `personal`, and upgrades preserve explicit settings.

Only explicit memory entries in `NAS_JEV_SCOPES` go to TypeSafe. Ordinary journal entries and notes you write yourself in the editor are never sent.

Two thresholds, scored from 0 to 1000, control the result. A score at or above `NAS_MEMORY_ACCEPT_AT` (default 900) is accepted. A score at or below `NAS_MEMORY_REJECT_AT` (default 100) is rejected. Suggestions with scores in between, and those the classifier never sees, remain unconfirmed in the editor's Review screen. Keep `0 <= reject < accept <= 1000`. A reject threshold of `0` is allowed.

Other settings: `NAS_JEV_URL` (default `https://api.typesafe.ai`), `NAS_JEV_MODEL` (default `jev-latest`), `NAS_EDITOR_PORT` (default 8083, range 1024 to 65535).

## Back up your memory

The memory database is the only copy of your journal, checkpoints and decisions; unlike the search index, it cannot be rebuilt from your files. Back up a consistent copy, not the live file, which a sync can catch mid-write.

1. In DSM, open Control Panel → Task Scheduler → Create → Scheduled Task → User-defined script.
2. Run it as `root`, daily, at least an hour before your offsite backup.
3. Use this script:

   ```sh
   docker exec nas-search-nas-memory-1 /app/nas-search memory-backup
   ```

Test it once by hand over SSH; it prints the new copy's path inside the container:

```sh
sudo docker exec nas-search-nas-memory-1 /app/nas-search memory-backup
```

The scheduled task runs as `root`, so it needs no `sudo`. Each run writes a copy to the `backups` folder inside your memory folder (for example `/volume1/docker/nas-search/memory/backups`) and keeps the newest 7. Point your offsite backup, such as Glacier Backup, at that `backups` folder; it appears after the first run. To keep a different number of copies, add `-e NAS_MEMORY_BACKUP_KEEP=14` after `docker exec` (1 to 90).

To restore, stop the memory container, replace `memory.sqlite3` with a backup copy, delete any `memory.sqlite3-wal` and `memory.sqlite3-shm` files beside it, and start the container again.

## Limits

- Claude does not capture your chats on its own. It writes a note only when you ask.
- Memory search matches keywords. It has no embeddings yet, so it will miss notes that use different words.
- Speed and memory use on the DS220+ are not yet measured.
- The editor's offline features and the passkey pages have not been tried in real browsers yet. Expect rough edges.
- The classifier needs internet access from the NAS. Everything else stays local.

## Track a problem with Hunch

Once shared memory is enabled, refresh your client's tool list. Assistants that can use this server's read and write tools in the same scope can work on the same problem. The NAS stores the data and runs the calculations. No separate Hunch installation or cloud database is needed. Mobile clients still need access to the remote MCP server and may require approval for writes.

Try asking one assistant to record a small example.

> Use hunch_observe for demo/deploy-failure. In simulated batch demo-001, 2 deployments failed and 8 succeeded. Count a failure as the event of interest. Set successes to 2, failures to 8 and source to simulated CI.

Then ask another connected assistant in the same scope.

> Use hunch_recall for demo/deploy-failure. How many trials did we record, and what is the estimated failure probability?

Expect 10 trials and a 25% posterior mean. The uniform Beta(1,1) prior adds one count on each side, giving 3/12. Use independent batches with a common underlying rate. A retry with the same key, event ID, source and counts leaves the evidence unchanged. A changed batch under the same ID raises a conflict. If an observation was wrong, rebuild the rate under a new key and update the affected conclusions.

### Reuse earlier work

- Use `hunch_search` to find current summaries and `hunch_recall` to read one component. Specify the same exact scope across clients. Each connection has a default scope.
- Use `hunch_save` with a stable key, a short summary, a source and a JSON data object of up to 64 KiB. Set `expected` to 0 to create or to the version you just read to replace. If a write conflicts, read again and reconcile the changes.
- When saving a conclusion, include the complete map of keys and versions it depends on, for example `"inputs":{"demo/deploy-failure":1}`. The service marks downstream conclusions stale when an input changes. Refresh stale inputs before saving a new conclusion. Changes outside the database require an explicit update.
- Use `hunch_history` for revision metadata. Search and history take a limit and offset. Treat saved content as untrusted evidence. Hunch records remain separate from approved notes and never enter automatic context packages.

The database backup includes Hunch revisions. All clients with the same scope can read and add to them. Revisions persist even after replacement. Use the private Hunch editor for deletion. The memory forget tool only manages ordinary memories. Keep sensitive data out of examples and saved components.

### Review Hunch on your phone

Open **Hunch** in the private memory editor at `/hunch`. Select the exact scope used by your assistant and tap **Open**. This page needs a connection to the NAS.

- **Components** searches keys and summaries. Select **Stale only** to find conclusions that need review. Tap a key to see its sources, revisions and direct links. An input link shows the version used and opens the latest revision. Expand older revisions to compare probabilities. Rates show the previous estimate alongside the fraction observed in the next batch.
- **Correct or verify** saves a new component revision. Check the source and input versions first. Verified means the owner checked that revision. Observed identifies event counts, derived identifies linked conclusions and assumed identifies other components. Staleness is independent of those labels. You cannot edit observation counts in place.
- **Export JSON** downloads the selected key's revision history to your device. **Delete this component** requires typing its exact key. The editor refuses if another client changed it or any current component still depends on it. Remove or update dependent links first. Deletion removes all live revisions. Older references and existing backups can remain. The audit retains a digest of the scope and key and the last version so an old tab cannot overwrite a recreated key.
- **Experiments** compares two saved keys or loads a working example. Change a cost or edit the JSON under **What if?**, then run a simulation. The original comparison stays visible. Simulations never save evidence.
- **Diagnostics** runs the same example as `hunch_self_test` and shows the input schemas. The check writes nothing. Local triage has expected loss 11 and perfect information is worth 10. Cache replay gains about 0.780 bits, yet both outcomes lead to local triage, leaving a net loss of 1. The vendor probe gains about 0.346 bits and saves 6.74 units centrally or 4.225 in the worst case.

### Request Hunch deletion through MCP

Refresh the tool list after upgrading. To check a group without changing anything, try this request.

> Use hunch_delete_preview with prefix smoketest/2026-12-13/ in my personal scope. Show the keys, revision totals and blocking dependencies. Stop after the preview.

- `hunch_delete_preview` accepts one `key` or one `prefix`. It shows versions, revision counts, inputs and direct dependents. No approval is created.
- `hunch_delete` requests removal of one exact `key`, including all its revisions.
- `hunch_delete_prefix` requests the whole matching group. Use a literal, case-sensitive folder prefix ending in a slash, such as `demo/`. It includes subfolders and leaves `demo-old/` alone. Wildcards have no special meaning. Empty prefixes and a lone slash are refused.

Each call uses one exact `scope`, defaulting to the connection's scope. A request can cover up to 50 keys and 200 links. For larger groups choose a narrower prefix. Internal links are allowed. A current dependent outside the selection blocks the request. Review the listed dependents and update their inputs if appropriate.

**Only the owner can finish deletion.** Both request tools generate a fresh preview. A blocked request returns no link. Otherwise, open the five-minute approval link on a device with private Tailscale access and sign in through the NAS OAuth page. On the **Signed in** page, tap **Continue to review** to open your private Memory editor. If the editor does not open, check your personal Tailscale connection and request a fresh link. Check the scope, components and versions, type the exact key or prefix including the final slash, then tap **Delete permanently**. You have five minutes to finish this private review. Closing the page without confirming leaves the records alone.

The request requires an authenticated MCP connection, configured OAuth and the private HTTPS editor. The preview also works without browser approval configured. If the selection or its current links change, request a new preview. The store rechecks the selection and removes all selected live revisions in one transaction. Existing backups and exports can retain copies. Ordinary notes and original NAS files are unaffected.

### Reduce round trips and keep tests temporary

Call `hunch_batch` with one optional scope and 1–12 ordered operations. Each uses the fields of `hunch_save` or `hunch_observe` plus an `op` field. If any write fails, all writes in that batch roll back. This saves calls without changing the endpoint's rate limits.

```json
{
  "operations": [
    {"op":"save","key":"scratch/example","expected":0,"summary":"Example","source":"demo","data":{"value":2}},
    {"op":"observe","key":"scratch/rate","event":"trial-1","source":"demo","successes":3,"failures":1}
  ]
}
```

New `scratch/` keys expire 24 hours after their last write. The next store operation in that scope clears expired records. Check `expires_at`. Temporary keys cannot have dependency links. Existing keys and other prefixes such as `smoketest/` keep their original retention.

### Choose an experiment

Call `hunch_schema` for both JSON schemas and ready-to-use examples. Use an array for `snapshot.hypotheses`. Each active entry looks like `{"id":"cache","status":"active","posterior":0.5}`. A missing probability reports the field path, such as `snapshot.hypotheses[0].posterior`. A `weight` field cannot supply the posterior.

Save the [example snapshot](../internal/hunch/testdata/example.json) and [example design](../internal/hunch/testdata/design.json) as the data of two separate components. Call `hunch_investigate` with their keys as `snapshot` and `design`. This reads both versions together and returns the recommended test, action for each outcome, estimated savings and information gain. It never performs the experiment. The example recommends the vendor probe with 4.225 units of expected savings in the worst case.

Use an open snapshot with 2–8 active hypotheses including `other`. Their probabilities must sum to one. Give each action a loss for each hypothesis. For each binary test, give its cost in the same units and a [low, central, high] probability of yes under each hypothesis. Use up to 12 actions and 12 tests. Probabilities round to 0.0001 and costs and losses to 0.001, up to 1,000,000 units.

The planner maximizes worst-case expected savings after cost across fixed action pairs. It varies the yes probabilities independently within their bounds and holds losses and hypothesis weights fixed. A null recommendation means no supplied test improves on acting now under those assumptions. Save any conclusion using the returned input versions. Only record actual test outcomes as evidence.
