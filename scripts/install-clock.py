#!/usr/bin/env python3
"""Install a previously configured, isolated Routine Clock on the NAS."""
import argparse
import fcntl
import http.client
import json
import os
from pathlib import Path
import re
import secrets
import socket
import stat
import subprocess
import sys
import time

IMAGE = "ghcr.io/mattyv/nas-search-mcp:"
NAME = "routine-clock"
PREVIOUS = NAME + "-previous"
LABEL = "io.routine-clock.install"


def clock_image(image):
    if not re.fullmatch(re.escape(IMAGE) + "[0-9a-f]{40}", image):
        raise ValueError("Expected the verified main image with a full commit tag")
    return IMAGE + "clock-" + image[len(IMAGE):]


def private(path, uid, directory=False):
    info = path.lstat()
    kind = stat.S_ISDIR if directory else stat.S_ISREG
    if not kind(info.st_mode) or info.st_uid != uid or stat.S_IMODE(info.st_mode) != (0o700 if directory else 0o600):
        raise ValueError("Check clock path, ownership and permissions: " + path.name)


def settings(path):
    private(path, os.geteuid())
    values = {}
    for line in path.read_text().splitlines():
        key, sep, value = line.partition("=")
        if not sep or key in values or not value or any(c.isspace() for c in value):
            raise ValueError("Invalid clock setting")
        values[key] = value
    if set(values) != {"ROUTINE_ORIGIN", "ROUTINE_PARENTS"}:
        raise ValueError("Missing or unexpected clock settings")
    if not re.fullmatch(r"https://[a-zA-Z0-9.-]+\.ts\.net:8445", values["ROUTINE_ORIGIN"]):
        raise ValueError("Expected the private clock origin on port 8445")
    return values


def update(service):
    previous = service.existing()
    service.pull()
    if previous:
        service.snapshot()
        service.park()
    try:
        service.start()
        service.health()
    except Exception:
        try:
            service.discard()
        finally:
            if previous:
                service.resume()
        raise
    if previous:
        service.retire()


def docker(*args):
    return subprocess.run(["docker", *args], text=True, stdout=subprocess.PIPE,
                          check=True, timeout=600).stdout.strip()


def response(path, headers):
    client = http.client.HTTPConnection("127.0.0.1", 8085, timeout=3)
    try:
        client.request("GET", path, headers=headers)
        result = client.getresponse()
        return result.status, result.read(2**21)
    finally:
        client.close()


def free_listener():
    with socket.socket() as probe:
        probe.setsockopt(socket.SOL_SOCKET, socket.SO_REUSEADDR, 1)
        probe.bind(("127.0.0.1", 8085))


class Clock:
    def __init__(self, directory, image, vacuum=False):
        self.vacuum = vacuum
        self.root = directory
        self.image = image
        self.data = directory / "data"
        self.tablets = directory / "tablets"
        self.config = settings(directory / "clock.env")
        private(self.data, 65532, True)
        private(self.tablets, 65532)
        self.candidate = None

    def existing(self):
        names = docker("ps", "-a", "--format", "{{.Names}}").splitlines()
        if PREVIOUS in names:
            raise ValueError("Interrupted clock upgrade. Inspect the previous container first.")
        if NAME not in names:
            free_listener()
            return False
        label = docker("inspect", "--format", '{{ index .Config.Labels "' + LABEL + '" }}', NAME)
        if label != str(self.root):
            raise ValueError("Clock container belongs to another installation")
        return True

    def pull(self):
        docker("pull", self.image)

    def snapshot(self):
        db = self.data / "routine.sqlite3"
        if db.is_symlink() or not db.is_file():
            raise ValueError("Expected the installed clock database")
        destination = self.root / ("before-" + secrets.token_hex(8) + ".sqlite3")
        subprocess.run([sys.executable, "-I", str(Path(__file__).with_name("clock-backup.py")),
                        "backup", str(db), str(destination)], check=True, timeout=90)

    def park(self):
        docker("rename", NAME, PREVIOUS)
        try:
            docker("stop", "-t", "15", PREVIOUS)
            free_listener()
        except Exception:
            self.resume()
            raise

    def planner_mount(self):
        directory = self.root / "planner-ipc"
        if directory.is_symlink():
            raise ValueError("Refusing linked planner directory")
        if not directory.is_dir():
            return []
        return ["--mount", "type=bind,src=" + str(directory) + ",dst=/planner-ipc",
                "-e", "ROUTINE_PLANNER_SOCKET=/planner-ipc/clock.sock"]

    def vacuum_mount(self):
        if not self.vacuum:
            return []
        directory = self.root / "vacuum-ipc"
        if directory.is_symlink() or not directory.is_dir():
            raise ValueError("Expected a physical clock vacuum directory")
        return ["--mount", "type=bind,src=" + str(directory) + ",dst=/clock-vacuum,readonly",
                "-e", "ROUTINE_VACUUM_SOCKET=/clock-vacuum/control.sock"]

    def start(self):
        self.candidate = docker(
            "create", "--name", NAME, "--label", LABEL + "=" + str(self.root),
            "--network", "host", "--restart", "unless-stopped", "--user", "65532:65532",
            "--read-only", "--cap-drop", "ALL", "--security-opt", "no-new-privileges:true",
            "--memory", "192m", "--pids-limit", "64", "--stop-timeout", "15",
            "--env-file", str(self.root / "clock.env"), "-e", "ROUTINE_PORT=8085",
            "-e", "GOMEMLIMIT=96MiB", "-e", "GOMAXPROCS=1",
            "-e", "ROUTINE_DB=/clock/routine.sqlite3", "-e", "ROUTINE_TABLETS_FILE=/run/clock/tablets",
            "--mount", "type=bind,src=" + str(self.data) + ",dst=/clock",
            "--mount", "type=bind,src=" + str(self.tablets) + ",dst=/run/clock/tablets,readonly",
            *self.planner_mount(), *self.vacuum_mount(), self.image)
        docker("start", self.candidate)

    def health(self):
        for _ in range(20):
            try:
                if self.ready():
                    return
            except (OSError, http.client.HTTPException):
                pass
            time.sleep(1)
        raise RuntimeError("Clock failed its private startup checks")

    def ready(self):
        if docker("inspect", "-f", "{{.State.Running}}", self.candidate) != "true":
            return False
        if response("/", {})[0] != 403:
            return False
        if self.planner_mount() and not (self.root / "planner-ipc/clock.sock").is_socket():
            return False
        actor = self.config["ROUTINE_PARENTS"].split(",")[0]
        if response("/", {"Tailscale-User-Login": actor})[0] != 200:
            return False
        key = self.tablets.read_text().split()[1]
        status, data = response("/v1/offline", {"Authorization": "Bearer " + key})
        return status == 200 and json.loads(data)["version"] == 1

    def discard(self):
        if self.candidate:
            docker("rm", "-f", self.candidate)

    def resume(self):
        docker("rename", PREVIOUS, NAME)
        docker("start", NAME)

    def retire(self):
        docker("rm", PREVIOUS)


def record(directory, status, image):
    temp = directory / ("status-" + secrets.token_hex(8))
    with temp.open("x") as stream:
        print(status, image, file=stream)
    os.replace(temp, directory / "clock.status")


def install(directory, image, vacuum=False):
    if directory.resolve() != directory or "," in str(directory):
        raise ValueError("Use a physical absolute directory")
    private(directory, 0, True)
    with (directory / "install.lock").open("a") as lock:
        fcntl.flock(lock, fcntl.LOCK_EX | fcntl.LOCK_NB)
        record(directory, "checking", image)
        try:
            update(Clock(directory, image, vacuum))
        except Exception:
            record(directory, "failed", image)
            raise
        record(directory, "healthy", image)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--directory", required=True, type=Path)
    parser.add_argument("--image", required=True)
    parser.add_argument("--vacuum", action="store_true", help="Use the dedicated clock vacuum socket")
    args = parser.parse_args()
    os.umask(0o077)
    install(args.directory, clock_image(args.image), args.vacuum)
    print("Private clock health checks passed.")


if __name__ == "__main__":
    try:
        main()
    except (OSError, ValueError, RuntimeError, subprocess.SubprocessError) as error:
        sys.exit("Clock installation failed: " + str(error))
