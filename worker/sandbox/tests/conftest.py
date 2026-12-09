"""What every test shares: the fakes in place, a clean journal, and the sidecar run as a real process."""

from __future__ import annotations

import asyncio
import json
import os
import sys
from dataclasses import dataclass
from pathlib import Path
from typing import TYPE_CHECKING, Any

import fakes
import pytest

if TYPE_CHECKING:
    from collections.abc import Iterator

FAKES = Path(__file__).with_name("fakes.py")


@pytest.fixture(autouse=True)
def clean_fakes(monkeypatch: pytest.MonkeyPatch) -> Iterator[None]:
    fakes.install()
    fakes.JOURNAL.clear()
    monkeypatch.setattr(fakes, "SWITCHES", dict(fakes.SWITCHES))
    monkeypatch.delenv("SANDBOX_FAKE_JOURNAL", raising=False)
    monkeypatch.delenv("SANDBOX_RUNTIME", raising=False)
    monkeypatch.delenv("DISPLAY", raising=False)
    yield
    fakes.FakeDisplay.full = False


@dataclass
class Run:
    replies: list[dict[str, Any]]
    code: int
    stderr: str
    journal: list[list[Any]]


def sidecar(args: list[str], lines: list[dict[str, Any] | bytes], tmp_path: Path, **switches: bool) -> Run:
    """Start the sidecar over the fakes, write every line to its stdin, close it, and collect what it said."""
    journal = tmp_path / "journal.jsonl"
    env = {k: v for k, v in os.environ.items() if k not in {"SANDBOX_RUNTIME", "DISPLAY"}}
    env["SANDBOX_FAKE_JOURNAL"] = str(journal)
    env.update({f"SANDBOX_FAKE_{k.upper()}": "1" if v else "0" for k, v in switches.items()})
    sent = b"".join(ln if isinstance(ln, bytes) else json.dumps(ln).encode() + b"\n" for ln in lines)

    async def go() -> tuple[bytes, bytes, int]:
        proc = await asyncio.create_subprocess_exec(
            sys.executable,
            str(FAKES),
            *args,
            stdin=asyncio.subprocess.PIPE,
            stdout=asyncio.subprocess.PIPE,
            stderr=asyncio.subprocess.PIPE,
            env=env,
        )
        try:
            out, err = await asyncio.wait_for(proc.communicate(sent), 60)
        finally:
            if proc.returncode is None:
                proc.kill()
        return out, err, proc.returncode or 0

    out, err, code = asyncio.run(go())
    events = (
        [json.loads(ln) for ln in journal.read_text(encoding="utf-8").splitlines()]
        if journal.exists()
        else []
    )
    return Run([json.loads(ln) for ln in out.splitlines()], code, err.decode(), events)
