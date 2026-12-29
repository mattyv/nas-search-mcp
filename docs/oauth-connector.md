# Claude web and mobile connector

This optional connector lets Anthropic's cloud access the folders authorized for this MCP service. OAuth does not prevent an authorized client from receiving the contents of those files. If MCP upgrades are enabled, both private bearer and public OAuth clients need this listener to request an upgrade approval link. The owner must then complete fresh browser OAuth sign-in and explicitly approve the upgrade.

Use a dedicated OAuth listener for the public connector. Keep the private bearer-token listener on a trusted LAN or private network. Do not publish the private listener through Funnel or expose it directly to the internet.

## Configure the service

Keep `.env` owned by an administrator and readable only by that account. Never paste its contents, passwords, hashes, tokens, or client secrets into chat or commit them. Generate a unique password and a bcrypt hash using the project's password setup process; do not pass plaintext in shell arguments, shell history, or environment variables.

Set the OAuth values in the private `.env`:

| Setting | Value |
|---|---|
| `NAS_ALLOWED_FOLDERS` | Explicit client-visible folder names, such as `Documents,Code,Photos`; an empty value denies file access. |
| `NAS_OAUTH_ISSUER` | Public HTTPS origin, such as `https://NAS_PUBLIC_HOST`, without `/mcp`. |
| `NAS_OAUTH_CLIENT_ID` | The registered public client ID. |
| `NAS_OAUTH_PASSWORD_HASH` | Bcrypt hash of the owner sign-in password; never the plaintext password. |
| `NAS_OAUTH_CLIENT_SECRET_HASH` | Optional bcrypt hash for a confidential client; leave empty for a public PKCE client. |
| `NAS_OAUTH_CHATGPT_REDIRECT` | Optional exact ChatGPT callback URL shown in its plugin builder. Keep it in the private NAS `.env`; leave empty unless connecting ChatGPT. |
| `NAS_DOWNLOAD_URL` | Optional private origin for file links. Empty uses the OAuth issuer when configured. |

Verify the physical source directories before deployment. Mount them read-only and expose only the intended client-visible names. The OAuth listener should bind to host loopback and be published only through the HTTPS route. Keep private bearer access on its intended private listener.

## Publish the OAuth listener

Before enabling public access, confirm the service's issuer metadata is correct, anonymous MCP requests receive an authentication challenge, authenticated requests are scoped to approved folders, and public routes do not reveal management pages or health endpoints. Test from a network outside the NAS LAN.

If using Tailscale Funnel, check your tailnet's HTTPS and Funnel policies first. Limit Funnel permission to the NAS device that hosts the service. Preserve other Tailscale devices, accounts, exit-node settings, and local-LAN access. Get explicit owner approval before changing Funnel state or tailnet ACLs.

Configure Funnel to forward HTTPS traffic to the OAuth listener's loopback port. Keep the private bearer listener unpublished. Verify the public `/mcp` endpoint presents the expected OAuth challenge and that metadata uses the same public origin. Do not publish a real endpoint or tailnet address in repository documentation.

In Claude web, add a custom connector using the public MCP URL `https://NAS_PUBLIC_HOST/mcp`. Select the registered OAuth client, leave the secret blank for a public PKCE client, and complete sign-in and consent. Use the exact callback URI shown by Claude's current connector UI. Confirm access with a harmless search. Configure mobile separately and verify its tool calls before relying on it.

## ChatGPT plugin setup

New MCP connections can register a public OAuth client automatically through the
advertised `/register` endpoint. Use the public server URL
`https://NAS_PUBLIC_HOST/mcp`, select OAuth when the client asks, and complete the
NAS password and consent page. Registration does not grant file access. Public
clients use PKCE with `S256` and do not need a client secret.

Callbacks are restricted to supported ChatGPT callback paths, the exact Claude
callback, strictly validated local loopback callbacks, and callbacks already
configured by the owner. Each registration binds its own exact callback URLs.
The server accepts only `files:read` for these clients; first-party browser
approvals use a separate scope and cannot be obtained through registration.

Existing pre-registered connections remain valid. For a builder using
**User-Defined OAuth Client**, use the existing public `NAS_OAUTH_CLIENT_ID` and
its exact configured callback. Recreating that kind of connector can change its
callback and requires updating `NAS_OAUTH_CHATGPT_REDIRECT`; automatic registration
avoids reusing the old connector's callback. Never paste a client secret or NAS
password into chat. OpenAI's [OAuth guidance](https://developers.openai.com/plugins/build/auth)
describes both registered-client and dynamic-registration flows.

Registration requests have separate rate and storage limits. An unused
registration expires after fifteen minutes. After owner consent, the registration remains valid until revoked, even when
its access and refresh tokens expire. Anonymous registration can temporarily exhaust
capacity for new clients; it cannot displace active registrations or disable the
existing pre-registered client. Retry after pending registrations expire. The
owner's existing revoke-all operation also removes dynamic registrations.

### Staying signed in on a local client

Local clients such as a Claude Code helper can renew automatically if they
register a single HTTP callback on `127.0.0.1` or `::1` and request refresh
tokens. Each successful renewal starts another seven days. Opening the editor
alone does not extend that window. After seven days without renewal, or after
revocation, sign in again. An upgrade cannot restore expired credentials.
Access tokens still last ten minutes. Other MCP registrations keep the fixed
seven-day refresh deadline from sign-in.

A discovery response alone does not prove a new connection works. Test from an
empty client store through registration, password consent, PKCE exchange and an
authenticated tool call. The regression suite also exercises this flow with the
independent Python MCP SDK. Verify the final ChatGPT sign-in in the live app.

## Open files from Claude

When `NAS_OAUTH_ISSUER` is set, Claude can create tap-to-open links under the same public origin. A public file link requires fresh browser OAuth sign-in, including the NAS password. Successful sign-in unlocks only that link in that browser for up to ten minutes. The link also expires after its configured lifetime. Never enter the password in Claude chat. Links and passwords must not be logged.

Set `NAS_DOWNLOAD_URL` to a private address to keep file links off the public route. Private links use their unguessable URL as the credential, so do not forward them. Changing the file or removing its folder from `NAS_ALLOWED_FOLDERS` invalidates the link. Links retain the configured file-size limit.

## Revoke access

Remove the custom connector from the client, remove its OAuth grant using the service's revocation procedure, and disable the public route if no public clients should connect. Revoking OAuth grants invalidates browser access to public file links; the links also expire within their configured lifetime. Before resetting Funnel, inspect and preserve any unrelated private Serve mappings.

Authentication limits and lockouts apply per expiring login session. Start a new browser sign-in after a locked session. These limits reduce application-level abuse but cannot guarantee availability during sustained network or resource attacks.

## Search reports “Too Many Requests”

Signed-in MCP requests can wait up to two minutes for capacity when another search is busy. Status and upgrade requests retain a separate execution slot. The service still bounds queued work and request rates; an exhausted allowance, full queue, or expired wait can return HTTP 429 with `Retry-After: 1`. A client or proxy may cancel sooner.

Retry after the indicated delay and reduce simultaneous searches if errors continue. Repeated failures during a single search need investigation using the service's rejection reason, such as `work_busy` or `call_rate`; avoid including credentials or document contents when sharing logs. This longer authenticated wait is available from v0.1.3 and takes effect after deployment.
