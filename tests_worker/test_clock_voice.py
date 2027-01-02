"""Isolated NAS adapter tests. No account, microphone or clock needed."""

import contextlib
import http.client
import io
import json
import os
import re
from pathlib import Path
import sys
import tempfile
import threading
import time
import unittest
from unittest.mock import patch

sys.path.insert(0, str(Path(__file__).resolve().parents[1] / "scripts"))
import clock_voice as voice


TOKEN = "test-bearer-token" * 3
CODEX = {"provider": "codex", "actor": "parent-a"}
CLAUDE = {"provider": "claude", "actor": "parent-b"}
REQUEST = {"provider": "codex", "text": "Five more minutes please", "activity": "TV time"}
EXPECTED = {"action": "extend", "name": "TV time", "minutes": 5}


# Stand-ins for the *external CLIs*. Exercise the real subprocess, HTTP, and
# JSON-RPC adapters, including processes that print a prompt without a newline.
FAKE_CLI = r"""
import sys, json, time
from pathlib import Path
args = sys.argv[1:]
base = Path(sys.argv[0]).parent
def record(data):
    with (base / 'record').open("a") as log:
        print(json.dumps(data), file=log)
def emit(**event):
    print(json.dumps(event), flush=True)
def marked(flag):
    return (base / flag).exists()
record(args)
if 'status' in args:
    if 'auth' in args:
        emit(loggedIn=marked('signed'))
    elif marked('signed'):
        print('Logged in using ChatGPT', file=sys.stderr)
    sys.exit(0 if marked('signed') else 1)
if 'login' in args:
    if marked('rogue'):
        print('https://claude.ai.example.org/oauth/authorize?secret=bad',flush=True)
        sys.exit(1)
    if '--device-auth' in args:
        print('https://auth.openai.com/codex/device\n\n  \x1b[32mABCD-12345\x1b[0m',flush=True)
        while not marked('signed'): time.sleep(.01)
    else:
        print('https://claude.ai/oauth/authorize?client_id=example&state=test\nPaste here > ',end='',flush=True)
        if input() != 'oneTime-code#state': sys.exit(1)
        (base / 'signed').touch()
    sys.exit(0)
answer = '{"action":"extend","name":"TV time","minutes":5}'
def reply():
    return (base / 'reply').read_text() if marked('reply') else answer
if marked('invalid'): answer = '{"action":"start","name":"TV time","minutes":false}'
if marked('timeout'): time.sleep(5.5)
if '-p' in args:
    record(json.loads(sys.stdin.read()))
    emit(type="result",is_error=False,result=reply())
    sys.exit(0)
assert 'app-server' in args
for line in sys.stdin:
    msg=json.loads(line)
    record(msg)
    if 'id' not in msg: continue
    method=msg['method']
    if method=='thread/start':
        emit(id=msg['id'],result={'thread':{'id':str(msg['id'])},'model':'wrong' if marked('mismatch') else msg['params']['model']})
    elif method=='turn/start':
        emit(id=msg['id'],result={'turn':{'id':'current'}})
        tid=msg['params']['threadId']
        if marked('tool'):
            emit(id=789,method='item/commandExecution/requestApproval',params={})
        emit(method='item/completed',params={'threadId':'old','item':{'type':'agentMessage','text':'stale'}})
        emit(method='item/completed',params={'threadId':tid,'turnId':'current','item':{'type':'agentMessage','text':reply()}})
        emit(method='turn/completed',params={'threadId':tid,'turn':{'id':'current','status':'completed'}})
    else: emit(id=msg['id'],result={})
"""


API_SECRET = "sk-ant-" + "demo" * 12
FAKE_CURL = r"""
import json, os, sys
from pathlib import Path
root = Path(sys.argv[0]).parent
assert sys.argv[1:4] == ["-q", "--config", "-"]
assert sys.argv[-1] == "https://api.anthropic.com/v1/messages"
assert "--location" not in sys.argv and "-L" not in sys.argv
config = sys.stdin.read()
for secret in ["sk-ant-" + "demo"*12, "user:private", "Five more minutes"]:
    assert secret not in repr(sys.argv) + repr(dict(os.environ))
assert "x-api-key: sk-ant-" + "demo"*12 in config
request = json.loads(json.loads(next(s[len("data = "):] for s in config.splitlines() if s.startswith("data = "))))
(root / "record").write_text(json.dumps(request) + "\n" + json.dumps("user:private" in config))
status = int((root / "status").read_text()) if (root / "status").exists() else 200
if status == 28: sys.exit(28)
print((root / "response").read_text())
print(status, end="")
"""


class VoiceTests(unittest.TestCase):
    def setUp(self):
        tmp = tempfile.TemporaryDirectory()
        self.addCleanup(tmp.cleanup)
        self.root = Path(tmp.name)
        for name in ("codex-nord", "claude-nord"):
            exe = self.root / name
            exe.write_text("#!" + sys.executable + "\n" + FAKE_CLI)
            exe.chmod(0o700)
        self.now = time.monotonic()
        self.worker = voice.Worker(self.root, login_clock=lambda: self.now)
        self.addCleanup(self.worker.close)
        self.http = voice.serve(self.worker, TOKEN, port=0)
        thread = threading.Thread(target=self.http.serve_forever, args=(0.01,), daemon=True)
        thread.start()
        self.addCleanup(self.http.server_close)
        self.addCleanup(self.http.shutdown)

    def post(self, path, request, token=TOKEN, status=200):
        conn = http.client.HTTPConnection(*self.http.server_address, timeout=8)
        try:
            conn.request("POST", path, json.dumps(request),
                         {"Authorization": "Bearer " + token, "Content-Type": "application/json"})
            response = conn.getresponse()
            body = response.read()
            self.assertEqual(response.status, status, body)
            self.assertEqual(response.getheader("Cache-Control"), "no-store")
            return json.loads(body)
        finally:
            conn.close()

    def record(self):
        return [json.loads(line) for line in (self.root / "record").read_text().splitlines()]

    def api_setup(self):
        for replacement in [patch.object(voice.Path, "home", return_value=self.root),
                            patch.object(voice, "CURL", str(self.root / "curl"), create=True)]:
            replacement.start()
            self.addCleanup(replacement.stop)
        return self.root / ".routine-clock" / "anthropic.key"

    def test_api_storage(self):
        key = self.api_setup()
        provider = {"provider": "claude"}
        save = dict(provider, key=API_SECRET)
        warm = dict(provider, model="api-sonnet-medium")
        self.assertEqual(self.post("/key/status", provider), {"state": "disconnected"})
        self.post("/key/save", save, token="wrong", status=401)
        for bad in ["", "malformed", "sk-ant-short", API_SECRET + '"', API_SECRET + "\n"]:
            self.post("/key/save", dict(provider, key=bad), status=400)
        self.post("/key/save", dict(save, provider="codex"), status=400)
        self.post("/key/status", save, status=400)
        self.post("/warm", dict(warm, key=API_SECRET), status=400)
        self.post("/interpret", dict(REQUEST, **warm), status=502)
        self.assertEqual(self.post("/warm", warm), {"state": "disconnected"})
        self.assertFalse(key.exists())
        self.assertEqual(self.post("/key/save", save), {"state": "connected"})
        self.assertEqual(key.parent.stat().st_mode & 0o777, 0o700)
        self.assertEqual(key.stat().st_mode & 0o777, 0o600)
        self.assertEqual(key.read_text().strip(), API_SECRET)
        self.assertEqual(self.post("/key/status", provider), {"state": "connected"})
        self.assertEqual(self.post("/warm", warm), {"state": "connected"})
        with patch.object(os, "replace", side_effect=PermissionError):
            self.assertEqual(self.post("/key/save", dict(save, key=API_SECRET + "1")), voice.ERROR)
        self.assertEqual(list(key.parent.iterdir()), [key])
        self.assertEqual(key.read_text().strip(), API_SECRET)
        self.post("/key/save", dict(save, key=API_SECRET + "2"))
        self.assertEqual(key.read_text().strip(), API_SECRET + "2")
        for _ in range(2):
            self.assertEqual(self.post("/key/remove", provider), {"state": "disconnected"})
        self.assertFalse(key.exists())
        self.assertFalse((self.root / "record").exists())

    def test_api_unsafe_paths(self):
        key = self.api_setup()
        other = self.root / "other"
        other.mkdir(mode=0o700)
        key.parent.symlink_to(other)
        provider = {"provider": "claude"}
        save = dict(provider, key=API_SECRET)
        self.assertEqual(self.post("/key/save", save), voice.ERROR)
        key.parent.unlink()
        key.parent.mkdir(mode=0o700)
        target = other / "target"
        target.write_text(API_SECRET)
        target.chmod(0o600)
        key.symlink_to(target)
        for path in ("/key/status", "/key/save", "/key/remove"):
            self.assertEqual(self.post(path, save if path == "/key/save" else provider), voice.ERROR)
        self.assertTrue(key.is_symlink())
        key.unlink()
        self.post("/key/save", save)
        key.chmod(0o644)
        self.assertEqual(self.post("/key/status", provider), voice.ERROR)
        key.chmod(0o600)
        key.parent.chmod(0o755)
        self.assertEqual(self.post("/key/status", provider), voice.ERROR)

    def fake_api(self):
        key = self.api_setup()
        self.post("/key/save", {"provider": "claude", "key": API_SECRET})
        exe = self.root / "curl"
        exe.write_text("#!" + sys.executable + "\n" + FAKE_CURL)
        exe.chmod(0o700)
        return key.with_name("anthropic.proxy")

    def api_reply(self, intent):
        data = dict(type="message", stop_reason="end_turn", content=[dict(type="text", text=json.dumps(intent))])
        (self.root / "response").write_text(json.dumps(data))
        return data

    def test_api_model(self):
        proxy = self.fake_api()
        self.api_reply(EXPECTED)
        req = dict(REQUEST, provider="claude", model="api-sonnet-medium")
        self.assertEqual(self.post("/interpret", req), EXPECTED)
        body, used_proxy = self.record()
        self.assertFalse(used_proxy)
        self.assertEqual(body["model"], "claude-sonnet-5-6")
        self.assertEqual(body["output_config"], {"effort": "medium"})
        self.assertEqual(body["system"], voice.POLICY)
        self.assertNotIn("tools", body)
        self.assertEqual(json.loads(body["messages"][0]["content"]), dict(text=req["text"], activity=req["activity"]))
        self.assertNotIn(API_SECRET, repr(body))
        proxy.write_text("http://user:private@127.0.0.1:8888\n")
        proxy.chmod(0o600)
        intent = dict(action="vacuum", name="", minutes=0, tool="vacuum_rooms", args={})
        self.api_reply(intent)
        vocabulary = dict(name="Robot", rooms=["Hall"], shortcuts=[])
        req = dict(req, model="api-haiku", vocabulary=json.dumps(vocabulary), vacuum="on")
        self.assertEqual(self.post("/interpret", req), intent)
        body, used_proxy = self.record()
        self.assertTrue(used_proxy)
        self.assertEqual(body["model"], "claude-haiku-5-5")
        self.assertEqual(body["output_config"], {"effort": "low"})
        self.assertEqual(body["system"], voice.VACUUM_POLICY)
        self.assertEqual(json.loads(body["messages"][0]["content"])["vocabulary"], vocabulary)
        proxy.chmod(0o644)
        self.post("/interpret", req, status=502)

    def test_api_errors(self):
        self.fake_api()
        req = dict(REQUEST, provider="claude", model="api-haiku")
        data = self.api_reply(EXPECTED)
        for change in [dict(stop_reason="max_tokens"), dict(content=data["content"] + [dict(type="tool_use")]),
                       dict(content=[dict(type="text", text='{"action":"query"}')])]:
            (self.root / "response").write_text(json.dumps(dict(data, **change)))
            self.assertEqual(self.post("/interpret", req, status=502), voice.ERROR)
        self.api_reply(EXPECTED)
        for code, status in [(301, 502), (401, 502), (429, 502), (28, 504)]:
            (self.root / "status").write_text(str(code))
            self.assertEqual(self.post("/interpret", req, status=status), voice.ERROR)

    def test_deny_unauthenticated_no_logs(self):
        with contextlib.redirect_stderr(io.StringIO()) as logs:
            self.post("/interpret", REQUEST, token="wrong", status=401)
            self.post("/login/start", CODEX, token="", status=401)
            self.post("/interpret", dict(REQUEST, provider="../../bin/sh"), status=400)
            self.post("/interpret", dict(REQUEST, text=""), status=400)
            self.post("/login/start", {"provider":"codex"}, status=400)
            self.post("/interpret", dict(REQUEST, args=["--extra"]), status=400)
            self.post("/unknown", {}, status=404)
        self.assertFalse((self.root / 'record').exists())
        self.assertEqual(logs.getvalue(), "")

    def test_codex_reuses_server_not_conversation(self):
        (self.root / "signed").touch()
        self.assertEqual(self.post("/warm", {"provider":"codex"}), {"state":"connected"})
        self.assertEqual(self.post("/interpret", REQUEST), EXPECTED)
        self.assertEqual(self.post("/interpret", REQUEST), EXPECTED)
        starts = [r for r in self.record() if isinstance(r, list) and 'app-server' in r]
        self.assertEqual(len(starts), 1)
        messages = [r for r in self.record() if isinstance(r, dict)]
        threads = [r['params'] for r in messages if r.get('method') == 'thread/start']
        turns = [r['params'] for r in messages if r.get('method') == 'turn/start']
        self.assertEqual(len({t['threadId'] for t in turns}), 2)
        for t in threads:
            self.assertEqual(t['environments'], [])
            self.assertEqual(t['model'], 'gpt-6-luna')
            self.assertTrue(t['ephemeral'])
            self.assertEqual(t['sandbox'], 'read-only')
        for t in turns:
            self.assertEqual(t['effort'], 'low')
            self.assertEqual(json.loads(t['input'][0]['text'])['text'],REQUEST['text'])

    def test_model_switch_releases_old_thread_and_handles_vacuum(self):
        (self.root / "signed").touch()
        self.post("/warm", dict(provider="codex", model="gpt-6-sol"))
        self.post("/warm", dict(provider="codex", model="gpt-6-astra"))
        self.post("/interpret", dict(REQUEST, model="gpt-6.1-sol"))
        self.post("/interpret", dict(REQUEST, model="gpt-6.1-terra", vacuum="on"))
        calls = [r for r in self.record() if isinstance(r, dict)]
        starts = [r for r in calls if r["method"] == "thread/start"]
        self.assertEqual([r["params"]["model"] for r in starts],
                         ["gpt-6-sol", "gpt-6-astra", "gpt-6.1-sol", "gpt-6.1-terra"])
        for method, expected in [("thread/unsubscribe", starts), ("turn/start", starts[2:])]:
            self.assertEqual([r["params"]["threadId"] for r in calls if r["method"] == method],
                             [str(r["id"]) for r in expected])

    def test_model_claude(self):
        (self.root / "signed").touch()
        for model in ("sonnet", "opus"):
            self.post("/warm", dict(provider="claude", model=model))
            self.post("/interpret", dict(REQUEST, provider="claude", model=model, vacuum="on"))
            args = self.record()[-2]
            self.assertEqual(args[args.index("--model")+1], model)
            self.assertEqual(args[args.index("--effort")+1], "low")

    def test_model_sonnet_medium(self):
        for extra in ({}, {"vacuum": "on"}):
            self.post("/interpret", dict(REQUEST, provider="claude", model="sonnet-medium", **extra))
            args = self.record()[-2]
            self.assertEqual(args[args.index("--model")+1], "sonnet")
            self.assertEqual(args[args.index("--effort")+1], "medium")

    def test_model_invalid(self):
        for path, data in [("/warm", {}), ("/interpret", REQUEST)]:
            for provider, model in [("codex", "opus"), ("claude", "gpt-6-sol"), ("bad", "haiku"),
                                    ("codex", None), ("claude", "--tools"), ("codex", "")]:
                self.post(path, dict(data, provider=provider, model=model), status=400)
        self.post("/login/status", dict(CODEX, model="gpt-6-sol"), status=400)
        self.assertFalse((self.root / "record").exists())

    def test_model_mismatch_rejected(self):
        (self.root / "mismatch").touch()
        self.post("/interpret", dict(REQUEST, model="gpt-6-sol"), status=502)
        self.assertFalse(any(r.get("method") == "turn/start" for r in self.record() if isinstance(r, dict)))

    def test_generated_tool_approval_aborts_without_reply(self):
        (self.root / "tool").touch()
        self.post("/interpret", REQUEST, status=502)
        self.assertFalse(any(r.get("id") == 789 for r in self.record() if isinstance(r,dict)))

    def test_claude_isolated_with_no_command_line_transcript(self):
        self.assertEqual(self.post("/interpret", dict(REQUEST,provider="claude")), EXPECTED)
        args, data = self.record()
        self.assertEqual(data['text'], REQUEST['text'])
        self.assertNotIn(REQUEST['text'], repr(args))
        for flag in ["--no-session-persistence","--restricted","--strict-mcp-config","--disable-slash-commands"]:
            self.assertIn(flag,args)
        for flag, value in [("--model","haiku"),("--effort","low"),("--tools","")]:
            self.assertEqual(args[args.index(flag)+1], value)

    def test_vacuum_intents_from_both_providers_are_parameterless(self):
        for action, text in [("vacuum_start", "Please run the vacuum"),
                             ("vacuum_dock", "Send the robot vacuum back to its dock")]:
            intent = dict(action=action, name="", minutes=0)
            (self.root / "reply").write_text(json.dumps(intent))
            for provider in ("claude", "codex"):
                with self.subTest(provider=provider, action=action):
                    request = dict(REQUEST, provider=provider, text=text)
                    self.assertEqual(self.post("/interpret", request), intent)

    def test_reject_vacuum_parameters_and_unknown_commands(self):
        for action in ("vacuum_start", "vacuum_dock"):
            intent = dict(action=action, name="", minutes=0)
            for extra in (dict(name="Kitchen"), dict(minutes=1), dict(minutes=False),
                          dict(action="vacuum_drive"), dict(rooms=[1])):
                with self.subTest(action=action, extra=extra), self.assertRaises(ValueError):
                    voice.parse_intent(json.dumps(dict(intent, **extra)))

    def test_vacuum_catalogue_is_limited_to_explicit_requests(self):
        (self.root / "signed").touch()
        self.post("/warm", {"provider": "codex"})
        args = dict(action="clean_rooms", room_names=["Kitchen"], repeats=2)
        intent = dict(action="vacuum", name="", minutes=0, tool="vacuum_control", args=args)
        (self.root / "reply").write_text(json.dumps(intent))
        for provider in ("claude", "codex"):
            with self.subTest(provider=provider):
                request = dict(REQUEST, provider=provider, text="Run the vacuum in the kitchen twice")
                self.assertEqual(self.post("/interpret", dict(request, vacuum="on")), intent)
        (self.root / "reply").unlink()
        self.assertEqual(self.post("/interpret", REQUEST), EXPECTED)
        records = self.record()
        threads = [r["params"] for r in records if isinstance(r, dict) and r.get("method") == "thread/start"]
        turns = [r["params"]["threadId"] for r in records if isinstance(r, dict) and r.get("method") == "turn/start"]
        self.assertEqual(len(threads), 2)
        self.assertNotEqual(turns[0], turns[1])
        self.assertNotIn("vacuum_control", threads[0]["baseInstructions"])
        self.assertIn("vacuum_control", threads[1]["baseInstructions"])
        self.assertEqual(threads[1]["dynamicTools"], [])
        claude = next(r for r in records if isinstance(r, list) and "-p" in r)
        self.assertEqual(claude[claude.index("--system-prompt")+1], threads[1]["baseInstructions"])
        self.assertEqual(claude[claude.index("--tools")+1], "")

    def test_vacuum_schema_rejected_without_server_flag(self):
        (self.root / "reply").write_text(json.dumps(dict(
            action="vacuum", name="", minutes=0, tool="vacuum_status", args={})))
        for provider in ("claude", "codex"):
            self.post("/interpret", dict(REQUEST, provider=provider), status=502)
        for value in (False, 1, "off", "ON", "vacuum_status"):
            self.post("/interpret", dict(REQUEST, vacuum=value), status=400)
        self.post("/warm", dict(provider="codex", vacuum="on"), status=400)

    def test_vacuum_wire_tool_names_match_registered_tools(self):
        tools = Path(voice.__file__).resolve().parents[1] / "cmd/nas-search/vacuum_tools.go"
        registered = set(re.findall(r'Name: "(vacuum_[a-z_]+)"', tools.read_text()))
        self.assertEqual(len(registered), 25)
        for tool in registered:
            intent = dict(action="vacuum", name="", minutes=0, tool=tool, args={})
            self.assertEqual(voice.parse_intent(json.dumps(intent), vacuum=True), intent)
            self.assertIn(tool, voice.VACUUM_POLICY)

    def test_vacuum_response_envelope_is_strict_and_bounded(self):
        intent = dict(action="vacuum", name="", minutes=0, tool="vacuum_options", args={})
        for extra in (dict(name="Room"), dict(minutes=1), dict(minutes=False), dict(args=[]),
                      dict(tool="vacuum_reset"), dict(tool="search"), dict(tool=None),
                      dict(action="start"), dict(extra="x"), dict(args={"n": float("nan")}),
                      dict(args={"search": "é" * 1494})):
            with self.subTest(fields=list(extra)), self.assertRaises(ValueError):
                voice.parse_intent(json.dumps(dict(intent, **extra)), vacuum=True)
        intent["args"] = {"search": "é" * 1493 + "x"}  # Exactly 3000 UTF-8 bytes.
        self.assertEqual(voice.parse_intent(json.dumps(intent), vacuum=True), intent)
        with self.assertRaises(ValueError):
            voice.parse_intent(json.dumps(dict(intent, args={})).replace("{}", '{"x":1,"x":2}'), vacuum=True)
        self.assertEqual(voice.parse_intent(json.dumps(EXPECTED), vacuum=True), EXPECTED)

    def test_room_and_shortcut_context_stays_in_user_input(self):
        catalog = dict(name="Rover", rooms=["Main Bathroom"], shortcuts=["After lunch"])
        data = dict(REQUEST, vacuum="on", vocabulary=json.dumps(catalog))
        with patch.object(self.worker, "app_server") as server:
            self.worker.dispatch("/interpret", voice.decode("/interpret", json.dumps(data)))
            prompt = server.return_value.interpret.call_args.args[0]
            self.assertEqual(json.loads(prompt)["vocabulary"], catalog)
        for bad in [dict(REQUEST,vocabulary="{}"), dict(data,vocabulary='{"rooms": 1}')]:
            with self.assertRaises(ValueError):
                voice.decode("/interpret", json.dumps(bad))

    def test_status_fields_are_read_only(self):
        intent = dict(action="vacuum", name="", minutes=0, tool="vacuum_status",
                      args={"state": False, "battery": True})
        self.assertEqual(voice.parse_intent(json.dumps(intent), True)["args"], {})

    def test_expanded_request_allows_cold_start(self):
        with patch.object(self.worker, "app_server") as server:
            started = time.monotonic()
            self.worker.interpret("codex", "vacuum status", "", True)
            budget = server.call_args.args[0] - started
            self.assertTrue(30 <= budget < 31, budget)

    def test_accepts_slow_provider_without_retry(self):
        (self.root / "timeout").touch()
        self.assertEqual(self.post("/interpret", REQUEST), EXPECTED)
        self.assertEqual(voice.INTERPRET_SECONDS, 20)

    def test_provider_timeout_and_invalid_result(self):
        (self.root / "timeout").touch()
        with patch.object(voice, "INTERPRET_SECONDS", 0.2):
            self.post("/interpret", REQUEST, status=504)
        (self.root / "timeout").unlink()
        (self.root / "invalid").touch()
        self.post("/interpret", REQUEST, status=502)

    def test_temporary_codex_code_private_and_expires(self):
        self.assertEqual(self.post("/login/status", CODEX), {"state":"disconnected"})
        pending = self.post("/login/start", CODEX)
        self.assertEqual(pending, {"state":"pending","url":"https://auth.openai.com/codex/device","code":"ABCD-12345"})
        self.assertEqual(self.post("/login/status", CODEX), pending)
        other = dict(CODEX,actor="other")
        for route in ["/login/status","/login/start"]:
            self.assertNotIn("code",self.post(route,other))
        self.now += 901
        self.assertEqual(self.post("/login/status",CODEX), {"state":"disconnected"})
        self.assertEqual(self.post("/login/start",CODEX), pending)
        (self.root / "signed").touch()
        for _ in range(50):
            state=self.post("/login/status",CODEX)
            if state == {"state":"connected"}: break
            time.sleep(.02)
        self.assertEqual(state,{"state":"connected"})

    def test_claude_login_prompt_and_completion(self):
        pending = self.post("/login/start", CLAUDE)
        self.assertEqual(pending, {"state":"pending","url":"https://claude.ai/oauth/authorize?client_id=example&state=test"})
        completion = dict(CLAUDE,code="oneTime-code#state")
        self.post("/login/finish", dict(CLAUDE,code="injected\nsecond"),status=400)
        self.assertEqual(self.post("/login/finish",dict(completion,actor="other")),{"state":"error"})
        self.assertEqual(self.post("/login/finish",completion),{"state":"connected"})
        self.assertEqual(self.post("/login/finish",completion),{"state":"error"})
        self.assertNotIn(completion["code"],repr(self.record()))

    def test_reject_non_provider_url(self):
        (self.root / "rogue").touch()
        self.assertEqual(self.post("/login/start",CLAUDE), {"state":"error"})

    def test_secret_file(self):
        secret = self.root / "key"
        secret.write_text(TOKEN+"\n")
        secret.chmod(0o644)
        with self.assertRaises(ValueError):
            voice.read_token(secret)
        secret.chmod(0o600)
        self.assertEqual(voice.read_token(secret), TOKEN)
        secret.write_text("short")
        with self.assertRaises(ValueError):
            voice.read_token(secret)

    def test_warm_prepares_thread_without_billing_a_turn(self):
        (self.root / "signed").touch()
        for _ in range(2):
            self.assertEqual(self.post("/warm", {"provider": "codex"}), {"state": "connected"})
        methods = [r["method"] for r in self.record() if isinstance(r, dict)]
        self.assertEqual(methods.count("thread/start"), 1)
        self.assertNotIn("turn/start", methods)

    def test_exiting_cli_is_reaped_even_if_process_group_is_already_gone(self):
        cli = self.worker.spawn("claude", ["auth", "status"])
        with patch.object(voice.os, "killpg", side_effect=PermissionError):
            cli.close()
        self.assertTrue(cli.done())
        self.assertTrue(cli.process.stdin.closed)
        self.assertTrue(cli.process.stdout.closed)

    def test_status_prompt_expires_without_another_request(self):
        self.post("/login/start", CODEX)
        cli = self.worker.pending["codex"].cli
        self.now += 901
        self.http.service_actions()
        self.assertTrue(cli.done())
        self.assertEqual(self.worker.pending, {})

    def test_reject_invalid_sign_in_codes(self):
        for code in ["\x1b", "bad\ncode", "hello world", "foo\tbar"]:
            self.post("/login/finish", dict(CLAUDE, code=code), status=400)
