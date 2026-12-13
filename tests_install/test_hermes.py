"""The pilot stays independent of the production compose project."""
import json
import os
from pathlib import Path
import shutil
import subprocess

import pytest
import yaml

ROOT = Path(__file__).resolve().parents[1]
SCRIPT = ROOT / "scripts/hermes.sh"


def run(folder, *args):
    return subprocess.run(["sh", str(SCRIPT), str(folder), *args], capture_output=True, text=True)


def test_prepare_is_private_and_repeatable(tmp_path):
    env = tmp_path / ".env"
    env.write_text("NAS_TOKEN=owner-secret")
    env.chmod(0o600)
    for _ in range(2):
        result = run(tmp_path, "prepare")
        assert result.returncode == 0, result.stderr
        assert "owner-secret" not in result.stdout + result.stderr
    lines = env.read_text().splitlines()
    assert lines[0] == "NAS_TOKEN=owner-secret"
    tokens = [s.split("=",1)[1] for s in lines if s.startswith("NAS_HERMES_TOKEN=")]
    assert len(tokens) == 1 and len(tokens[0]) == 64
    assert tokens[0] not in result.stdout + result.stderr
    assert (tmp_path / "hermes.env").stat().st_mode & 0o077 == 0
    assert run(tmp_path, "up").returncode != 0


def test_refuse_symlink_and_broad_telegram_access(tmp_path):
    target = tmp_path / "private"
    target.write_text("NAS_TOKEN=private\n")
    env = tmp_path / ".env"
    env.symlink_to(target)
    assert run(tmp_path, "prepare").returncode != 0
    assert target.read_text() == "NAS_TOKEN=private\n"
    env.unlink()
    target.rename(env)
    env.chmod(0o600)
    assert run(tmp_path, "prepare").returncode == 0
    (tmp_path / "hermes.env").write_text("TELEGRAM_ALLOWED_USERS=*\nTELEGRAM_BOT_TOKEN=test\n")
    assert "numeric" in run(tmp_path, "up").stderr


def test_private_gateway():
    config = yaml.safe_load((ROOT / "hermes/config.yaml").read_text())
    assert config["platform_toolsets"] == {"telegram":["nas"], "cli":["nas"]}
    assert config["unauthorized_dm_behavior"] == "ignore"
    nas = config["mcp_servers"]["nas"]
    assert nas["url"] == "http://nas-search:8080/hermes/mcp"
    assert nas["headers"]["Authorization"] == "Bearer ${NAS_HERMES_TOKEN}"
    assert set(nas["tools"]["include"]) == {"search","find_files","list_folders","browse",
        "read_file","read_document","hunch_search","hunch_history","hunch_recall","hunch_investigate"}


@pytest.mark.skipif(not shutil.which("docker"), reason="needs Compose")
def test_isolation():
    result = subprocess.check_output(["docker","compose","-p","nas-hermes","-f",
        str(ROOT / "compose.hermes.yaml"),"config","--format","json"],
        env=dict(os.environ,NAS_TOKEN="owner-secret",NAS_HERMES_TOKEN="a"*64), text=True)
    assert "owner-secret" not in result
    gateway = json.loads(result)["services"]["gateway"]
    assert "@sha256:" in gateway["image"]
    assert gateway["user"] == "10000:10000"
    assert not gateway.get("ports") and not gateway.get("privileged")
    assert gateway["read_only"] and gateway["cap_drop"] == ["ALL"]
    assert int(gateway["mem_limit"]) == 512 * 1024**2
    assert [v["target"] for v in gateway["volumes"]] == ["/opt/data"]
    assert gateway["volumes"][0]["type"] == "volume"
    assert "NAS_HERMES_TOKEN" in (ROOT / "compose.yaml").read_text()


def test_no_owner_credential_reuse(tmp_path):
    token = "d" * 64
    env = tmp_path / ".env"
    env.write_text(f"NAS_TOKEN='{token}'\nNAS_HERMES_TOKEN={token}\n")
    env.chmod(0o600)
    result = run(tmp_path, "prepare")
    assert result.returncode != 0
    assert token not in result.stdout + result.stderr


def test_can_stop_after_revocation(tmp_path):
    binary = tmp_path / "docker"
    binary.write_text('#!/bin/sh\nfor arg do last=$arg; done\ntest "$last" = down\n')
    binary.chmod(0o700)
    result = subprocess.run(["sh", str(SCRIPT), str(tmp_path), "down"],
        env=dict(os.environ, PATH=str(tmp_path)+":"+os.environ["PATH"]))
    assert result.returncode == 0
