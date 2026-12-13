# Refresh release inputs

Review pins monthly and when a supplier publishes a security update. Use an owner-authored pull request. No update bot needs write access.

1. For each action in `workflows/verify.yml`, check the upstream release notes and resolve the reviewed tag with `gh api repos/OWNER/REPO/commits/TAG --jq .sha`. Check that the release and commit belong to the expected repository. Update the full commit and its version comment together.
2. For each Dockerfile base, use `docker buildx imagetools inspect IMAGE:TAG` and verify the intended platform is listed. Copy the top-level manifest digest after the tag in every matching stage. The legacy local OAuth build needs the exact pinned image available locally before offline use.
3. Run `python -m pytest tests_install/test_build_pins.py` and review the full Verify and test run before merging. Check the image digest after publication.
