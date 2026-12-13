"""Release provenance fixtures. No network, git identity or GPG required."""
import runpy
from pathlib import Path

import pytest

SHA = 'f' * 40
OWNER = {'id': 2927241}
REPO = {'id': 1414288455}


def check(api):
    script = Path(__file__).parents[1] / 'scripts/check-release.py'
    return runpy.run_path(str(script))['check_merged_pr'](api.__getitem__, SHA)


def fixture(count=101):
    rows = [dict(sha='%040x' % i, author=OWNER, committer=OWNER) for i in range(1, count + 1)]
    rows[-1]['committer'] = {'id': 19864447}  # GitHub web-flow
    pr = dict(number=25, user=OWNER, merged_at='2026-12-13', merge_commit_sha=SHA,
              base=dict(ref='main', repo=REPO), head=dict(repo=REPO, sha=rows[-1]['sha']))
    return {
        '/commits/' + SHA + '/pulls': [pr],
        '/pulls/25': dict(pr, merged=True, merged_by=OWNER, commits=count),
        **{'/pulls/25/commits?per_page=100&page=%d' % (i // 100 + 1): rows[i:i+100]
           for i in range(0, count, 100)},
    }


@pytest.mark.parametrize('count', [1, 100, 101, 250])
def test_rechecks_every_unsigned_pr_commit(count):
    assert check(fixture(count)) == count


@pytest.mark.parametrize('key,value', [
    ('merged_by', None), ('merged_by', {'id': 5}), ('user', {'id': 5}),
    ('head', dict(repo={'id': 7}, sha='%040x' % 101)),
    ('base', dict(ref='other', repo=REPO)), ('merge_commit_sha', 'b' * 40),
    ('commits', 0), ('commits', True), ('commits', 251), ('commits', 102),
    ('number', 99), ('merged', False),
])
def test_requires_matching_owner_merge(key, value):
    api = fixture()
    api['/pulls/25'][key] = value
    with pytest.raises(ValueError):
        check(api)


@pytest.mark.parametrize('page,index,key,value', [
    (1, 20, 'author', {'id': 123}), (1, 22, 'author', None),
    (2, 0, 'committer', {'id': 123}), (2, 0, 'author', {'login': 'mattyv'}),
    (1, 5, 'sha', '%040x' % 1), (2, 0, 'sha', '%040x' % 1),
    (1, 2, 'sha', None), (2, 0, 'sha', 'b' * 40),
])
def test_rejects_untrusted_or_incomplete_pr_history(page, index, key, value):
    api = fixture()
    api['/pulls/25/commits?per_page=100&page=%d' % page][index][key] = value
    with pytest.raises(ValueError):
        check(api)


@pytest.mark.parametrize('response', [[], None, [{}]])
def test_missing_merge_association(response):
    api = fixture()
    api['/commits/' + SHA + '/pulls'] = response
    with pytest.raises(ValueError):
        check(api)


def test_release_checks_prior_squashes_too():
    script = Path(__file__).parents[1] / 'scripts/check-release.py'
    check = runpy.run_path(str(script))
    anchor = check['worker']['HISTORY_ANCHOR']
    middle = 'e' * 40
    calls = []
    def fetch(path):
        calls.append(path)
        if path == '/commits/' + middle + '/pulls':
            return []
        return fixture(1)[path]
    with pytest.raises(ValueError, match='matching owner'):
        check['check_squashes'](fetch, [SHA, middle, anchor])
    assert calls[-1] == '/commits/' + middle + '/pulls'


@pytest.mark.parametrize('issue', ['other-account', 'changed-main', 'failed-check', 'tag-conflict', 'ok'])
def test_publish_never_creates_release_on_mismatch(issue, tmp_path, monkeypatch):
    import subprocess
    import sys
    main = runpy.run_path(str(Path(__file__).parents[1] / 'scripts/check-release.py'))['main']
    worker = main.__globals__['worker']
    def history(api, sha, output):
        if issue == 'failed-check':
            raise ValueError('incomplete')
        output.append(sha)
        return 71
    worker['check_history'] = history
    worker['resolve_verified_main'] = lambda fetch: 'a'*40 if issue == 'changed-main' else SHA
    main.__globals__['github'] = fixture(1).__getitem__
    monkeypatch.setattr(subprocess, 'check_output', lambda _: b'{"id":1}' if issue == 'other-account'
                        else b'{"id":2927241}')
    calls = []
    def run(cmd, check):
        assert check
        calls.append(cmd)
        if issue == 'tag-conflict':
            raise subprocess.CalledProcessError(1, cmd)
    monkeypatch.setattr(subprocess, 'run', run)
    notes = tmp_path / 'notes.md'
    notes.write_text('Release')
    monkeypatch.setattr(sys, 'argv', ['script', SHA, '--publish', 'v0.2.3', '--notes-file', str(notes)])
    if issue == 'ok':
        main()
        assert len(calls) == 2 and 'sha=' + SHA in calls[0] and '--verify-tag' in calls[1]
    else:
        with pytest.raises((ValueError, subprocess.CalledProcessError)):
            main()
        assert len(calls) == int(issue == 'tag-conflict')
