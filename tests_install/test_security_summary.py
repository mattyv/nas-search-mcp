import runpy
from pathlib import Path


def test_summary_never_prints_secrets_or_private_paths():
    summary = runpy.run_path(str(Path(__file__).parents[1] / 'scripts/security-summary.py'))['summary']
    fake = dict(Config=dict(Env=['NAS_TOKEN=PRIVATE','NAS_OAUTH_PASSWORD_HASH=PRIVATE',
                                 'NAS_VACUUM_ENABLED=true','NAS_JEV_SCOPES=PRIVATE',
                                 'NAS_OAUTH_PASSKEYS=PRIVATE','NAS_MEMORY_SCOPES=PRIVATE'],
                            User='0:0'),
                HostConfig=dict(ReadonlyRootfs=True, CapDrop=['ALL'], Privileged=False,
                                SecurityOpt=['no-new-privileges:true']),
                Mounts=[dict(Source='PRIVATE', Destination='/files/PRIVATE', RW=True)],
                NetworkSettings=dict(Ports={'8083/tcp':[dict(HostIp='0.0.0.0',HostPort='8083')]}))
    data = summary(fake)
    assert 'PRIVATE' not in str(data)
    assert data['public_bindings_possible'] == ['8083/tcp']
    assert data['writable_source_mounts'] == 1 and not data['nonroot_uid']
    assert data['passkeys'] == 'unknown'
    assert data['external_scopes_configured'] is True
