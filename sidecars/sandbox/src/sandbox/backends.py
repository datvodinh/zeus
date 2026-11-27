"""Screens the sidecar can drive: a Cua sandbox, or a drawn stand-in for end-to-end tests."""

from __future__ import annotations

import io
import os
from typing import Protocol

from PIL import Image, ImageDraw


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

    async def stop(self) -> None:
        if self._cm is not None:
            await self._cm.__aexit__(None, None, None)
            self._cm = None
        elif self.name and self.sb is not None:
            from cua_sandbox import Sandbox

            await Sandbox.suspend(self.name)
            self.sb = None


class FakeBackend:
    """A drawn 1280x800 screen that shows what was clicked and typed. Used by end-to-end tests."""

    W, H = 1280, 800

    def __init__(self) -> None:
        self.typed = ""
        self.clicks: list[tuple[int, int]] = []
        self.keys: list[str] = []

    async def start(self) -> dict:
        return {"width": self.W, "height": self.H}

    async def screenshot(self) -> bytes:
        im = Image.new("RGB", (self.W, self.H), (236, 239, 244))
        d = ImageDraw.Draw(im)
        d.rectangle([0, 0, self.W, 36], fill=(46, 52, 64))
        d.text((16, 12), "Test desktop", fill=(236, 239, 244))
        d.rectangle([200, 200, 1080, 260], outline=(76, 86, 106), width=2, fill=(255, 255, 255))
        d.text((212, 222), self.typed[-120:], fill=(20, 20, 20))
        for x, y in self.clicks[-20:]:
            d.ellipse([x - 6, y - 6, x + 6, y + 6], outline=(191, 97, 106), width=3)
        d.text((16, self.H - 24), "keys: " + " ".join(self.keys[-10:]), fill=(76, 86, 106))
        buf = io.BytesIO()
        im.save(buf, "JPEG", quality=70)
        return buf.getvalue()

    async def click(self, x: int, y: int, button: str) -> None:
        self.clicks.append((x, y))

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

    async def stop(self) -> None:
        return None
