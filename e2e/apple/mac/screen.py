"""What the Mac pictures note about the display a run started on."""

import ctypes
import ctypes.util
import re
import subprocess


def screen():
    """Whether the display sleeps or the screen is locked (read only). A run that started on a sleeping Mac skipped
    its boards: the window was listed but not offered through accessibility."""
    try:
        cg = ctypes.CDLL(ctypes.util.find_library("CoreGraphics"))
        cg.CGMainDisplayID.restype = ctypes.c_uint32
        asleep = bool(cg.CGDisplayIsAsleep(cg.CGMainDisplayID()))
    except (OSError, AttributeError, TypeError):
        asleep = None
    try:
        io = subprocess.run(["ioreg", "-n", "Root", "-d1"], capture_output=True, text=True, check=False).stdout
        locked = bool(re.search(r'"CGSSessionScreenIsLocked"\s*=\s*Yes', io))
    except OSError:
        locked = None
    return f"display asleep: {asleep}, screen locked: {locked}"
