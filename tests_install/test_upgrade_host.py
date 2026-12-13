import importlib.util
import io
import json
import tarfile
from pathlib import Path

import pytest


def module():
    spec = importlib.util.spec_from_file_location('upgrade_host', Path(__file__).parents[1] / 'scripts/upgrade-host.py')
    mod = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(mod)
    return mod


def test_recovery_maintenance_lock_defers_upgrade_without_consuming_request(tmp_path, monkeypatch):
    import fcntl
    m = module()
    calls = []
    monkeypatch.setattr(m, 'process_request', lambda path: calls.append(path))
    with (tmp_path / '.deployment.lock').open('a') as lock:
        fcntl.flock(lock, fcntl.LOCK_EX | fcntl.LOCK_NB)
        assert m.process_once(tmp_path) is False
    assert calls == []
    m.process_once(tmp_path)
    assert calls == [tmp_path]


def test_installer_inherits_deployment_lock(tmp_path, monkeypatch):
    m = module()
    captured = []
    monkeypatch.setattr(m.subprocess, 'run', lambda args, **kwargs: captured.append(kwargs))
    with (tmp_path / '.deployment.lock').open('a') as lock:
        m.DEPLOYMENT_LOCK_FD = lock.fileno()
        m.run_installer(['/bin/sh', 'installer'], None)
        assert captured[0]['pass_fds'] == (lock.fileno(),)


def test_env_is_data_and_preserves_spaces(tmp_path):
    env = tmp_path / '.env'
    env.write_text("NAS_INDEX_PATH='/data/My Index'\nNAS_TOKEN=$(touch /tmp/never)\nNAS_UID=1000\n")
    assert module().read_env(env)['NAS_INDEX_PATH'] == '/data/My Index'


@pytest.mark.parametrize('name,kind', [('../escape', 'file'), ('root/link', 'link'), ('/absolute', 'file')])
def test_archive_rejects_escape_and_links(tmp_path, name, kind):
    archive = tmp_path / 'a.tar.gz'
    with tarfile.open(archive, 'w:gz') as tar:
        info = tarfile.TarInfo(name)
        if kind == 'link':
            info.type = tarfile.SYMTYPE
            info.linkname = '/etc/passwd'
        tar.addfile(info)
    with pytest.raises(ValueError):
        module().extract_archive(archive, tmp_path / 'out')


def test_requires_exact_successful_main_push_and_publication():
    m = module()
    sha = 'a' * 40
    run = {'head_sha': sha, 'head_branch': 'main', 'event': 'push', 'status': 'completed', 'conclusion': 'success', 'name': 'Verify and test'}
    jobs = [{'name': 'verify', 'conclusion': 'success'}, {'name': 'publish', 'conclusion': 'success'}]
    assert m.verified_run(run, jobs, sha)
    for key, value in [('head_sha', 'b'*40), ('event', 'pull_request'), ('status', 'in_progress')]:
        assert not m.verified_run(dict(run, **{key: value}), jobs, sha)
    assert not m.verified_run(run, jobs[:1], sha)


def test_process_uses_fixed_commit_and_keeps_errors_private(tmp_path, monkeypatch):
    m = module()
    monkeypatch.setattr(m.os, 'chown', lambda *args: None)
    install = tmp_path / 'install'
    install.mkdir()
    data = tmp_path / 'index'
    data.mkdir()
    (install / '.env').write_text(f"NAS_INDEX_PATH='{data}'\nNAS_DOCUMENTS_PATH=/m\nNAS_PHOTOS_PATH=/p\nNAS_CODE_PATH=/c\nNAS_UID=1\nNAS_GID=2\nNAS_BIND_IP=127.0.0.1\n")
    (install / 'current-image').write_text('ghcr.io/mattyv/nas-search-mcp:' + 'b' * 40 + '\n')
    queue = install / 'upgrades'
    queue.mkdir()
    (queue / 'request.json').write_text('{"action":"upgrade_main"}')
    monkeypatch.setattr(m, 'resolve_verified_main', lambda: 'a'*40)
    def fail(*args):
        raise RuntimeError('secret token')
    monkeypatch.setattr(m, 'install_commit', fail)
    assert m.process_once(install)
    status = json.loads((queue / 'status.json').read_text())
    assert status['state'] == 'failed'
    assert status['installed_commit'] == 'b'*40
    assert status['target_commit'] == 'a'*40
    assert status['started_at'] <= status['finished_at']
    assert status['failure_reason'] == 'The installer could not complete deployment; credentials and index are preserved.'
    assert 'secret' not in json.dumps(status)
    assert not (queue / 'request.json').exists()


def test_install_pins_download_and_image_without_shell(tmp_path, monkeypatch):
    m = module()
    sha = 'b' * 40
    seen = {}
    def download(url, output, limit):
        seen['url'] = url
        with tarfile.open(fileobj=output, mode='w:gz') as tar:
            content = b'#!/bin/sh\n'
            entry = tarfile.TarInfo('project/scripts/install-nas.sh')
            entry.size = len(content)
            tar.addfile(entry, io.BytesIO(content))
    def run(args, **kwargs):
        seen['args'] = args
        assert not kwargs.get('shell')
        assert kwargs['check'] and 'timeout' not in kwargs
        assert Path(args[1]).read_text() == '#!/bin/sh\n'
    monkeypatch.setattr(m, 'download', download)
    monkeypatch.setattr(m.subprocess, 'run', run)
    env = dict.fromkeys(['NAS_DOCUMENTS_PATH', 'NAS_PHOTOS_PATH', 'NAS_CODE_PATH', 'NAS_INDEX_PATH'], '/source with spaces')
    env.update(NAS_UID='1', NAS_GID='2', NAS_BIND_IP='127.0.0.1')
    m.install_commit(tmp_path, env, sha)
    assert seen['url'].endswith('/' + sha)
    assert 'ghcr.io/mattyv/nas-search-mcp:' + sha in seen['args']
    assert '/source with spaces' in seen['args']


def test_archive_expansion_budget(tmp_path, monkeypatch):
    m = module()
    monkeypatch.setattr(m, 'MAX_EXPANDED', 1)
    archive = tmp_path / 'archive.tgz'
    with tarfile.open(archive, 'w:gz') as tar:
        entry = tarfile.TarInfo('project/large')
        entry.size = 2
        tar.addfile(entry, io.BytesIO(b'xx'))
    with pytest.raises(ValueError, match='too large'):
        m.extract_archive(archive, tmp_path / 'out')


@pytest.mark.parametrize('action,verified,expected,stage', [
    ('upgrade_main', True, 'succeeded', None),
    ('upgrade_main', False, 'failed', 'main_verification'),
    ('arbitrary_command', True, 'failed', 'request_validation'),
])
def test_request_outcomes(tmp_path, monkeypatch, action, verified, expected, stage):
    m = module()
    install = tmp_path / 'install'
    install.mkdir()
    (install / '.env').write_text('NAS_INDEX_PATH=/unused\n')
    queue = install / 'upgrades'
    queue.mkdir()
    request = queue / 'request.json'
    request.write_text(json.dumps({'action': action}))
    def resolve():
        if not verified:
            raise ValueError('not published')
        return 'c' * 40
    installed = []
    def deploy(*args):
        assert request.exists(), 'Request must block duplicate upgrades until terminal status'
        installed.append(args)
    monkeypatch.setattr(m, 'resolve_verified_main', resolve)
    monkeypatch.setattr(m, 'install_commit', deploy)
    assert m.process_once(install)
    result = json.loads((queue / 'status.json').read_text())
    assert result['state'] == expected
    assert result['target_commit'] == ('c' * 40 if expected == 'succeeded' else '')
    assert result['installed_commit'] == ('c' * 40 if expected == 'succeeded' else '')
    assert 'started_at' in result and 'finished_at' in result
    assert result['started_at'] <= result['finished_at']
    if expected == 'failed':
        assert result['failure_reason']
    assert result.get('failure_stage') == stage
    assert bool(installed) == (expected == 'succeeded')
    assert not request.exists()
    assert not m.process_once(install)


def test_download_budget(monkeypatch):
    m = module()
    class Response(io.BytesIO):
        pass
    monkeypatch.setattr(m.urllib.request, 'urlopen', lambda *a, **kw: Response(b'0123456789'))
    with pytest.raises(ValueError, match='too large'):
        m.download('https://example.com', io.BytesIO(), 3)


@pytest.mark.parametrize('kind', ['symlink', 'directory', 'fifo', 'invalid_json', 'oversized'])
def test_malformed_requests_do_not_stop_worker_or_touch_targets(tmp_path, monkeypatch, kind):
    m = module()
    install = tmp_path / 'install'
    install.mkdir()
    (install / '.env').write_text('NAS_INDEX_PATH=/unused\n')
    queue = install / 'upgrades'
    queue.mkdir()
    request = queue / 'request.json'
    target = tmp_path / 'private'
    target.write_text('secret original')
    if kind == 'symlink':
        request.symlink_to(target)
    elif kind == 'directory':
        request.mkdir()
        (request / 'link').symlink_to(target)
    elif kind == 'fifo':
        m.os.mkfifo(request)
    else:
        request.write_text('{' if kind == 'invalid_json' else 'x' * 4097)
    calls = []
    monkeypatch.setattr(m, 'resolve_verified_main', lambda: calls.append('resolve') or 'a' * 40)
    monkeypatch.setattr(m, 'install_commit', lambda *args: calls.append('install'))
    assert m.process_once(install)
    assert calls == []
    assert target.read_text() == 'secret original'
    status = json.loads((queue / 'status.json').read_text())
    assert status['state'] == 'failed'
    assert status['failure_stage'] == 'request_validation'
    assert 'secret' not in json.dumps(status)
    assert not request.exists() and not request.is_symlink()
    request.write_text('{"action":"upgrade_main"}')
    assert m.process_once(install)
    assert calls == ['resolve', 'install']


def test_request_cleanup_preserves_replacement(tmp_path, monkeypatch):
    m = module()
    (tmp_path / '.env').write_text('NAS_INDEX_PATH=/unused\n')
    queue = tmp_path / 'upgrades'
    queue.mkdir()
    request = queue / 'request.json'
    request.write_text('{"action":"upgrade_main"}')
    monkeypatch.setattr(m, 'resolve_verified_main', lambda: 'a' * 40)
    def replace(*args):
        request.rename(queue / 'old')
        request.write_text('{"action":"upgrade_main"}')
    monkeypatch.setattr(m, 'install_commit', replace)
    assert m.process_once(tmp_path)
    assert request.exists()


def test_rejected_directory_quarantine_is_bounded_and_never_traversed(tmp_path):
    m = module()
    (tmp_path / '.env').write_text('NAS_INDEX_PATH=/unused\n')
    queue = tmp_path / 'upgrades'
    queue.mkdir()
    request = queue / 'request.json'
    request.mkdir()
    (request / 'retained').write_text('first')
    assert m.process_once(tmp_path)
    quarantine = tmp_path / '.rejected-upgrade-request'
    assert (quarantine / 'retained').read_text() == 'first'
    request.mkdir()
    (request / 'retained').write_text('second')
    assert m.process_once(tmp_path)
    assert (request / 'retained').read_text() == 'second'
    assert (quarantine / 'retained').read_text() == 'first'


def test_filesystem_failure_does_not_escape_poll_iteration(tmp_path, monkeypatch):
    m = module()
    (tmp_path / '.env').write_text('NAS_INDEX_PATH=/unused\n')
    queue = tmp_path / 'upgrades'
    queue.mkdir()
    request = queue / 'request.json'
    request.write_text('invalid')
    def unavailable(*args):
        raise OSError('private path detail')
    monkeypatch.setattr(m, 'write_status', unavailable)
    assert not m.process_once(tmp_path)
    assert not request.exists()


def test_status_reports_valid_current_image_commit_without_echoing_file(tmp_path):
    m = module()
    (tmp_path / 'current-image').write_text('ghcr.io/mattyv/nas-search-mcp:' + 'd' * 40 + '\n')
    assert m.read_installed_commit(tmp_path) == 'd' * 40
    (tmp_path / 'current-image').write_text('private malformed value')
    assert m.read_installed_commit(tmp_path) == ''

@pytest.mark.parametrize('assignment', [
    'NAS_PHOTOS=true\nNAS_PHOTOS=false',
    'export NAS_PHOTOS=true',
    'NAS_PHOTOS="unterminated',
])
def test_invalid_protected_settings_fail_before_release_lookup(tmp_path, monkeypatch, assignment):
    m = module()
    install = tmp_path / 'install'
    install.mkdir()
    (install / '.env').write_text('NAS_INDEX_PATH=/unused\n' + assignment + '\n')
    queue = install / 'upgrades'
    queue.mkdir()
    (queue / 'request.json').write_text('{"action":"upgrade_main"}')
    monkeypatch.setattr(m, 'resolve_verified_main', lambda: pytest.fail('must validate settings first'))
    monkeypatch.setattr(m, 'install_commit', lambda *args: pytest.fail('must validate settings first'))
    assert m.process_once(install)
    status = json.loads((queue / 'status.json').read_text())
    assert status['state'] == 'failed'
    assert status['failure_stage'] == 'protected_settings_validation'
    assert status['failure_reason'] == 'Protected deployment settings contain duplicate or unsupported NAS assignments; no update was attempted.'
    assert 'unterminated' not in json.dumps(status)


def test_owner_release_requires_account_and_merged_pr(monkeypatch):
    m = module()
    sha = 'a' * 40
    owner = {'id': 2927241}
    repo = {'id': 1414288455}
    pr = dict(user=owner, base=dict(ref='main', repo=repo), head=dict(repo=repo),
              merge_commit_sha=sha, merged_at='2026-12-13')
    m.HISTORY_ROOT = m.HISTORY_ANCHOR = 'd' * 40
    commit = history_row(sha, m.HISTORY_ANCHOR)
    run = dict(id=1, head_sha=sha, head_branch='main', actor=owner, triggering_actor=owner,
               event='push', status='completed', conclusion='success', name='Verify and test')
    jobs = [dict(name=n, conclusion='success') for n in ('verify', 'publish')]
    def api(path):
        if path.startswith('/commits?sha='):
            return [commit, history_row(m.HISTORY_ROOT)]
        if path == '/commits/main':
            return commit
        if path == '/commits/' + sha + '/pulls':
            return [pr]
        if path.startswith('/actions/workflows/'):
            return dict(workflow_runs=[run])
        assert path.startswith('/actions/runs/1/jobs')
        return dict(jobs=jobs)
    monkeypatch.setattr(m, 'api', api)
    assert m.resolve_verified_main() == sha
    for obj, key, value in [
        (commit, 'author', None), (commit, 'parents', [{}, {}]),
        (pr, 'user', {'id': 1}), (pr, 'merged_at', None),
        (pr, 'merge_commit_sha', 'b'*40), (pr, 'head', {'repo': None}),
        (pr, 'base', {'ref': 'other', 'repo': repo}),
        (run, 'actor', None), (run, 'triggering_actor', {'id': 1}),
    ]:
        with monkeypatch.context() as patch:
            patch.setitem(obj, key, value)
            with pytest.raises(ValueError):
                m.resolve_verified_main()


def history_row(sha, *parents, author=2927241, committer=2927241):
    return dict(sha=sha, author={'id': author}, committer={'id': committer},
                parents=[{'sha': p} for p in parents])


def test_complete_unsigned_history_and_pagination():
    m = module()
    ids = ['%040x' % i for i in range(101)]
    m.HISTORY_ROOT, m.HISTORY_ANCHOR = ids[-1], ids[4]
    rows = [history_row(sha, *ids[i+1:i+2]) for i, sha in enumerate(ids)]
    rows[0]['committer']['id'] = 19864447
    def page(path):
        assert path.startswith('/commits?sha=' + ids[0] + '&per_page=100&page=')
        return rows[:100] if path.endswith('=1') else rows[100:]
    assert m.check_history(page, ids[0]) == 101
    rows[-1]['author'] = None
    with pytest.raises(ValueError):
        m.check_history(page, ids[0])


def test_release_rejects_missing_duplicate_and_untrusted_history():
    m = module()
    a, b, c, d = [x * 40 for x in 'abcd']
    m.HISTORY_ROOT, m.HISTORY_ANCHOR = d, b
    tip, base, side, root = history_row(a, b), history_row(b, c, d), history_row(c, d), history_row(d)
    for rows in [
        [], [tip, base, root], [tip, base, side, root, root],
        [tip, base, dict(side, author=None), root],
        [tip, base, dict(side, committer={'id': 1}), root],
        [tip, base, dict(side, parents=None), root],
        [tip, base, dict(side, author={'id': 81847}, committer={'id': 81847}), root],
        [history_row(a, d), root], [tip, base, side, root, history_row('e'*40)],
        [history_row(a, b, c), base, side, root]
    ]:
        with pytest.raises(ValueError):
            m.check_history(lambda _: rows, a)
    assert m.check_history(lambda _: [tip, base, side, root], a) == 4


def test_historical_exception_is_exact_and_only_in_history():
    m = module()
    legacy = '033728cd01e7941cdfb7c991d65e9fb316c1d29e'
    m.HISTORY_ROOT = m.HISTORY_ANCHOR = legacy
    row = history_row(legacy, author=81847, committer=81847)
    assert not m.owner_commit(row)
    assert m.check_history(lambda _: [row], legacy) == 1
    with pytest.raises(ValueError):
        m.check_history(lambda _: [dict(row, author=None)], legacy)
