"""Static checks for the separate, private clock container. No daemon needed."""
from pathlib import Path

import yaml

ROOT = Path(__file__).resolve().parents[1]


def test_clock_runtime_is_minimal():
    dockerfile = ROOT / "Dockerfile.clock"
    assert dockerfile.is_file(), "missing isolated clock build"
    recipe = dockerfile.read_text()
    builder, runtime = recipe.split("FROM scratch\n")
    assert builder.splitlines()[0] == (ROOT / "Dockerfile").read_text().splitlines()[0]
    assert "@sha256:" in builder.splitlines()[0]
    assert "CGO_ENABLED=1" in builder and "sqlite_fts5" in builder
    assert "-static" in builder and "./cmd/routine-clock" in builder
    assert all(line.startswith(("COPY go.mod go.sum ", "COPY generated/core/", "COPY internal/", "COPY cmd/routine-clock/"))
               for line in builder.splitlines() if line.startswith("COPY "))
    assert runtime.splitlines() == [
        "COPY --from=build /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/ca-certificates.crt",
        "COPY --from=build /usr/share/zoneinfo/ /usr/share/zoneinfo/",
        "COPY --from=build /out/routine-clock /routine-clock",
        "USER 65532:65532",
        'ENTRYPOINT ["/routine-clock"]',
    ]


def test_clock_isolated_from_search():
    compose = ROOT / "compose.clock.yaml"
    assert compose.is_file(), "missing isolated clock service"
    services = yaml.safe_load(compose.read_text())["services"]
    assert set(services) == {"routine-clock"}
    service = services["routine-clock"]
    assert service["build"] == {"context": ".", "dockerfile": "Dockerfile.clock"}
    assert service["network_mode"] == "host" and "ports" not in service
    assert service["user"] == "65532:65532"
    assert service["read_only"] is True and service["cap_drop"] == ["ALL"]
    assert "no-new-privileges:true" in service["security_opt"]
    assert service["mem_limit"] == "192m"
    assert not {"command", "entrypoint", "privileged", "env_file"}.intersection(service)
    env = service["environment"]
    assert env["ROUTINE_PORT"] == "8085" and env["GOMEMLIMIT"] == "96MiB"
    assert env["ROUTINE_DB"] == "/clock/routine.sqlite3"
    assert env["ROUTINE_TABLETS_FILE"] == "/run/clock/tablets"
    assert set(env) == {"ROUTINE_PORT", "ROUTINE_DB", "ROUTINE_TABLETS_FILE", "ROUTINE_ORIGIN",
                        "ROUTINE_PARENTS", "GOMEMLIMIT", "GOMAXPROCS"}
    for name in ("ROUTINE_ORIGIN", "ROUTINE_PARENTS"):
        assert env[name].startswith("${" + name + ":?")
    data, tablets = service["volumes"]
    for mount in (data, tablets):
        assert mount["type"] == "bind" and mount["bind"]["create_host_path"] is False
    assert data["target"] == "/clock" and not data.get("read_only")
    assert data["source"].startswith("${ROUTINE_DATA_DIR:?")
    assert tablets["target"] == env["ROUTINE_TABLETS_FILE"] and tablets["read_only"] is True
    assert tablets["source"].startswith("${ROUTINE_TABLETS_FILE:?")
