# Refresh release inputs

Review pins monthly and when a supplier publishes a security update. Use an owner-authored pull request. No update bot needs write access.

1. For each action in `workflows/verify.yml`, check the upstream release notes and resolve the reviewed tag with `gh api repos/OWNER/REPO/commits/TAG --jq .sha`. Check that the release and commit belong to the expected repository. Update the full commit and its version comment together.
2. For each Dockerfile base, use `docker buildx imagetools inspect IMAGE:TAG` and verify the intended platform is listed. Copy the top-level manifest digest after the tag in every matching stage. The legacy local OAuth build needs the exact pinned image available locally before offline use.
3. Run `python -m pytest tests_install/test_build_pins.py` and review the full Verify and test run before merging. Check the image digest after publication.

## Check and publish a release

Use a reviewed checkout of main with Python 3 and the authenticated GitHub CLI. Copy the full 40-character main SHA from the successful workflow run. Run the check without publishing first.

```sh
python3 -I scripts/check-release.py FULL_MAIN_SHA
python3 -I scripts/check-release.py FULL_MAIN_SHA --publish vX.Y.Z --notes-file NOTES.md
```

Every reachable commit must have a GitHub author linked to the owner and a committer linked to the owner or GitHub web-flow. Nine older Claude commits remain as exact SHA exceptions in the host script. Every squash from v0.2.2 onward must also have a merged owner PR from this repository with a complete owner-attributed commit list. The PR and merge checks use GitHub account IDs and accept unsigned commits. Attribution cannot establish who typed the code or who controlled an account.

Missing records, a rewritten baseline, unexpected identities and incomplete API pages stop verification. Split pull requests exceeding GitHub's 250-commit API limit. CI checks PR history before building and rechecks the merged history before publishing an image. The release command additionally requires the owner account and successful verification and image publication for that exact main SHA. An existing tag stops publication. If the tag was created and release creation subsequently failed, inspect the tag and release state before recovery. Do not move an existing tag.

Direct manual GitHub releases outside this script do not run this command. The NAS follows verified main builds. Updating the protected host worker separately adds the full reachable-history check on the NAS. It relies on CI for the original PR lists.
