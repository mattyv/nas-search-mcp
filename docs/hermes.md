# Try Hermes on the NAS

Hermes is an optional Telegram assistant for the NAS. It runs in a separate container and uses a remote language model. It can search and read the same allowed folders as the private NAS server. With shared memory enabled, it can also read Hunch evidence and compare experiments. Other clients can keep recording observations.

This pilot needs a NAS server build that includes the Hermes endpoint. The Hunch-only v0.2.0 release does not include it. Use a trusted copy of the matching repository on the NAS. No local image build is needed once the NAS image has been published.

## Before starting

- The helper expects the standard installer project, Docker Compose, OpenSSL and a private installation directory. The gateway uses the existing nas-search_default network. It publishes no host port.
- Use a dedicated Telegram bot, one numeric Telegram user ID and a ChatGPT account with Codex access. The provider's usage limits apply. Sign in only through the device flow. Keep bot credentials out of chat.
- The remote model can receive retrieved excerpts. Telegram handles your messages. The gateway's private Docker volume holds chat history, model credentials and configuration. Keep that volume private. Never mount NAS shares or the Docker socket into Hermes.
- The gateway has a 512 MiB memory ceiling and low CPU shares. The offline process used about 374 MiB RSS in one development check before Telegram or inference. The upstream filesystem was about 3.3 GB unpacked. Allow additional space for image updates and persistent state. On a 2 GB NAS, check available memory and free disk first. Stop the pilot if search slows down or the gateway restarts. Performance on the DS220+ has not been measured.

## Set up

Run these commands from the repository root on the NAS. Replace the example directory with the directory that contains your installed NAS service's private .env file.

```sh
install_dir=/path/to/private/nas-search
sudo sh scripts/hermes.sh "$install_dir" prepare
```

This adds one random, independent NAS_HERMES_TOKEN to the private settings and creates hermes.env next to them. It does not restart search. Apply the normal NAS service upgrade using a build with Hermes support so the server loads the credential. Leave the default [shared memory](memory.md) scopes in place only if you want the bot to read Hunch components in all those scopes.

Use a private editor to fill in TELEGRAM_ALLOWED_USERS with one positive numeric account ID and TELEGRAM_BOT_TOKEN with the token from BotFather in hermes.env. Leave both files readable only by their owner. Do not reuse the NAS owner token.

```sh
sudo sh scripts/hermes.sh "$install_dir" login
sudo sh scripts/hermes.sh "$install_dir" check
sudo sh scripts/hermes.sh "$install_dir" up
sudo sh scripts/hermes.sh "$install_dir" status
```

Login seeds the restricted profile on first use and starts device authorization. Follow the prompts in your browser. The check command tests the private connection. Expect six file tools, plus four Hunch tools if shared memory is enabled. Start only after that check succeeds. Send the bot a private message asking it to list the folders it can access or recall a known Hunch component. Check memory use in Container Manager.

The NAS service enforces the read-only list independently. The gateway cannot save evidence, upload, create download links, run upgrades or control a vacuum through that endpoint. It shares the private listener's existing network exposure. Do not forward this port publicly. Use a fresh project volume for the pilot. Login preserves existing configuration, including any customization you make later.

## Stop or revoke

```sh
sudo sh scripts/hermes.sh "$install_dir" down
```

This stops the gateway and keeps its state. To revoke NAS access, also remove NAS_HERMES_TOKEN from the private NAS settings and apply the normal service upgrade. Revoke the Telegram token and model authorization separately if retiring the gateway. Do not delete the shared memory database.
