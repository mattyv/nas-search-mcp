"""The clock image is checked and published before the main release image."""
from pathlib import Path

import yaml

ROOT = Path(__file__).resolve().parents[1]
WORKFLOW = yaml.safe_load((ROOT / '.github/workflows/verify.yml').read_text())


def test_clock_is_built_and_compose_is_validated_before_publishing():
    verify = WORKFLOW['jobs']['verify']
    assert WORKFLOW['jobs']['publish']['needs'] == 'verify'
    steps = verify['steps']
    assert any('docker build' in step.get('run', '') and 'Dockerfile.clock' in step['run'] for step in steps)
    compose = next(step for step in steps if 'compose.clock.yaml config --quiet' in step.get('run', ''))
    assert set(compose['env']) >= {'ROUTINE_ORIGIN', 'ROUTINE_PARENTS', 'ROUTINE_DATA_DIR', 'ROUTINE_TABLETS_FILE'}
    assert all(compose['env'][key] and '${{' not in compose['env'][key] for key in ('ROUTINE_ORIGIN', 'ROUTINE_PARENTS', 'ROUTINE_DATA_DIR', 'ROUTINE_TABLETS_FILE'))


def test_clock_image_is_published_before_main_image():
    steps = WORKFLOW['jobs']['publish']['steps']
    images = [step['with'] for step in steps if step.get('uses', '').startswith('docker/build-push-action@')]
    assert len(images) == 2
    clock, main = images
    assert clock['context'] == '.' and clock['file'] == 'Dockerfile.clock' and clock['push'] is True
    assert clock['tags'].strip() == 'ghcr.io/mattyv/nas-search-mcp:clock-${{ github.sha }}'
    assert main['tags'].splitlines() == ['ghcr.io/mattyv/nas-search-mcp:latest', 'ghcr.io/mattyv/nas-search-mcp:${{ github.sha }}']
