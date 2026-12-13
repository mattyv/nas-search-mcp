#!/usr/bin/env python3
"""Check GitHub attribution for a release and its original pull request."""
import argparse
import json
import subprocess
import re
import runpy
from pathlib import Path

worker = runpy.run_path(str(Path(__file__).with_name('upgrade-host.py')))


def check_merged_pr(api, sha):
    """Reject incomplete results, including GitHub's 250-commit PR API cap."""
    if not isinstance(sha, str) or not re.fullmatch('[0-9a-f]{40}', sha):
        raise ValueError('Invalid release SHA')
    try:
        matches = [p for p in api('/commits/' + sha + '/pulls') if worker['owner_merge'](p, sha)]
        if len(matches) != 1:
            raise ValueError('Expected exactly one matching owner pull request')
        number = matches[0]['number']
        if type(number) is not int or number < 1:
            raise ValueError('Invalid pull request number')
        path = '/pulls/' + str(number)
        pr = api(path)
        if (pr['number'] != number or pr['merged'] is not True or not worker['owner_merge'](pr, sha)
                or not worker['owner'](pr['merged_by']) or pr['head']['sha'] != matches[0]['head']['sha']):
            raise ValueError('Cannot confirm a matching owner merge')
        count = pr['commits']
        if type(count) is not int or not 1 <= count <= 250:
            raise ValueError('Cannot verify PR commit count (GitHub limit 250)')

        seen = set()
        for offset in range(0, count, 100):
            page = api(path + '/commits?per_page=100&page=' + str(1 + offset // 100))
            if not isinstance(page, list) or len(page) != min(count - offset, 100):
                raise ValueError('Incomplete or inconsistent PR commit page')
            for item in page:
                oid = item['sha']
                if not re.fullmatch('[0-9a-f]{40}', oid) or oid in seen:
                    raise ValueError('Invalid or duplicate PR commit')
                if not worker['owner_commit'](item):
                    raise ValueError('Owner attribution failed for PR commit ' + oid)
                seen.add(oid)
        if len(seen) != count or page[-1]['sha'] != pr['head']['sha']:
            raise ValueError('PR commit list does not match the merged head')
        return count
    except (KeyError, TypeError, AttributeError) as exc:
        raise ValueError('Missing or malformed GitHub PR evidence') from exc


REPO = 'mattyv/nas-search-mcp'


def github(path):
    return json.loads(subprocess.check_output(['gh', 'api', 'repos/' + REPO + path]))


def check_squashes(api, squashes):
    return sum(check_merged_pr(api, sha) for sha in squashes)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('sha', help='Exact main commit to verify')
    parser.add_argument('--publish', metavar='VERSION', help='Create a GitHub release after successful CI')
    parser.add_argument('--notes-file', type=Path)
    args = parser.parse_args()
    if args.publish is not None and (not re.fullmatch(r'v[0-9]+\.[0-9]+\.[0-9]+', args.publish)
                                     or not args.notes_file or not args.notes_file.is_file()):
        parser.error('Publishing requires a vX.Y.Z version and an existing --notes-file')
    squashes = []
    count = worker['check_history'](github, args.sha, squashes)
    originals = check_squashes(github, squashes)
    print(f'Checked {count} reachable commits including the nine documented historical exceptions.')
    print(f'Checked {originals} original commits across {len(squashes)} merged PRs since v0.2.2 inclusive.')
    if args.publish is None:
        return

    # Reuse the protected worker checks against GitHub with the CLI's authenticated transport.
    resolve = worker['resolve_verified_main']
    account = json.loads(subprocess.check_output(['gh', 'api', 'user']))
    if not worker['owner'](account) or resolve(github) != args.sha:
        raise ValueError('Publication requires the owner and the verified main build')
    # Pin the tag first. An existing tag must never silently redirect publication.
    subprocess.run(['gh', 'api', '--method', 'POST', 'repos/' + REPO + '/git/refs',
                    '-f', 'ref=refs/tags/' + args.publish, '-f', 'sha=' + args.sha], check=True)
    subprocess.run(['gh', 'release', 'create', args.publish, '--repo', REPO, '--verify-tag',
                    '--notes-file', str(args.notes_file.resolve())], check=True)


if __name__ == '__main__':
    main()
