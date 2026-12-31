#!/usr/bin/env python3
"""Prepare a private clock installation on a Synology NAS."""
import argparse
import json
import os
from pathlib import Path
import re
import secrets
import shlex
import stat
import subprocess
import sys
from urllib.parse import urlsplit

TAILSCALE = "/var/packages/Tailscale/target/bin/tailscale"
CONTAINER = "nas-search-nas-search-1"
PORT = 8445
DEVICE_UID = 65532
IMAGE = "ghcr.io/mattyv/nas-search-mcp:"


def run(*args):
    return subprocess.run(args, check=True, text=True, stdout=subprocess.PIPE).stdout


def editor_directory():
    path = run("docker", "inspect", "--format", '{{ index .Config.Labels "com.docker.compose.project.working_dir" }}', CONTAINER).strip()
    if not path or not Path(path).is_absolute():
        raise ValueError("Could not discover the existing installation directory")
    return Path(path)


def read_editor_values(text):
    wanted = {"NAS_EDITOR_OWNER", "NAS_EDITOR_ORIGIN"}
    values = {}
    for line in text.splitlines():
        name, separator, value = line.partition("=")
        if separator and name.strip() in wanted:
            name = name.strip()
            if name in values:
                raise ValueError("Duplicate editor setting: " + name)
            parts = shlex.split(value, comments=True)
            if len(parts) != 1:
                raise ValueError("Invalid editor setting: " + name)
            values[name] = parts[0]
    if set(values) != wanted:
        raise ValueError("Existing .env must contain NAS_EDITOR_OWNER and NAS_EDITOR_ORIGIN")
    return values["NAS_EDITOR_OWNER"], values["NAS_EDITOR_ORIGIN"]


def clock_origin(origin):
    url = urlsplit(origin)
    if (url.scheme != "https" or not url.hostname or not url.hostname.endswith(".ts.net")
            or url.username or url.password or url.path not in ("", "/") or url.query or url.fragment):
        raise ValueError("Editor origin must be an HTTPS Tailscale host")
    return "https://{}:{}".format(url.hostname, PORT)


def validate_serve_status(status):
    if str(PORT) in status.get("TCP", {}):
        raise ValueError("Tailscale port 8445 is already occupied")
    if any(enabled and key.rsplit(":", 1)[-1] == str(PORT)
           for key, enabled in status.get("AllowFunnel", {}).items()):
        raise ValueError("Funnel is enabled on the clock port")
    if any(key.rsplit(":", 1)[-1] == str(PORT) for key in status.get("Web", {})):
        raise ValueError("Tailscale port 8445 is already occupied")


def check_serve():
    validate_serve_status(json.loads(run(TAILSCALE, "serve", "status", "--json") or "{}"))


def verify_private(path, directory, uid, mode):
    info = path.lstat()
    expected = stat.S_ISDIR(info.st_mode) if directory else stat.S_ISREG(info.st_mode)
    if not expected or info.st_uid != uid or stat.S_IMODE(info.st_mode) != mode:
        raise ValueError("Unsafe existing path: " + str(path))


def private_directory(path, uid):
    try:
        path.mkdir(mode=0o700)
        os.chown(path, uid, uid)
        os.chmod(path, 0o700)
    except FileExistsError:
        verify_private(path, True, uid, 0o700)


def private_file(path, content, uid):
    try:
        fd = os.open(str(path), os.O_WRONLY | os.O_CREAT | os.O_EXCL | os.O_NOFOLLOW, 0o600)
    except FileExistsError:
        verify_private(path, False, uid, 0o600)
        return path.read_text()
    with os.fdopen(fd, "w") as output:
        output.write(content)
        output.flush()
        os.fchown(output.fileno(), uid, uid)
        os.fchmod(output.fileno(), 0o600)
    return content


def prepare_files(directory, origin, parents):
    private_directory(directory, 0)
    private_directory(directory / "data", DEVICE_UID)
    env = "ROUTINE_ORIGIN={}\nROUTINE_PARENTS={}\n".format(origin, parents)
    if private_file(directory / "clock.env", env, 0) != env:
        raise ValueError("Existing clock.env does not match requested settings")
    token = "tablet {} {}\n".format(secrets.token_urlsafe(32), secrets.token_urlsafe(32))
    tablet = private_file(directory / "tablets", token, DEVICE_UID)
    if not re.fullmatch(r"tablet [A-Za-z0-9_-]{43} [A-Za-z0-9_-]{43}\n", tablet):
        raise ValueError("Existing tablets file is invalid")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--sha", required=True, help="40-character image commit SHA")
    parser.add_argument("--parent", action="append", help="parent identity; repeat for multiple parents")
    args = parser.parse_args()
    if not re.fullmatch(r"[0-9a-fA-F]{40}", args.sha):
        raise ValueError("--sha must be a 40-character commit SHA")
    if os.geteuid() != 0:
        raise ValueError("Run this script with sudo")
    base = editor_directory()
    owner, editor_origin = read_editor_values((base / ".env").read_text())
    origin = clock_origin(editor_origin)
    parents = ",".join(args.parent or [owner])
    if not parents or any(c.isspace() or c in "'\"\\" for c in parents):
        raise ValueError("Parent identities must not contain whitespace or quotes")
    check_serve()
    print("This will install the private clock at {} and expose {} through Tailscale.".format(base / "routine-clock", origin))
    if input("Type yes to continue: ").strip() != "yes":
        raise ValueError("Setup cancelled")
    directory = base / "routine-clock"
    prepare_files(directory, origin, parents)
    subprocess.run([sys.executable, str(Path(__file__).with_name("install-clock.py")), "--directory", str(directory), "--image", IMAGE + args.sha], check=True)
    check_serve()
    subprocess.run([TAILSCALE, "serve", "--bg", "--https=8445", "http://127.0.0.1:8085"], check=True)
    print("Private clock URL: " + origin)
    print("To pair, use the URL above followed by the two tokens after the device name. Keep these private. Read with sudo cat " + shlex.quote(str(directory / "tablets")))


if __name__ == "__main__":
    try:
        main()
    except (ValueError, OSError, subprocess.CalledProcessError, json.JSONDecodeError) as error:
        print("Clock setup failed: {}".format(error), file=sys.stderr)
        sys.exit(1)
