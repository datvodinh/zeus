"""stdio JSON-RPC: one request per line in, one response per line out. The daemon owns this process."""

from __future__ import annotations

import asyncio
import base64
import io
import json
import sys
from typing import TYPE_CHECKING

from PIL import Image

from sandbox import __version__
from sandbox.backends import Backend, CuaBackend, FakeBackend, HostBackend
from sandbox.labels import focused_label, label_at
from sandbox.live import Live

if TYPE_CHECKING:
    from collections.abc import Awaitable, Callable


def to_jpeg(data: bytes, quality: int, max_w: int) -> tuple[bytes, int, int]:
    im = Image.open(io.BytesIO(data))
    w, h = im.size
    if im.format == "JPEG" and w <= max_w:
        return data, w, h
    im = im.convert("RGB")
    if w > max_w:
        im = im.resize((max_w, round(h * max_w / w)))
    buf = io.BytesIO()
    im.save(buf, "JPEG", quality=quality)
    return buf.getvalue(), w, h


# Calls that only read the screen and answer with what they read.
READS: dict[str, Callable[[Backend, dict], Awaitable[dict]]] = {
    "shell": lambda b, p: b.shell(p["cmd"]),
    "label_at": lambda b, p: label_at(b, int(p["x"]), int(p["y"])),
    "focused_label": lambda b, _: focused_label(b),
}


async def handle(b: Backend, live: Live, method: str, p: dict) -> dict:
    if method == "start":
        return await b.start()
    if method == "screenshot":
        jpg, w, h = to_jpeg(await b.screenshot(), int(p.get("quality", 70)), int(p.get("max_width", 1280)))
        return {"jpeg": base64.b64encode(jpg).decode(), "width": w, "height": h}
    if method == "click":
        await b.click(int(p["x"]), int(p["y"]), p.get("button", "left"))
    elif method == "type":
        await b.type(p["text"])
    elif method == "key":
        await b.key(p["keys"])
    elif method == "scroll":
        await b.scroll(int(p.get("x", 640)), int(p.get("y", 400)), int(p.get("dy", 3)))
    elif method == "move":
        await b.move(int(p["x"]), int(p["y"]))
    elif method == "drag":
        await b.drag(int(p["x"]), int(p["y"]), int(p["to_x"]), int(p["to_y"]), p.get("button", "left"))
    elif method == "paste":
        await b.paste(p["text"])
    elif method in READS:
        return await READS[method](b, p)
    elif method == "publish":
        return await live.publish(p["url"], p["token"], int(p.get("fps", 10)), int(p.get("max_width", 1280)))
    elif method == "unpublish":
        await live.stop()
    elif method == "stop":
        await live.stop()
        await b.stop()
    elif method == "version":
        return {"version": __version__}
    else:
        raise ValueError(f"unknown method {method}")
    return {}


async def serve(backend: Backend) -> None:
    loop = asyncio.get_running_loop()
    reader = asyncio.StreamReader()
    await loop.connect_read_pipe(lambda: asyncio.StreamReaderProtocol(reader), sys.stdin)
    lock = asyncio.Lock()
    live = Live(backend.screenshot, lock)
    while True:
        line = await reader.readline()
        if not line:
            break
        try:
            req = json.loads(line)
        except json.JSONDecodeError:
            continue
        async with lock:
            try:
                out = await handle(backend, live, req.get("method", ""), req.get("params") or {})
                res = {"id": req.get("id"), "result": out}
            except Exception as e:  # noqa: BLE001 - every failure goes back to the daemon as an error
                res = {"id": req.get("id"), "error": str(e)}
        sys.stdout.write(json.dumps(res) + "\n")
        sys.stdout.flush()
    await live.stop()
    await backend.stop()


def main() -> int:
    args = sys.argv[1:]
    kind = args[0] if args and not args[0].startswith("--") else "cua"
    name = args[args.index("--name") + 1] if "--name" in args[:-1] else None
    display = args[args.index("--display") + 1] if "--display" in args[:-1] else None
    backend: Backend
    if kind == "fake":
        backend = FakeBackend()
    elif kind == "host":
        backend = HostBackend(display=display)
    else:
        backend = CuaBackend(name=name)
    asyncio.run(serve(backend))
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
