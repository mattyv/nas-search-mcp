"""Release configuration must use immutable build inputs and narrow CI access."""
from pathlib import Path
import re

import pytest
import yaml

ROOT = Path(__file__).resolve().parents[1]
WORKFLOW = yaml.safe_load((ROOT / ".github/workflows/verify.yml").read_text())


@pytest.mark.parametrize("name", ["Dockerfile", "Dockerfile.oauth"])
def test_base_images_have_sha256_digests(name):
    images = re.findall(r"^FROM\s+(\S+)", (ROOT / name).read_text(), re.I | re.M)
    assert images
    for image in images:
        assert re.fullmatch(r".+@sha256:[0-9a-f]{64}", image), image


def test_actions_have_commit_pins_and_do_not_persist_credentials():
    for job in WORKFLOW["jobs"].values():
        for step in job["steps"]:
            if "uses" in step:
                assert re.fullmatch(r"[^@]+@[0-9a-f]{40}", step["uses"]), step
                if step["uses"].startswith("actions/checkout@"):
                    assert step["with"]["persist-credentials"] is False


def test_only_main_publication_can_write_packages():
    assert WORKFLOW["permissions"] == {"contents": "read"}
    jobs = WORKFLOW["jobs"]
    assert jobs["verify"]["permissions"] == {"contents": "read", "pull-requests": "read"}
    assert jobs["publish"]["permissions"] == {"contents": "read", "packages": "write"}
    assert jobs["publish"]["needs"] == "verify"
    assert jobs["publish"]["if"] == "github.event_name == 'push' && github.ref == 'refs/heads/main'"


def test_verify_checks_github_identity_before_build():
    steps = WORKFLOW["jobs"]["verify"]["steps"]
    assert steps[0]["name"] == "Check owner provenance"
    check = steps[0]["run"]
    assert "GITHUB_ACTOR_ID" in check and "GITHUB_REPOSITORY_OWNER_ID" in check
    assert ".author.id" in check and ".user.id" in check
    assert ".verification" not in check


def test_release_history_is_a_build_requirement():
    steps = WORKFLOW['jobs']['verify']['steps']
    index = next(i for i, step in enumerate(steps) if 'check-release.py' in step.get('run', ''))
    assert index == 2
    assert 'pull_request.base.sha' in steps[index]['env']['RELEASE_SHA']
    assert 'github.sha' in steps[index]['env']['RELEASE_SHA']
    assert '.committer.id' in steps[0]['run']
