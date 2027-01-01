import subprocess
import sys

from test_nas_installer import setup, vacuum_config


def configure_clock(tmp_path, env, failure=False):
    clock = tmp_path / 'install' / 'routine-clock'
    clock.mkdir(parents=True)
    (clock / 'clock.env').write_text('private settings\n')
    (clock / 'clock.env').chmod(0o600)
    binary = tmp_path / 'bin' / 'python3'
    env['PYTHON_REAL'] = sys.executable
    binary.write_text('#!/bin/sh\nif [ "$1" = "-c" ]; then exec "$PYTHON_REAL" "$@"; fi\nprintf "%s\\n" "$@" > "$CLOCK_LOG"\nexit "${CLOCK_FAILURE:-0}"\n')
    binary.chmod(0o755)
    env['CLOCK_LOG'] = str(tmp_path / 'clock.log')
    env['CLOCK_FAILURE'] = '1' if failure else '0'
    return clock


def test_clock_is_opt_in(tmp_path):
    args, env, _ = setup(tmp_path)
    result = subprocess.run(args, env=env, text=True, capture_output=True)
    assert result.returncode == 0, result.stderr
    assert not (tmp_path / 'install' / 'routine-clock').exists()


def test_configured_clock_updates_after_search_is_healthy(tmp_path):
    args, env, log = setup(tmp_path)
    clock = configure_clock(tmp_path, env)
    result = subprocess.run(args, env=env, text=True, capture_output=True)
    assert result.returncode == 0, result.stderr
    calls = (tmp_path / 'clock.log').read_text().splitlines()
    assert calls == [str(args[1].replace('install-nas.sh', 'install-clock.py')), '--directory', str(clock), '--image', args[3]]
    assert 'exec -T nas-search' in log.read_text()
    assert (tmp_path / 'install' / 'current-image').read_text().strip() == args[3]


def test_clock_failure_warns_without_failing_search_or_rolling_back(tmp_path):
    args, env, log = setup(tmp_path)
    configure_clock(tmp_path, env, failure=True)
    result = subprocess.run(args, env=env, text=True, capture_output=True)
    assert result.returncode == 0
    assert 'clock' in result.stderr.lower() and 'search' in result.stderr.lower()
    assert (tmp_path / 'install' / 'current-image').read_text().strip() == args[3]
    assert log.read_text().count('up -d --no-build') == 1


def test_enrolled_clock_shares_only_planner_socket(tmp_path):
    args, env, _ = setup(tmp_path)
    clock = configure_clock(tmp_path, env)
    result = subprocess.run(args, env=env, text=True, capture_output=True)
    assert result.returncode == 0, result.stderr
    compose = (clock.parent / 'compose.yaml').read_text()
    assert compose.count(str(clock)) == 1
    assert str(clock / 'planner-ipc') + ':/planner-ipc:ro' in compose
    assert 'NAS_CLOCK_PLANNER_SOCKET: /planner-ipc/clock.sock' in compose
    assert '65532:1234 ' + str(clock / 'planner-ipc') in (tmp_path / 'chown.log').read_text()


def test_reject_linked_ipc(tmp_path):
    args, env, _ = setup(tmp_path)
    clock = configure_clock(tmp_path, env)
    (clock / 'planner-ipc').symlink_to(tmp_path)
    result = subprocess.run(args, env=env, text=True, capture_output=True)
    assert result.returncode != 0


def test_clock_vacuum_bridge_only_when_both_services_enabled(tmp_path):
    args, env, _, settings = vacuum_config(tmp_path)
    clock = configure_clock(tmp_path, env)
    ipc = clock / 'vacuum-ipc'
    result = subprocess.run(args, env=env, text=True, capture_output=True)
    assert result.returncode == 0, result.stderr
    compose = (clock.parent / 'compose.yaml').read_text()
    assert compose.count('/clock-vacuum') == 2
    search = compose.split('\n  nas-vacuum:')[0]
    assert f'{ipc}:/clock-vacuum:rw' in search
    assert 'NAS_CLOCK_VACUUM_SOCKET: /clock-vacuum/control.sock' in search
    assert f'1234:65532 {ipc}' in (tmp_path / 'chown.log').read_text()
    assert ipc.stat().st_mode & 0o7777 == 0o2750
    assert '--vacuum' in (tmp_path / 'clock.log').read_text().splitlines()
    settings.write_text(settings.read_text().replace('NAS_VACUUM_ENABLED=true', 'NAS_VACUUM_ENABLED=false'))
    result = subprocess.run(args, env=env, text=True, capture_output=True)
    assert result.returncode == 0, result.stderr
    assert '/clock-vacuum' not in (clock.parent / 'compose.yaml').read_text()
    assert '--vacuum' not in (tmp_path / 'clock.log').read_text().splitlines()


def test_refuse_linked_clock_vacuum_ipc(tmp_path):
    args, env, _, _ = vacuum_config(tmp_path)
    clock = configure_clock(tmp_path, env)
    (clock / 'vacuum-ipc').symlink_to(tmp_path)
    result = subprocess.run(args, env=env, text=True, capture_output=True)
    assert result.returncode != 0
    assert not (tmp_path / 'clock.log').exists()


def test_refuse_linked_clock_vacuum_settings(tmp_path):
    args, env, _, settings = vacuum_config(tmp_path)
    clock = configure_clock(tmp_path, env)
    (clock / 'clock.env').unlink()
    (clock / 'clock.env').symlink_to(settings)
    result = subprocess.run(args, env=env, text=True, capture_output=True)
    assert result.returncode != 0
    assert not (clock / 'vacuum-ipc').exists()
