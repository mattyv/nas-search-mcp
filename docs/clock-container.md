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
