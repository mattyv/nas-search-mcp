#!/usr/bin/env python3
"""Print selected container settings. Never emit raw Docker metadata."""
import json
import subprocess
import sys


def summary(container):
    cfg = container['Config']
    host = container['HostConfig']
    env = dict(pair.split('=', 1) for pair in cfg.get('Env') or [] if '=' in pair)
    ports = container['NetworkSettings'].get('Ports') or {}
    uid = (cfg.get('User') or '').split(':')[0]
    mode = env.get('NAS_OAUTH_PASSKEYS') or 'default'
    return {
        'nonroot_uid': uid.isdecimal() and int(uid) > 0,
        'readonly_root': host.get('ReadonlyRootfs') is True,
        'privileged': host.get('Privileged'),
        'host_network': host.get('NetworkMode') == 'host',
        'all_caps_dropped': 'ALL' in (host.get('CapDrop') or []) and not host.get('CapAdd'),
        'no_new_privileges': any(s in ('no-new-privileges', 'no-new-privileges:true')
                                 for s in host.get('SecurityOpt') or []),
        'public_bindings_possible': sorted(port for port, bindings in ports.items()
                                           if any(b.get('HostIp') not in ('127.0.0.1','::1')
                                                  for b in bindings or [])),
        'writable_source_mounts': sum(1 for m in container.get('Mounts', [])
                                      if m.get('RW') and m['Destination'].startswith('/files/')),
        'passkeys': mode if mode in ('default','off','enroll','required') else 'unknown',
        'external_scopes_configured': env.get('NAS_JEV_SCOPES', '').strip() not in ('','none'),
        'classifier_key_present': bool(env.get('NAS_JEV_API_KEY')),
        'features': {key: env[key] if env[key] in ('true','false') else 'unspecified'
                     for key in ('NAS_VACUUM_ENABLED','NAS_VACUUM_CAMERA','NAS_MEMORY_ENABLED',
                                 'NAS_UPLOAD_ENABLED','NAS_UPLOAD_INDEXED_DESTINATIONS') if key in env},
    }


if __name__ == '__main__':
    if len(sys.argv) < 2:
        sys.exit('Supply the NAS MCP container names in order.')
    for i, name in enumerate(sys.argv[1:], 1):
        try:
            raw = subprocess.check_output(['docker','container','inspect','--',name],
                                          stderr=subprocess.DEVNULL, timeout=15)
            print(json.dumps({'container': i, 'settings': summary(json.loads(raw)[0])}))
        except Exception:
            sys.exit('Cannot inspect container number %d' % i)
