#!/usr/bin/env python3
"""Host-only upgrade worker. Never mount Docker access into the application."""
import argparse
import fcntl
import json
import os
from pathlib import Path, PurePosixPath
import re
import shutil
import stat
import subprocess
import tarfile
import tempfile
import time
import urllib.request

API = 'https://api.github.com/repos/mattyv/nas-search-mcp'
MAX_ARCHIVE = 64 * 1024 * 1024
MAX_EXPANDED = 256 * 1024 * 1024
DEPLOYMENT_LOCK_FD = None  # Single-threaded host adapter; inherited by installer.


def read_env(path):
    if path.is_symlink():
        raise ValueError('Environment must be a regular file')
    result = {}
    for line in path.read_text().splitlines():
        key, sep, value = line.partition('=')
        if sep and key.startswith('NAS_'):
            value = value.strip()
            if len(value) >= 2 and value[0] == value[-1] and value[0] in "\"'":
                value = value[1:-1]
            result[key] = value
    return result


def validate_env_assignments(path):
    seen = set()
    for line in path.read_text().splitlines():
        if not re.match(r'^\s*(?:export\s+)?NAS_[A-Za-z0-9_]+\s*=', line):
            continue
        match = re.fullmatch(r'(NAS_[A-Za-z0-9_]+)=(.*)', line)
        if not match or match.group(1) in seen:
            raise ValueError('Unsupported deployment settings')
        key, value = match.groups()
        seen.add(key)
        value = value.strip()
        if value[:1] in ('"', "'"):
            if len(value) < 2 or value[-1] != value[0]:
                raise ValueError('Unsupported deployment settings')
            value = value[1:-1]
        if '"' in value or "'" in value:
            raise ValueError('Unsupported deployment settings')


def download(url, target, limit):
    request = urllib.request.Request(url, headers={'Accept': 'application/vnd.github+json', 'User-Agent': 'nas-search-upgrader'})
    with urllib.request.urlopen(request, timeout=60) as response:
        total = 0
        while True:
            chunk = response.read(65536)
            if not chunk:
                break
            total += len(chunk)
            if total > limit:
                raise ValueError('Download too large')
            target.write(chunk)


def api(path):
    import io
    output = io.BytesIO()
    download(API + path, output, 4 * 1024 * 1024)
    return json.loads(output.getvalue())


def verified_run(run, jobs, sha):
    return (run.get('head_sha') == sha and run.get('head_branch') == 'main'
            and run.get('event') == 'push' and run.get('status') == 'completed'
            and run.get('conclusion') == 'success' and run.get('name') == 'Verify and test'
            and all(any(job.get('name') == name and job.get('conclusion') == 'success'
                        for job in jobs) for name in ('verify', 'publish')))


# This standalone DSM worker runs before any candidate code is downloaded.
# Match GitHub account IDs, never names, email addresses or commit messages.
def owner(account):
    return (account or {}).get('id') == 2927241


# Fixed identifiers from the v0.2.2 history review. No moving tag, date
# cutoff or blanket exception for an account. These IDs are history only.
HISTORY_ROOT = 'd20c79d9f57d39159df5da216942d559ff5781ce'
HISTORY_ANCHOR = '22898be516d8d763765087045dafa3ee401ff890'
LEGACY_CLAUDE = {
    '033728cd01e7941cdfb7c991d65e9fb316c1d29e',
    'b337dd2df94a918782754f878ae32de76fa2c9d3',
    '76f5582e1c5dd8c9d7cca82270637e68873eb4d8',
    '52f388d276bc6f71ee132ce97dacfcb8482ce6f8',
    '41ae0bb9534fdf14faa18cf616d736a90edd70bf',
    'c175a9420aafd0a38cd332511c94309f8bd88472',
    'c16cadf30009abbf7a4155aa86430e75018f17e6',
    'bd2a9064af328d9b81b22f044e76571760aa4555',
    '3d95931fa7b3aa88e007da60cb9295f3abd5f83c',
}


def owner_commit(row):
    # GitHub uses web-flow for browser and API squash commits.
    committer = row.get('committer') or {}
    return owner(row.get('author')) and (owner(committer) or committer.get('id') == 19864447)


def check_history(fetch, sha, squashes=None):
    """Check every GitHub-linked identity and the entire parent graph at a fixed SHA."""
    def valid(value):
        return isinstance(value, str) and re.fullmatch('[0-9a-f]{40}', value)

    if not valid(sha):
        raise ValueError('Invalid release SHA')
    graph = {}
    page = 1
    while True:
        rows = fetch('/commits?sha=' + sha + '&per_page=100&page=' + str(page))
        if not isinstance(rows, list) or len(rows) > 100:
            raise ValueError('Invalid history page')
        for row in rows:
            oid = row.get('sha')
            if not valid(oid) or oid in graph:
                raise ValueError('Missing or duplicate commit identity')
            legacy = oid in LEGACY_CLAUDE and all(
                (row.get(k) or {}).get('id') == 81847 for k in ('author', 'committer'))
            if not legacy and not owner_commit(row):
                raise ValueError('Unexpected author or committer at ' + oid)
            parents = row.get('parents')
            if not isinstance(parents, list) or any(not valid(p.get('sha')) for p in parents):
                raise ValueError('Missing parent metadata at ' + oid)
            if (oid == HISTORY_ROOT) != (len(parents) == 0):
                raise ValueError('Unexpected history root')
            graph[oid] = [p['sha'] for p in parents]
        if len(rows) < 100:
            break
        page += 1

    # Historical merges are allowed before the anchor. Later releases
    # must be a continuous line of squash commits descending from it.
    cursor = sha
    seen = set()
    while cursor != HISTORY_ANCHOR:
        if cursor in seen or len(graph.get(cursor, [])) != 1:
            raise ValueError('Release is missing its trusted squash history')
        if squashes is not None:
            squashes.append(cursor)
        seen.add(cursor)
        cursor = graph[cursor][0]
    if squashes is not None:
        squashes.append(cursor)
    stack = [cursor]
    while stack:
        oid = stack.pop()
        if oid not in graph:
            raise ValueError('Incomplete release history')
        if oid not in seen:
            seen.add(oid)
            stack.extend(graph[oid])
    if HISTORY_ROOT not in seen or len(seen) != len(graph):
        raise ValueError('Unexpected or incomplete release ancestry')
    return len(seen)


def owner_merge(pr, sha):
    base, head = pr.get('base') or {}, pr.get('head') or {}
    return (pr.get('merged_at') and pr.get('merge_commit_sha') == sha
            and owner(pr.get('user')) and base.get('ref') == 'main'
            and all((ref.get('repo') or {}).get('id') == 1414288455 for ref in (base, head)))


def resolve_verified_main(fetch=None):
    if fetch is None:
        fetch = api
    commit = fetch('/commits/main')
    sha = commit['sha']
    if not re.fullmatch('[0-9a-f]{40}', sha):
        raise ValueError('Invalid commit')
    if (not owner(commit.get('author')) or len(commit.get('parents', [])) != 1
            or not any(owner_merge(pr, sha) for pr in fetch('/commits/' + sha + '/pulls'))):
        raise ValueError('Main requires an owner-authored pull request and squash commit')
    check_history(fetch, sha)
    runs = fetch('/actions/workflows/verify.yml/runs?branch=main&event=push&head_sha=' + sha + '&per_page=30')['workflow_runs']
    for run in runs:
        if (run.get('head_sha') == sha and owner(run.get('actor'))
                and owner(run.get('triggering_actor'))):
            jobs = fetch('/actions/runs/' + str(int(run['id'])) + '/jobs?per_page=100')['jobs']
            if verified_run(run, jobs, sha):
                return sha
    raise ValueError('Main has not passed verification and publication')


def extract_archive(archive, destination):
    destination.mkdir()
    with tarfile.open(archive, 'r:gz') as tar:
        total = 0
        members = []
        for member in tar:
            path = PurePosixPath(member.name)
            if path.is_absolute() or '..' in path.parts or not (member.isfile() or member.isdir()):
                raise ValueError('Unsafe archive entry')
            total += member.size
            if total > MAX_EXPANDED or len(members) >= 20000:
                raise ValueError('Archive too large')
            members.append(member)
        for member in members:
            target = destination.joinpath(*PurePosixPath(member.name).parts)
            if member.isdir():
                target.mkdir(parents=True, exist_ok=True)
            else:
                target.parent.mkdir(parents=True, exist_ok=True)
                with tar.extractfile(member) as source, target.open('xb') as output:
                    shutil.copyfileobj(source, output)
                target.chmod(0o700 if member.mode & 0o111 else 0o600)
    roots = list(destination.iterdir())
    if len(roots) != 1 or not roots[0].is_dir():
        raise ValueError('Expected complete project archive')
    return roots[0]


def run_installer(args, log):
    inherited = () if DEPLOYMENT_LOCK_FD is None else (DEPLOYMENT_LOCK_FD,)
    subprocess.run(args, stdout=log, stderr=log, check=True, pass_fds=inherited)


def install_commit(install_dir, env, sha):
    with tempfile.TemporaryDirectory(prefix='nas-search-upgrade-') as temp:
        temp = Path(temp)
        archive = temp / 'source.tar.gz'
        with archive.open('wb') as output:
            download('https://codeload.github.com/mattyv/nas-search-mcp/tar.gz/' + sha, output, MAX_ARCHIVE)
        root = extract_archive(archive, temp / 'source')
        args = ['/bin/sh', str(root / 'scripts/install-nas.sh'), '--image', 'ghcr.io/mattyv/nas-search-mcp:' + sha, '--install-dir', str(install_dir)]
        for option, key in [('documents-path', 'NAS_DOCUMENTS_PATH'), ('photos-path', 'NAS_PHOTOS_PATH'), ('code-path', 'NAS_CODE_PATH'), ('data-path', 'NAS_INDEX_PATH'), ('uid', 'NAS_UID'), ('gid', 'NAS_GID'), ('bind-ip', 'NAS_BIND_IP')]:
            args.extend(['--' + option, env[key]])
        # Installer output can contain deployment details; expose only a fixed status.
        with tempfile.TemporaryFile() as log:
            run_installer(args, log)


def read_installed_commit(install_dir):
    try:
        image = (install_dir / 'current-image').read_text().strip()
    except OSError:
        return ''
    match = re.fullmatch(r'ghcr\.io/mattyv/nas-search-mcp:([0-9a-f]{40})', image)
    return match.group(1) if match else ''


def write_status(queue, state, installed_commit='', target_commit='', failure_stage='', started_at=None):
    now = int(time.time())
    status = {
        'state': state,
        'installed_commit': installed_commit,
        'target_commit': target_commit,
        'updated_at': now,
    }
    if started_at is not None:
        status['started_at'] = started_at
    if state in ('succeeded', 'failed'):
        status['finished_at'] = now
    status['message'] = {'running': 'Upgrading to verified main.', 'succeeded': 'Upgrade passed health and authenticated MCP checks.', 'failed': 'Upgrade failed. The installer preserves credentials and index and attempts rollback.'}[state]
    if failure_stage:
        status['failure_stage'] = failure_stage
        status['failure_reason'] = {
            'request_validation': 'The upgrade request could not be validated.',
            'protected_settings_validation': 'Protected deployment settings contain duplicate or unsupported NAS assignments; no update was attempted.',
            'main_verification': 'The latest main release has not passed verification and publication.',
            'download_and_install': 'The installer could not complete deployment; credentials and index are preserved.',
        }.get(failure_stage, 'The upgrade could not be completed.')
    fd, name = tempfile.mkstemp(prefix='.status-', dir=queue)
    try:
        with os.fdopen(fd, 'w') as output:
            json.dump(status, output)
        os.chmod(name, 0o644)
        os.replace(name, queue / 'status.json')
    finally:
        if os.path.exists(name):
            os.unlink(name)


def retire_request(install_dir, request, original):
    """Never traverse rejected entries or remove a later replacement request."""
    try:
        current = request.lstat()
        if (current.st_dev, current.st_ino) != (original.st_dev, original.st_ino):
            return
        if stat.S_ISDIR(current.st_mode):
            # Keep at most one opaque rejected directory outside the app queue.
            # Never recurse: its contents could include links or mount points.
            quarantine = install_dir / '.rejected-upgrade-request'
            if not quarantine.exists() and not quarantine.is_symlink():
                request.rename(quarantine)
        else:
            request.unlink()
    except OSError:
        pass


def process_once(install_dir):
    global DEPLOYMENT_LOCK_FD
    # Environmental and status-write errors must not terminate the polling worker.
    try:
        fd = os.open(str(install_dir / '.deployment.lock'), os.O_RDWR | os.O_CREAT | os.O_NOFOLLOW, 0o600)
        try:
            try:
                fcntl.flock(fd, fcntl.LOCK_EX | fcntl.LOCK_NB)
            except BlockingIOError:
                return False
            DEPLOYMENT_LOCK_FD = fd
            return process_request(install_dir)
        finally:
            DEPLOYMENT_LOCK_FD = None
            os.close(fd)
    except Exception:
        return False


def process_request(install_dir):
    installed_commit = read_installed_commit(install_dir)
    queue = install_dir / 'upgrades'
    if queue.is_symlink():
        raise ValueError('Queue must not be a symlink')
    queue.mkdir(mode=0o1733, exist_ok=True)
    queue_info = queue.stat()
    if os.geteuid() == 0:
        if queue_info.st_uid != 0:
            raise ValueError('Queue must belong to root')
        queue.chmod(0o1733)
    request = queue / 'request.json'
    try:
        original = request.lstat()
    except FileNotFoundError:
        return False
    sha = ''
    started_at = int(time.time())
    stage = 'request_validation'
    try:
        if not stat.S_ISREG(original.st_mode):
            raise ValueError('Invalid request file')
        fd = os.open(request, os.O_RDONLY | os.O_NOFOLLOW | os.O_NONBLOCK)
        with os.fdopen(fd, 'rb') as source:
            opened = os.fstat(source.fileno())
            if (not stat.S_ISREG(opened.st_mode) or
                    (opened.st_dev, opened.st_ino) != (original.st_dev, original.st_ino)):
                raise ValueError('Invalid request file')
            body = source.read(4097)
        write_status(queue, 'running', installed_commit, started_at=started_at)
        if len(body) > 4096 or json.loads(body) != {'action': 'upgrade_main'}:
            raise ValueError('Invalid request')
        stage = 'protected_settings_validation'
        validate_env_assignments(install_dir / '.env')
        env = read_env(install_dir / '.env')
        stage = 'main_verification'
        sha = resolve_verified_main()
        write_status(queue, 'running', installed_commit, sha, started_at=started_at)
        stage = 'download_and_install'
        install_commit(install_dir, env, sha)
        write_status(queue, 'succeeded', sha, sha, started_at=started_at)
    except Exception:
        write_status(queue, 'failed', installed_commit, sha, stage, started_at)
    finally:
        retire_request(install_dir, request, original)
    return True


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--install-dir', type=Path, required=True)
    parser.add_argument('--once', action='store_true')
    args = parser.parse_args()
    if os.geteuid() != 0:
        parser.error('Run as root on the NAS')
    os.umask(0o077)
    if not args.install_dir.is_absolute() or '..' in args.install_dir.parts:
        parser.error('Installation directory must be absolute without traversal')
    for directory in (args.install_dir, *args.install_dir.parents):
        install_info = directory.lstat()
        if not stat.S_ISDIR(install_info.st_mode) or install_info.st_uid != 0 or install_info.st_mode & 0o022:
            parser.error('Installation directory and ancestors must belong to root and permit writes only by root')
    # Root-owned installation directory keeps the lock outside the app's writable data.
    with (args.install_dir / '.upgrade-host.lock').open('a') as lock:
        try:
            fcntl.flock(lock, fcntl.LOCK_EX | fcntl.LOCK_NB)
        except BlockingIOError:
            return
        # Advertise only from a running worker that participates in deployment
        # exclusion. A legacy process must never authorize automatic recovery.
        identity = Path('/proc/self/stat').read_text().rsplit(')', 1)[1].split()[19]
        protocol = args.install_dir / '.recovery-protocol.json'
        fd = os.open(str(protocol), os.O_WRONLY | os.O_CREAT | os.O_TRUNC | os.O_NOFOLLOW, 0o600)
        with os.fdopen(fd, 'w') as stream:
            json.dump({'version': 1, 'pid': os.getpid(), 'start': identity}, stream)
        while True:
            process_once(args.install_dir)
            if args.once:
                return
            time.sleep(5)


if __name__ == '__main__':
    main()
