# Private clock container

Use a separate Compose project for the clock. Keep its configuration and data outside the build context. The service runs as UID and GID 65532. Verify this identity is isolated on the host.

| Setting | Value |
| --- | --- |
| `ROUTINE_ORIGIN` | Exact HTTPS origin of the private parent page |
| `ROUTINE_PARENTS` | Comma-separated Tailscale logins for the parents |
| `ROUTINE_DATA_DIR` | Absolute path to a dedicated local directory owned by 65532, mode 0700 |
| `ROUTINE_TABLETS_FILE` | Absolute path to a separate regular file owned by 65532, mode 0600, mounted read-only |

Create both paths first. For each tablet, write one line with a unique device name, read token and write token separated by spaces. Use letters, digits, underscores or hyphens, up to 64 characters for the name. Generate each token independently from 32 random bytes encoded as unpadded base64url. Keep the file private and recreate the container after replacing it.

Validate with `docker compose -p routine-clock --env-file /private/clock.env -f compose.clock.yaml config --quiet`. This checks configuration without starting the service. Verify file ownership, back up the clock database and confirm the memory limit on the target before deployment.

Host networking lets a trusted Tailscale Serve proxy reach `127.0.0.1:8085`. Other host processes can also reach this address. Use only on a trusted host where untrusted clients cannot supply identity headers. Keep Funnel disabled. The clock has no published ports or access to the search and memory volumes.

## First installation from a verified release

Use the setup script from the exact verified main commit after the clock image has been published. Keep the three scripts setup-clock.py, install-clock.py and clock-backup.py together in a trusted directory. Run `sudo python3 -I scripts/setup-clock.py --sha FULL_COMMIT` on the NAS. This is an alternative to the manual Compose deployment above. Choose one installation method.

The script uses the existing search installation directory and its private editor origin and owner. It proposes a separate private Tailscale Serve HTTPS origin on port 8445. Check the displayed host before confirming. To specify both parent identities, pass `--parent FIRST_LOGIN --parent SECOND_LOGIN`. Without these options only the editor owner is allowed. Check that Tailscale permits the parent devices to reach the port and the listener is isolated from untrusted callers. Keep the clock off Funnel.

Use the printed URL on a device on the personal tailnet. For tablet pairing use that URL, a space, the read token, a space and the command token. Exclude the first field of the tablets file, which is the device name. Keep the file and screen private. Stop if you cannot verify the URL.

## Updates and recovery

After enrollment the main installer detects routine-clock/clock.env and attempts the matching clock image after the primary health checks. MCP upgrade status reports search service health. Check routine-clock/clock.status separately for the clock result. The clock runs independently of the editor. The clock-specific MCP tools remain demo-only.

The host installer snapshots the database into a fresh private before-*.sqlite3 file before replacing a running clock. Review backup storage and remove obsolete copies when safe. A failed candidate is removed and the previous container is restarted with the same data. To rehearse restoration use `python3 -I scripts/clock-backup.py restore SOURCE NEW_FILE`. The tool checks integrity and schema and refuses existing destinations. Keep the restored file private. Never replace a live database.
