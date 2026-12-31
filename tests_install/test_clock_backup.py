import os
import sqlite3
import subprocess
import sys
import tempfile
import unittest
from pathlib import Path

SCRIPT = Path(__file__).resolve().parents[1] / 'scripts' / 'clock-backup.py'


def run(*args):
    return subprocess.run([sys.executable, str(SCRIPT), *map(str, args)], capture_output=True, text=True)


def clock_db(path):
    db = sqlite3.connect(path)
    db.execute('CREATE TABLE routine_events (revision INTEGER PRIMARY KEY, recorded_ms INTEGER NOT NULL, actor TEXT, device TEXT, command_id TEXT, request BLOB, snapshot BLOB NOT NULL)')
    db.execute('CREATE TABLE routine_plans (revision INTEGER PRIMARY KEY, recorded_ms INTEGER NOT NULL, actor TEXT NOT NULL, action TEXT NOT NULL, document BLOB NOT NULL)')
    db.execute("INSERT INTO routine_events VALUES (1, 1, NULL, NULL, NULL, NULL, '{}')")
    db.commit()
    return db


def check_online_backup_and_fresh_restore(tmp_path):
    source = tmp_path / 'live.db'
    backup = tmp_path / 'backup.db'
    restored = tmp_path / 'restored.db'
    db = clock_db(source)
    db.execute('PRAGMA journal_mode=WAL')
    db.execute("INSERT INTO routine_events VALUES (2, 2, NULL, NULL, NULL, NULL, '{}')")
    db.commit()
    assert run('backup', source, backup).returncode == 0
    assert run('restore', backup, restored).returncode == 0
    with sqlite3.connect(restored) as check:
        assert check.execute('SELECT count(*) FROM routine_events').fetchone() == (2,)
    assert os.stat(backup).st_mode & 0o777 == 0o600
    assert os.stat(restored).st_mode & 0o777 == 0o600
    assert run('restore', backup, source).returncode != 0
    assert run('backup', source, backup).returncode != 0
    db.close()


def check_rejects_invalid_database_without_leaving_destination(tmp_path):
    source = tmp_path / 'not-clock.db'
    with sqlite3.connect(source) as db:
        db.execute('CREATE TABLE unrelated (value TEXT)')
    destination = tmp_path / 'backup.db'
    assert run('backup', source, destination).returncode != 0
    assert not destination.exists()
    assert run('restore', source, destination).returncode != 0
    assert not destination.exists()


def check_rejects_missing_source(tmp_path):
    source = tmp_path / 'missing.db'
    assert run('backup', source, tmp_path / 'copy.db').returncode != 0
    assert not source.exists()


class BackupTests(unittest.TestCase):
    def test_backup_and_restore(self):
        with tempfile.TemporaryDirectory() as directory:
            check_online_backup_and_fresh_restore(Path(directory))

    def test_invalid_database(self):
        with tempfile.TemporaryDirectory() as directory:
            check_rejects_invalid_database_without_leaving_destination(Path(directory))

    def test_missing_source(self):
        with tempfile.TemporaryDirectory() as directory:
            check_rejects_missing_source(Path(directory))


if __name__ == '__main__':
    unittest.main()
