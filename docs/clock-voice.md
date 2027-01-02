# Voice controls

Open **Voice controls** on the private parent page. Choose the first provider and save a model for each provider. New installations start with Sonnet Medium and GPT-6 Luna as fallback. Existing settings without explicit models retain Luna and Haiku. Models use low effort unless labelled Medium. Stronger models may take longer and use more of your allowance. Fallback uses the other provider’s saved model. Request history shows the requested model for each new provider attempt. Use **Check sign-in** for CLI accounts and **Test timer** for the saved model. The test measures a sample twenty-minute TV request without starting anything. Enable hold-to-talk and save. Saving can take several seconds while the NAS prepares Codex.

Hold the microphone on a connected tablet. Grant microphone permission on the first attempt, then hold again. Wait for **Listening…**, speak and release. Try “Can we watch telly for twenty minutes?”, “How long is left?”, “Give us five more minutes” or “Stop the timer”. Repeat the full request when asked to clarify. Only quick timers can be changed. The NAS checks the current clock before applying a change. If the tablet loses contact, check the clock before trying again. Requests are never queued for later.

Anyone at a paired tablet can use this feature when enabled. Android prefers on-device English recognition but the system speech service may process audio online. The NAS receives the transcript and sends it and the current activity name to the chosen provider. Automatic fallback lets the other provider receive that input on failure. A clarification does not trigger fallback. The clock generates the final reply. Spoken replies need sound enabled and an installed offline English voice.

## Direct Claude API

In **Voice controls → Claude API key**, save a dedicated key for a single Claude workspace. Choose Claude and **Sonnet 5.6 · Medium · API** or **Haiku 5.5 · Low · API**, then save settings. Keep fallback enabled to try Codex on failure. **Check stored key** checks local storage only. **Test timer** sends a billable sample through the saved model without changing the clock. API access is billed separately and uses the same transcript, timer and vacuum permissions. A provider error can send the same input to the fallback provider.

The private worker uses /usr/bin/curl to contact the Anthropic Messages API with a ten-second network timeout. It stores the key in ~/.routine-clock/anthropic.key on the NAS. The directory must belong to the worker and have mode 0700. The key and optional anthropic.proxy file require mode 0600. The proxy file holds an HTTP proxy URL for HTTPS connections. Protect NAS backups and keep both files out of source control. Either parent can replace or remove the key without seeing it. Switch back to a CLI model before removing a key to avoid interrupted requests. Removing the local copy does not revoke the key in Anthropic’s console.

## Reconnect an account

Choose **Sign in again** in the provider section. Open the sign-in link and complete authorization yourself. For Codex enter the displayed code on the OpenAI site and return to **Check sign-in**. For Claude paste the one-time code into the private clock page and choose **Finish sign-in**. Never enter a provider password on the clock. The initiating parent has ten minutes to finish. This updates the account used by both tablets and any other use of the same NAS CLI profile. Use **Test timer** to confirm.

## NAS setup

Deploy the matching clock server and tablet version 0.5 or later. The worker runs outside the container under the non-root account that owns the signed-in executables in ~/bin/codex-nord and ~/bin/claude-nord. Keep the service on loopback. Its default port is 8086. Do not expose this port through the web proxy. The clock container uses host networking.

1. Copy scripts/clock_voice.py into the private service account’s home. In that account create a new secret once. Keep it separate from tablet credentials.

   ```sh
   (umask 077 && python3 -I -c 'import secrets; open("voice.token","x").write(secrets.token_urlsafe(48))')
   ```

2. As the administrator, copy voice.token to the clock data directory alongside routine.sqlite3 under the name routine.sqlite3.voice.token. Set owner 65532 and mode 0600 on the copy. Leave the original with the service account and mode 0600. Keep both out of source control and logs.
3. Launch the worker before the clock. For boot startup, schedule the same command as the service user with absolute paths in DSM Task Scheduler.

   ```sh
   python3 -I "$HOME/clock_voice.py" --token-file "$HOME/voice.token"
   ```

4. Verify both provider connections on the parent page. Enable voice only when ready. If the worker restarts separately, save settings again to prepare the model. Each provider gets up to 20 seconds to interpret a request. Tablet build 7 and later wait up to 50 seconds for both attempts and network overhead. Earlier builds may give up after 14 seconds. Check the clock before repeating a request.

To roll back, disable voice and save, stop the worker and disable its startup task. Remove both token files when retiring it. The clock requires no database migration.

## Diagnosing a missing confirmation

Open **Voice controls → Recent requests** and refresh after the request finishes. The NAS keeps the last 30 authenticated tablet attempts and parent tests in a private file beside the database. Both parents can see the words Android sent, the device label, Hong Kong time, elapsed time, each provider attempt and the result. Shared tablet credentials give both tablets the same label. Audio, raw provider responses, sign-in forms and credentials are excluded. A request that never reached the authenticated handler cannot appear. If you see Applied, check the clock before repeating the command. Logging failures do not prevent timer updates.

## Optional vacuum control

With the NAS vacuum service enabled, update the voice worker and restart it, then deploy the matching NAS and clock release. The NAS installer wires the dedicated socket automatically. A standalone clock reinstall needs the same --vacuum option to retain that connection.

In **Voice controls**, check **Allow vacuum cleaning and docking** and save. Anyone using the microphone on either paired tablet can now ask “Please start the robot vacuum” or “Send the vacuum back to the dock”. Mention the vacuum explicitly. Leave the second switch off to limit access to whole-floor cleaning and docking. Clear the first switch and save to disable vacuum control.

**Also allow full vacuum control** lets anyone using either paired tablet, including children, use all 25 vacuum operations supported by the NAS. Try “Vacuum the kitchen twice” or “How much battery does the vacuum have?” Status queries and ordinary cleaning controls can run immediately. Changes to maps, child lock and other settings, steering and other advanced commands require a second utterance. Listen to the proposed action before saying “confirm vacuum” within 30 seconds. For map elements, the count describes a complete replacement of that type, including removal when zero. The clock cannot display photos or maps by voice. Camera access still depends on the existing vacuum configuration.

Confirmation is shared across tablets with the same credential. It does not identify the speaker. Another accepted voice request, saving settings or a timer revision change invalidates the pending action.

An acceptance means the vacuum service accepted the command. If the clock cannot confirm, check the vacuum before speaking again. Each new utterance is a new request.

### Natural vacuum requests

With full control enabled, use the robot’s single-word name, ask to clean a mapped room, or say a saved shortcut name. For example, “Clean the bathroom please” can target that room while a TV timer runs. A recognised shortcut asks for “confirm vacuum” before starting. If several shortcuts sound alike, repeat the full name of the one you want. An active timer stays in place.

The NAS reads the vacuum name, room names and shortcut titles and caches them for one minute. For vacuum interpretation the selected voice provider and any fallback may receive those names. The clock looks up exact shortcut names locally first. Very large lists may be omitted from provider input. Voice history still contains the transcript sent by Android. After updating the NAS voice worker, restart it before installing the matching server.
