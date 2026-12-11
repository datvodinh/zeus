"""Screens the sidecar can drive: a Cua sandbox, the real X screen, or a drawn stand-in for tests."""

from __future__ import annotations

import io
import os
import shlex
from typing import ClassVar, Protocol

from PIL import Image, ImageDraw

from sandbox.labels import ATSPI, desktop_python, run_atspi

# The Cua desktop's session bus, where AT-SPI is found, for a shell that does not say.
CUA_BUS = "unix:path=/run/cua-desktop/bus"


class Backend(Protocol):
    async def start(self) -> dict: ...
    async def screenshot(self) -> bytes: ...  # PNG or JPEG bytes
    async def click(self, x: int, y: int, button: str) -> None: ...
    async def type(self, text: str) -> None: ...
    async def key(self, keys: str) -> None: ...
    async def scroll(self, x: int, y: int, dy: int) -> None: ...
    async def move(self, x: int, y: int) -> None: ...
    async def drag(self, x: int, y: int, to_x: int, to_y: int, button: str) -> None: ...
    async def paste(self, text: str) -> None: ...
    async def shell(self, cmd: str) -> dict: ...
    async def ax_at(self, x: int, y: int) -> str: ...
    async def ax_focused(self) -> str: ...
    async def stop(self) -> None: ...


class CuaBackend:
    """A Linux desktop container from the Cua SDK (runc; gVisor when the machine has it).

    Ephemeral for an agent's desktop. With a name it is the computer's standing desktop:
    suspended on stop and resumed on start, so its home (and every sign-in in it) stays.
    """

    def __init__(self, image: str = "linux", runtime: str | None = None, name: str | None = None) -> None:
        self.image = image
        self.runtime = runtime or os.environ.get("SANDBOX_RUNTIME", "runc")
        self.name = name
        self._cm = None
        self.sb = None

    async def start(self) -> dict:
        os.environ.setdefault("CUA_TELEMETRY", "0")
        from cua_sandbox import Image as CuaImage
        from cua_sandbox import Sandbox

        img = CuaImage.linux() if self.image == "linux" else CuaImage.linux(self.image)
        if self.name:
            try:
                self.sb = await Sandbox.resume(self.name)
            except Exception:  # noqa: BLE001 - not suspended: connect, else create
                try:
                    self.sb = await Sandbox.connect(self.name, telemetry_enabled=False)
                except Exception:  # noqa: BLE001
                    self.sb = await Sandbox.create(
                        img, name=self.name, kind="container", runtime=self.runtime, telemetry_enabled=False
                    )
        else:
            self._cm = Sandbox.ephemeral(img, kind="container", runtime=self.runtime, telemetry_enabled=False)
            self.sb = await self._cm.__aenter__()
        w, h = await self.sb.get_dimensions()
        return {"width": w, "height": h}

    async def screenshot(self) -> bytes:
        return await self.sb.screenshot()

    async def click(self, x: int, y: int, button: str) -> None:
        if button == "right":
            await self.sb.mouse.right_click(x, y)
        elif button == "double":
            await self.sb.mouse.double_click(x, y)
        else:
            await self.sb.mouse.click(x, y)

    async def type(self, text: str) -> None:
        await self.sb.keyboard.type(text)

    async def key(self, keys: str) -> None:
        parts = [k.strip() for k in keys.split("+") if k.strip()]
        if len(parts) == 1:
            await self.sb.keyboard.keypress(parts[0])
            return
        for k in parts[:-1]:
            await self.sb.keyboard.key_down(k)
        await self.sb.keyboard.keypress(parts[-1])
        for k in reversed(parts[:-1]):
            await self.sb.keyboard.key_up(k)

    async def scroll(self, x: int, y: int, dy: int) -> None:
        await self.sb.mouse.scroll(x, y, 0, dy)

    async def move(self, x: int, y: int) -> None:
        await self.sb.mouse.move(x, y)

    async def drag(self, x: int, y: int, to_x: int, to_y: int, button: str) -> None:
        await self.sb.mouse.drag(x, y, to_x, to_y, button=button)

    async def paste(self, text: str) -> None:
        await self.sb.clipboard.set(text)
        await self.key("ctrl+v")

    async def shell(self, cmd: str) -> dict:
        r = await self.sb.shell.run(cmd)
        return {"stdout": r.stdout, "stderr": r.stderr, "code": r.returncode}

    async def _atspi(self, args: list[str]) -> str:
        bus = "DBUS_SESSION_BUS_ADDRESS=${DBUS_SESSION_BUS_ADDRESS:-" + CUA_BUS + "}"
        r = await self.sb.shell.run(f"{bus} python3 -c {shlex.quote(ATSPI)} {shlex.join(args)}")
        return r.stdout.strip() if r.returncode == 0 else ""

    async def ax_at(self, x: int, y: int) -> str:
        return await self._atspi(["at", str(x), str(y)])

    async def ax_focused(self) -> str:
        return await self._atspi(["focus"])

    async def stop(self) -> None:
        if self._cm is not None:
            await self._cm.__aexit__(None, None, None)
            self._cm = None
        elif self.name and self.sb is not None:
            from cua_sandbox import Sandbox

            await Sandbox.suspend(self.name)
            self.sb = None


class HostBackend:
    """The computer's real screen on an X display (XTEST for input). Nothing is started or stopped: the
    person's own session stays as it is; the sidecar only reads its pixels and sends input while it runs.
    """

    KEYS: ClassVar[dict[str, str]] = {
        "enter": "Return",
        "return": "Return",
        "escape": "Escape",
        "esc": "Escape",
        "tab": "Tab",
        "space": "space",
        "backspace": "BackSpace",
        "delete": "Delete",
        "insert": "Insert",
        "home": "Home",
        "end": "End",
        "pageup": "Prior",
        "pagedown": "Next",
        "up": "Up",
        "down": "Down",
        "left": "Left",
        "right": "Right",
        "ctrl": "Control_L",
        "control": "Control_L",
        "shift": "Shift_L",
        "alt": "Alt_L",
        "option": "Alt_L",
        "super": "Super_L",
        "cmd": "Super_L",
        "meta": "Super_L",
        "capslock": "Caps_Lock",
    }
    BUTTONS: ClassVar[dict[str, int]] = {"left": 1, "middle": 2, "right": 3}

    def __init__(self, display: str | None = None) -> None:
        self.display_name = display or os.environ.get("DISPLAY", ":0")
        self.d = None
        self.root = None
        self.spare = 0

    async def start(self) -> dict:
        from Xlib import display as xdisplay

        self.d = xdisplay.Display(self.display_name)
        if not self.d.has_extension("XTEST"):
            raise RuntimeError(f"display {self.display_name} has no XTEST, so input cannot reach it")
        self.root = self.d.screen().root
        g = self.root.get_geometry()
        return {"width": g.width, "height": g.height}

    async def screenshot(self) -> bytes:
        from Xlib import X

        g = self.root.get_geometry()
        raw = self.root.get_image(0, 0, g.width, g.height, X.ZPixmap, 0xFFFFFFFF)
        im = Image.frombytes("RGB", (g.width, g.height), raw.data, "raw", "BGRX")
        buf = io.BytesIO()
        im.save(buf, "JPEG", quality=80)
        return buf.getvalue()

    def _fake(self, kind: int, detail: int, x: int = 0, y: int = 0) -> None:
        from Xlib.ext import xtest

        xtest.fake_input(self.d, kind, detail, x=x, y=y)

    def _move(self, x: int, y: int) -> None:
        from Xlib import X

        self._fake(X.MotionNotify, 0, x, y)

    def _button(self, button: int, down: bool) -> None:
        from Xlib import X

        self._fake(X.ButtonPress if down else X.ButtonRelease, button)

    def _keycode(self, name: str) -> tuple[int, bool]:
        from Xlib import XK

        sym = XK.string_to_keysym(self.KEYS.get(name.lower(), name))
        if sym == 0 and len(name) == 1:
            sym = ord(name) if ord(name) < 0x100 else 0x01000000 | ord(name)
        if sym == 0:
            raise ValueError(f"unknown key {name}")
        code = self.d.keysym_to_keycode(sym)
        if code:
            shifted = self.d.keycode_to_keysym(code, 0) != sym and self.d.keycode_to_keysym(code, 1) == sym
            return code, shifted
        return self._remap(sym), False

    def _remap(self, sym: int) -> int:
        if not self.spare:
            lo, hi = self.d.display.info.min_keycode, self.d.display.info.max_keycode
            mapping = self.d.get_keyboard_mapping(lo, hi - lo + 1)
            for i, row in enumerate(mapping):
                if not any(row):
                    self.spare = lo + i
            if not self.spare:
                raise ValueError("no free keycode to type this character")
        self.d.change_keyboard_mapping(self.spare, [(sym,) * 4])
        self.d.sync()
        return self.spare

    def _key(self, code: int, down: bool) -> None:
        from Xlib import X

        self._fake(X.KeyPress if down else X.KeyRelease, code)

    def _press(self, names: list[str]) -> None:
        codes = []
        for n in names:
            code, shifted = self._keycode(n)
            if shifted:
                codes.append(self._keycode("shift")[0])
            codes.append(code)
        for c in codes:
            self._key(c, True)
        for c in reversed(codes):
            self._key(c, False)
        self.d.sync()

    async def click(self, x: int, y: int, button: str) -> None:
        self._move(x, y)
        times = 2 if button == "double" else 1
        b = self.BUTTONS.get(button, 1)
        for _ in range(times):
            self._button(b, True)
            self._button(b, False)
        self.d.sync()

    async def type(self, text: str) -> None:
        for ch in text:
            self._press(["Return" if ch == "\n" else "Tab" if ch == "\t" else ch])

    async def key(self, keys: str) -> None:
        self._press([k.strip() for k in keys.split("+") if k.strip()])

    async def scroll(self, x: int, y: int, dy: int) -> None:
        self._move(x, y)
        b = 5 if dy > 0 else 4
        for _ in range(abs(dy)):
            self._button(b, True)
            self._button(b, False)
        self.d.sync()

    async def move(self, x: int, y: int) -> None:
        self._move(x, y)
        self.d.sync()

    async def drag(self, x: int, y: int, to_x: int, to_y: int, button: str) -> None:
        b = self.BUTTONS.get(button, 1)
        self._move(x, y)
        self._button(b, True)
        steps = 12
        for i in range(1, steps + 1):
            self._move(x + (to_x - x) * i // steps, y + (to_y - y) * i // steps)
        self._button(b, False)
        self.d.sync()

    async def paste(self, text: str) -> None:
        await self.type(text)

    async def shell(self, cmd: str) -> dict:
        return {"stdout": "", "stderr": "the real screen has no shell; use your own", "code": 127}

    async def ax_at(self, x: int, y: int) -> str:
        env = {**os.environ, "DISPLAY": self.display_name}
        return await run_atspi(desktop_python(), ["at", str(x), str(y)], env)

    async def ax_focused(self) -> str:
        env = {**os.environ, "DISPLAY": self.display_name}
        return await run_atspi(desktop_python(), ["focus"], env)

    async def stop(self) -> None:
        if self.d is not None:
            self.d.close()
            self.d = None


class FakeBackend:
    """A drawn 1280x800 screen with two named buttons, showing what was clicked and typed. For e2e tests."""

    W, H = 1280, 800
    BUTTONS: ClassVar[dict[str, tuple[int, int, int, int]]] = {
        "Send": (960, 700, 1120, 750),
        "Delete draft": (760, 700, 920, 750),
    }

    def __init__(self) -> None:
        self.typed = ""
        self.clicks: list[tuple[int, int]] = []
        self.keys: list[str] = []
        self.focus = ""

    def _button(self, x: int, y: int) -> str:
        for name, (left, top, right, bottom) in self.BUTTONS.items():
            if left <= x <= right and top <= y <= bottom:
                return name
        return ""

    async def start(self) -> dict:
        return {"width": self.W, "height": self.H}

    async def screenshot(self) -> bytes:
        im = Image.new("RGB", (self.W, self.H), (236, 239, 244))
        d = ImageDraw.Draw(im)
        d.rectangle([0, 0, self.W, 36], fill=(46, 52, 64))
        d.text((16, 12), "Test desktop", fill=(236, 239, 244))
        d.rectangle([200, 200, 1080, 260], outline=(76, 86, 106), width=2, fill=(255, 255, 255))
        d.text((212, 222), self.typed[-120:], fill=(20, 20, 20))
        for name, (left, top, right, bottom) in self.BUTTONS.items():
            d.rectangle([left, top, right, bottom], fill=(26, 115, 232))
            d.text((left + 16, top + 18), name, fill=(255, 255, 255))
        for x, y in self.clicks[-20:]:
            d.ellipse([x - 6, y - 6, x + 6, y + 6], outline=(191, 97, 106), width=3)
        d.text((16, self.H - 24), "keys: " + " ".join(self.keys[-10:]), fill=(76, 86, 106))
        buf = io.BytesIO()
        im.save(buf, "JPEG", quality=70)
        return buf.getvalue()

    async def click(self, x: int, y: int, button: str) -> None:
        self.clicks.append((x, y))
        self.focus = self._button(x, y)

    async def type(self, text: str) -> None:
        self.typed += text

    async def key(self, keys: str) -> None:
        self.keys.append(keys)

    async def scroll(self, x: int, y: int, dy: int) -> None:
        self.keys.append(f"scroll {dy}")

    async def move(self, x: int, y: int) -> None:
        self.keys.append(f"move {x},{y}")

    async def drag(self, x: int, y: int, to_x: int, to_y: int, button: str) -> None:
        self.keys.append(f"drag {x},{y}-{to_x},{to_y}")

    async def paste(self, text: str) -> None:
        self.typed += text

    async def shell(self, cmd: str) -> dict:
        return {"stdout": "", "stderr": "no shell in the test desktop", "code": 127}

    async def ax_at(self, x: int, y: int) -> str:
        return self._button(x, y)

    async def ax_focused(self) -> str:
        return self.focus

    async def stop(self) -> None:
        return None
