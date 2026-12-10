"""The sidecar as the daemon runs it: a process, one JSON request a line on stdin, one reply a line out."""

from __future__ import annotations

import base64
import io
import json
from typing import TYPE_CHECKING

from conftest import sidecar
from PIL import Image

import sandbox

if TYPE_CHECKING:
    from pathlib import Path

VERSION = {"id": 99, "method": "version"}
VERSION_REPLY = {"id": 99, "result": {"version": sandbox.__version__}}


def test_fake_desktop_session_answers_every_request_in_order_with_its_id(tmp_path: Path) -> None:
    run = sidecar(
        ["fake"],
        [
            {"id": 1, "method": "start"},
            {"id": 2, "method": "click", "params": {"x": 10, "y": 20}},
            {"id": 3, "method": "type", "params": {"text": "hello"}},
            {"id": 4, "method": "key", "params": {"keys": "ctrl+a"}},
            {"id": 5, "method": "scroll", "params": {"dy": -2}},
            {"id": 6, "method": "move", "params": {"x": 1, "y": 2}},
            {"id": 7, "method": "drag", "params": {"x": 1, "y": 2, "to_x": 3, "to_y": 4}},
            {"id": 8, "method": "paste", "params": {"text": "clip"}},
            {"id": 9, "method": "shell", "params": {"cmd": "ls"}},
            {"id": 10, "method": "version", "params": None},
            {"id": 11, "method": "stop"},
        ],
        tmp_path,
    )
    assert run.replies == [
        {"id": 1, "result": {"width": 1280, "height": 800}},
        *[{"id": i, "result": {}} for i in range(2, 9)],
        {"id": 9, "result": {"stdout": "", "stderr": "no shell in the test desktop", "code": 127}},
        {"id": 10, "result": {"version": sandbox.__version__}},
        {"id": 11, "result": {}},
    ]
    assert (run.code, run.stderr) == (0, "")


def test_screenshot_reply_is_a_base64_jpeg_scaled_to_max_width(tmp_path: Path) -> None:
    run = sidecar(["fake"], [{"id": "shot", "method": "screenshot", "params": {"max_width": 320}}], tmp_path)
    (reply,) = run.replies
    assert (reply["id"], reply["result"]["width"], reply["result"]["height"]) == ("shot", 1280, 800)
    im = Image.open(io.BytesIO(base64.b64decode(reply["result"]["jpeg"], validate=True)))
    assert (im.format, im.size) == ("JPEG", (320, 200))


def test_each_failure_is_an_error_reply_with_the_request_id_and_the_loop_goes_on(tmp_path: Path) -> None:
    run = sidecar(
        ["fake"],
        [
            {"id": 1, "method": "reboot"},
            {"id": 2},
            {"id": 3, "method": "click", "params": {"y": 1}},
            {"id": 4, "method": "click", "params": {"x": "left", "y": 1}},
            {"id": 5, "method": "click", "params": [1, 2]},
            {"id": 6, "method": "type", "params": "abc"},
            {"id": 7, "method": "screenshot", "params": {"max_width": 0}},
            {"method": "nothing"},
            VERSION,
        ],
        tmp_path,
    )
    assert [r["id"] for r in run.replies] == [1, 2, 3, 4, 5, 6, 7, None, 99]
    assert all(
        set(r) == {"id", "error"} and isinstance(r["error"], str) and r["error"] for r in run.replies[:-1]
    )
    assert run.replies[0]["error"] == "unknown method reboot"
    assert run.replies[1]["error"] == "unknown method "
    assert "x" in run.replies[2]["error"]
    assert "left" in run.replies[3]["error"]
    assert run.replies[-1] == VERSION_REPLY
    assert run.code == 0


def test_a_line_that_is_not_json_gets_no_reply_and_the_next_request_is_served(tmp_path: Path) -> None:
    bad = [
        b"{nope\n",
        b"\n",
        b"   \n",
        b'{"id": 1, "method": "version"\n',
        b'{"id": 1,\n',
        b"[" * 3000 + b"\n",
    ]
    for line in bad:
        run = sidecar(["fake"], [line, VERSION], tmp_path)
        assert run.replies == [VERSION_REPLY], line[:30]
        assert run.code == 0


def test_a_last_request_without_a_newline_is_still_answered(tmp_path: Path) -> None:
    run = sidecar(["fake"], [json.dumps(VERSION).encode()], tmp_path)
    assert run.replies == [VERSION_REPLY]


def test_no_input_ends_the_sidecar_cleanly_with_no_output(tmp_path: Path) -> None:
    run = sidecar(["fake"], [], tmp_path)
    assert (run.replies, run.code, run.stderr) == ([], 0, "")


def test_a_request_just_under_the_line_limit_is_served(tmp_path: Path) -> None:
    text = "a" * 60_000
    run = sidecar(["fake"], [{"id": 1, "method": "paste", "params": {"text": text}}, VERSION], tmp_path)
    assert run.replies == [{"id": 1, "result": {}}, VERSION_REPLY]


def test_text_outside_ascii_round_trips_as_one_json_line(tmp_path: Path) -> None:
    run = sidecar(["fake"], [{"id": "né ☃", "method": "type", "params": {"text": "x\ny"}}], tmp_path)
    assert run.replies == [{"id": "né ☃", "result": {}}]


def test_cua_session_starts_an_ephemeral_sandbox_and_tears_it_down_at_end_of_input(tmp_path: Path) -> None:
    run = sidecar(
        ["cua"],
        [
            {"id": 1, "method": "start"},
            {"id": 2, "method": "click", "params": {"x": 3, "y": 4, "button": "double"}},
            {"id": 3, "method": "key", "params": {"keys": "ctrl+shift+t"}},
            {"id": 4, "method": "shell", "params": {"cmd": "uname"}},
            {"id": 5, "method": "screenshot", "params": {"max_width": 512}},
        ],
        tmp_path,
    )
    assert run.replies[:4] == [
        {"id": 1, "result": {"width": 1024, "height": 768}},
        {"id": 2, "result": {}},
        {"id": 3, "result": {}},
        {"id": 4, "result": {"stdout": "ran uname\n", "stderr": "", "code": 0}},
    ]
    shot = run.replies[4]["result"]
    assert (shot["width"], shot["height"]) == (1024, 768)
    assert Image.open(io.BytesIO(base64.b64decode(shot["jpeg"]))).size == (512, 384)
    options = {"kind": "container", "runtime": "runc", "telemetry_enabled": False}
    assert run.journal == [
        ["ephemeral", ["linux"], options],
        ["enter"],
        ["mouse.double_click", 3, 4],
        ["keyboard.key_down", "ctrl"],
        ["keyboard.key_down", "shift"],
        ["keyboard.keypress", "t"],
        ["keyboard.key_up", "shift"],
        ["keyboard.key_up", "ctrl"],
        ["shell.run", "uname"],
        ["exit"],
    ]
    assert run.code == 0


def test_cua_action_before_start_is_an_error_reply_not_a_crash(tmp_path: Path) -> None:
    run = sidecar(
        ["cua"],
        [{"id": 1, "method": "screenshot"}, {"id": 2, "method": "type", "params": {"text": "x"}}],
        tmp_path,
    )
    assert [set(r) for r in run.replies] == [{"id", "error"}, {"id", "error"}]
    assert run.code == 0


def test_host_session_sends_input_to_the_display_it_was_given(tmp_path: Path) -> None:
    run = sidecar(
        ["host", "--display", ":7"],
        [
            {"id": 1, "method": "start"},
            {"id": 2, "method": "move", "params": {"x": 30, "y": 40}},
            {"id": 3, "method": "shell", "params": {"cmd": "ls"}},
            {"id": 4, "method": "key", "params": {"keys": "ctrl+nosuchkey"}},
            {"id": 5, "method": "screenshot"},
        ],
        tmp_path,
    )
    assert run.replies[:4] == [
        {"id": 1, "result": {"width": 320, "height": 200}},
        {"id": 2, "result": {}},
        {
            "id": 3,
            "result": {"stdout": "", "stderr": "the real screen has no shell; use your own", "code": 127},
        },
        {"id": 4, "error": "unknown key nosuchkey"},
    ]
    shot = run.replies[4]["result"]
    assert Image.open(io.BytesIO(base64.b64decode(shot["jpeg"]))).size == (320, 200)
    assert run.journal == [["display", ":7"], ["input", 6, 0, 30, 40], ["sync"], ["close"]]


def test_host_without_xtest_refuses_to_start_and_says_why(tmp_path: Path) -> None:
    run = sidecar(["host", "--display", ":7"], [{"id": 1, "method": "start"}, VERSION], tmp_path, xtest=False)
    assert run.replies == [
        {"id": 1, "error": "display :7 has no XTEST, so input cannot reach it"},
        VERSION_REPLY,
    ]
