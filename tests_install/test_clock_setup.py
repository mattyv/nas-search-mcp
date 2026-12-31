import importlib.util
import unittest
from pathlib import Path
from unittest import mock

SCRIPT = Path(__file__).resolve().parents[1] / "scripts" / "setup-clock.py"

class SetupTests(unittest.TestCase):
    def setUp(self):
        spec = importlib.util.spec_from_file_location("clock_setup", SCRIPT)
        self.setup = importlib.util.module_from_spec(spec)
        spec.loader.exec_module(self.setup)

    def test_origin_uses_private_host_and_dedicated_port(self):
        self.assertEqual(self.setup.clock_origin("https://nas.example.ts.net"), "https://nas.example.ts.net:8445")
        with self.assertRaises(ValueError):
            self.setup.clock_origin("https://example.com")

    def test_refuses_occupied_port_and_funnel(self):
        for status in ({"TCP": {"8445": {"HTTPS": True}}}, {"AllowFunnel": {"nas.example.ts.net:8445": True}}):
            with self.subTest(status=status), self.assertRaises(ValueError):
                self.setup.validate_serve_status(status)
        self.setup.validate_serve_status({"TCP": {"443": {"HTTPS": True}}})
        self.setup.validate_serve_status({"AllowFunnel": {"host.ts.net:443": True}})

    def test_environment_accepts_only_required_values(self):
        values = self.setup.read_editor_values('NAS_EDITOR_OWNER=parent@example.com\nOTHER=secret\nNAS_EDITOR_ORIGIN=https://nas.example.ts.net\n')
        self.assertEqual(values, ("parent@example.com", "https://nas.example.ts.net"))



class SetupFlowTests(unittest.TestCase):
    def setUp(self):
        spec = importlib.util.spec_from_file_location("clock_setup_flow", SCRIPT)
        self.setup = importlib.util.module_from_spec(spec)
        spec.loader.exec_module(self.setup)

    def test_failed_install_never_exposes_route(self):
        import subprocess
        from unittest.mock import patch
        module = self.setup
        with patch.object(module.os, "geteuid", return_value=0), \
             patch.object(module.sys, "argv", ["setup-clock.py", "--sha", "a" * 40]), \
             patch.object(module, "editor_directory", return_value=Path("/nas")), \
             patch.object(Path, "read_text", return_value="NAS_EDITOR_OWNER=parent\nNAS_EDITOR_ORIGIN=https://nas.example.ts.net\n"), \
             patch.object(module, "check_serve"), patch.object(module, "prepare_files"), \
             patch("builtins.input", return_value="yes"), \
             patch.object(module.subprocess, "run", side_effect=subprocess.CalledProcessError(1, "installer")) as run:
            with self.assertRaises(subprocess.CalledProcessError):
                module.main()
            self.assertEqual(run.call_count, 1)
            self.assertIn("install-clock.py", run.call_args.args[0][1])

    def test_existing_route_prevents_install(self):
        from unittest.mock import patch
        module = self.setup
        with patch.object(module.os, "geteuid", return_value=0), \
             patch.object(module.sys, "argv", ["setup-clock.py", "--sha", "a" * 40]), \
             patch.object(module, "editor_directory", return_value=Path("/nas")), \
             patch.object(Path, "read_text", return_value="NAS_EDITOR_OWNER=parent\nNAS_EDITOR_ORIGIN=https://nas.example.ts.net\n"), \
             patch.object(module, "check_serve", side_effect=ValueError("occupied")), \
             patch.object(module.subprocess, "run") as run:
            with self.assertRaisesRegex(ValueError, "occupied"):
                module.main()
            run.assert_not_called()

if __name__ == "__main__":
    unittest.main()
