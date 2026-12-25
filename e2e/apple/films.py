"""Films of a simulator (apple.yml, shots): follows the log of the UI tests, records from the ROLL:<board> a test prints
to its CUT:<board>, and plays every movement ten times slower from SLOW:1 to SLOW:0. <letter> is P or D, as in the
pictures' names."""

import re
import signal
import subprocess
import sys
import time
from pathlib import Path

SAYS = re.compile(r"(ROLL|CUT|SLOW):(\w+)")
SLOW = "com.apple.UIKit.SimulatorSlowMotionAnimationState"


def lines(log: Path, limit: float):
    end = time.monotonic() + limit
    while not log.exists() and time.monotonic() < end:
        time.sleep(0.2)
    with log.open(errors="replace") as f:
        rest = ""
        while time.monotonic() < end:
            rest += f.read()
            *whole, rest = rest.split("\n")
            yield from whole
            time.sleep(0.1)


def roll(device: str, film: Path) -> subprocess.Popen:
    # simctl writes a film's end only on SIGINT, which a script's background job ignores and hands on.
    return subprocess.Popen(
        ["xcrun", "simctl", "io", device, "recordVideo", "--codec=h264", "--force", str(film)],
        preexec_fn=lambda: signal.signal(signal.SIGINT, signal.SIG_DFL),
    )


def cut(film: subprocess.Popen | None) -> None:
    if film and film.poll() is None:
        film.send_signal(signal.SIGINT)
        try:
            film.wait(20)
        except subprocess.TimeoutExpired:
            film.kill()


def main(log: str, device: str, folder: str, letter: str) -> None:
    now = None
    for line in lines(Path(log), 7200):
        if "** TEST" in line:
            break
        for what, name in SAYS.findall(line):
            if what == "SLOW":
                subprocess.run(["xcrun", "simctl", "spawn", device, "notifyutil", "-s", SLOW, name, "-p", SLOW], check=False)
                continue
            cut(now)
            now = roll(device, Path(folder) / f"{letter}{name}.mov") if what == "ROLL" else None
    cut(now)


if __name__ == "__main__":
    main(*sys.argv[1:5])
