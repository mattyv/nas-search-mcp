#!/usr/bin/env python3
"""Create a private, validated SQLite snapshot or restore it to a new file."""

import argparse
from contextlib import closing
import os
from pathlib import Path
import sqlite3
import sys

REQUIRED_COLUMNS = {
    'routine_events': {'revision', 'recorded_ms', 'actor', 'device', 'command_id', 'request', 'snapshot'},
    'routine_plans': {'revision', 'recorded_ms', 'actor', 'action', 'document'},
}


def copy_clock_database(source, destination):
    """Snapshot a clock database without changing or replacing either input."""
    with closing(open_source(source)) as original:
        reserve_private_file(destination)
        try:
            with closing(sqlite3.connect(destination)) as snapshot:
                original.backup(snapshot)
                validate_clock_database(snapshot)
        except BaseException:
            os.unlink(destination)
            raise


def open_source(path):
    # SQLite's read-only URI avoids creating a missing source database.
    uri = Path(path).resolve().as_uri() + '?mode=ro'
    return sqlite3.connect(uri, uri=True)


def reserve_private_file(path):
    descriptor = os.open(path, os.O_WRONLY | os.O_CREAT | os.O_EXCL, 0o600)
    os.close(descriptor)


def validate_clock_database(database):
    if database.execute('PRAGMA integrity_check').fetchall() != [('ok',)]:
        raise ValueError('SQLite integrity check failed')
    for table, required in REQUIRED_COLUMNS.items():
        if not required.issubset(table_columns(database, table)):
            raise ValueError('database is missing the required clock schema')


# SQLite metadata representation is confined to this layer.
def table_columns(database, table):
    return {row[1] for row in database.execute(f'PRAGMA table_info({table})')}


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('operation', choices=('backup', 'restore'))
    parser.add_argument('source', type=Path)
    parser.add_argument('destination', type=Path, help='new file; existing files are never replaced')
    args = parser.parse_args()
    try:
        copy_clock_database(args.source, args.destination)
    except (OSError, sqlite3.Error, ValueError) as error:
        print(f'{args.operation} failed: {error}', file=sys.stderr)
        return 1
    print(f'{args.operation} completed: {args.destination}')
    return 0


if __name__ == '__main__':
    sys.exit(main())
