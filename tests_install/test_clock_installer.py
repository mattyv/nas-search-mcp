import importlib.util
from pathlib import Path
import pytest

spec = importlib.util.spec_from_file_location("installer", Path(__file__).parents[1]/"scripts/install-clock.py")
installer = importlib.util.module_from_spec(spec)
spec.loader.exec_module(installer)

IMAGE="ghcr.io/mattyv/nas-search-mcp:"+"a"*40

def test_release_only():
    assert installer.clock_image(IMAGE)==IMAGE.replace(":a",":clock-a")
    for bad in ["latest", IMAGE+"1", IMAGE.replace("mattyv","foreign")]:
        with pytest.raises(ValueError):
            installer.clock_image(bad)

def test_setup_is_private(tmp_path):
    config=tmp_path/"clock.env"
    config.write_text("ROUTINE_ORIGIN=https://host.example.ts.net:8445\nROUTINE_PARENTS=a@example.test\n")
    config.chmod(0o600)
    assert installer.settings(config)["ROUTINE_PARENTS"]=="a@example.test"
    config.chmod(0o644)
    with pytest.raises(ValueError):
        installer.settings(config)
    config.chmod(0o600)
    for bad in ["ROUTINE_PORT=0","ROUTINE_PARENTS=other","UNSAFE=true"]:
        config.write_text("ROUTINE_ORIGIN=https://host.example.ts.net:8445\nROUTINE_PARENTS=a@example.test\n"+bad+"\n")
        with pytest.raises(ValueError):
            installer.settings(config)

@pytest.mark.parametrize("failure",["pull","snapshot","start","health","none"])
def test_isolated_update_rolls_back(failure):
    actions=[]
    class Service:
        def __getattr__(self, key):
            def call():
                actions.append(key)
                if key==failure:
                    raise RuntimeError(key)
                if key=="existing":
                    return True
            return call
    if failure=="none":
        installer.update(Service())
        assert actions==["existing","pull","snapshot","park","start","health","retire"]
    else:
        with pytest.raises(RuntimeError):
            installer.update(Service())
        if failure in ("pull","snapshot"):
            assert "park" not in actions
        else:
            assert actions[-2:]==["discard","resume"]
            assert "retire" not in actions


def test_container_planner_mount(tmp_path, monkeypatch):
    service = installer.Clock.__new__(installer.Clock)
    service.root, service.image = tmp_path, IMAGE
    service.vacuum = False
    service.data, service.tablets = tmp_path/'data', tmp_path/'tablets'
    calls = []
    monkeypatch.setattr(installer, 'docker', lambda *args: calls.append(args))
    service.start()
    setting = 'ROUTINE_PLANNER_SOCKET=/planner-ipc/clock.sock'
    assert setting not in calls[0]
    ipc = tmp_path/'planner-ipc'
    ipc.mkdir()
    service.start()
    assert setting in calls[2]
    assert 'type=bind,src=' + str(ipc) + ',dst=/planner-ipc' in calls[2]


def test_vacuum_mount_is_opt_in_read_only_and_separate(tmp_path, monkeypatch):
    service = installer.Clock.__new__(installer.Clock)
    service.root, service.image = tmp_path, IMAGE
    service.vacuum = False
    service.data, service.tablets = tmp_path/'data', tmp_path/'tablets'
    calls = []
    monkeypatch.setattr(installer, 'docker', lambda *args: calls.append(args))
    ipc = tmp_path / 'vacuum-ipc'
    ipc.mkdir()
    service.start()
    assert '/clock-vacuum' not in ' '.join(calls[0])
    service.vacuum = True
    service.start()
    assert f'type=bind,src={ipc},dst=/clock-vacuum,readonly' in calls[2]
    assert 'ROUTINE_VACUUM_SOCKET=/clock-vacuum/control.sock' in calls[2]
    assert '/data/vacuum-ipc' not in ' '.join(calls[2])
    ipc.rmdir()
    ipc.symlink_to(tmp_path)
    with pytest.raises(ValueError):
        service.start()
