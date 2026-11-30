"""The live screen as a LiveKit video track: screenshots in, VP8 out. Input never comes this way."""

from __future__ import annotations

import asyncio
import contextlib
import io
from typing import TYPE_CHECKING, Any

from PIL import Image

if TYPE_CHECKING:
    from collections.abc import Awaitable, Callable


class Live:
    def __init__(self, shot: Callable[[], Awaitable[bytes]], lock: asyncio.Lock) -> None:
        self.shot = shot
        self.lock = lock
        self.room = None
        self.task: asyncio.Task | None = None

    async def publish(self, url: str, token: str, fps: int, max_w: int) -> dict:
        if self.room is not None:
            return {"publishing": True}
        from livekit import rtc

        w, h = self._size(await self.shot(), max_w)
        room = rtc.Room()
        await asyncio.wait_for(room.connect(url, token), 20)
        source = rtc.VideoSource(w, h, is_screencast=True)
        track = rtc.LocalVideoTrack.create_video_track("screen", source)
        opts = rtc.TrackPublishOptions(
            source=rtc.TrackSource.SOURCE_SCREENSHARE,
            video_codec=rtc.VideoCodec.VP8,
            video_encoding=rtc.VideoEncoding(max_framerate=fps, max_bitrate=2_500_000),
        )
        await room.local_participant.publish_track(track, opts)
        self.room = room
        self.task = asyncio.create_task(self._pump(rtc, source, w, h, fps, max_w))
        return {"publishing": True, "width": w, "height": h}

    @staticmethod
    def _size(data: bytes, max_w: int) -> tuple[int, int]:
        w, h = Image.open(io.BytesIO(data)).size
        if w > max_w:
            w, h = max_w, round(h * max_w / w)
        return w - w % 2, h - h % 2

    async def _pump(self, rtc: Any, source: Any, w: int, h: int, fps: int, max_w: int) -> None:
        period = 1 / max(fps, 1)
        loop = asyncio.get_running_loop()
        while True:
            start = loop.time()
            try:
                async with self.lock:
                    data = await self.shot()
                im = Image.open(io.BytesIO(data)).convert("RGBA")
                if im.size != (w, h):
                    im = im.resize((w, h))
                source.capture_frame(rtc.VideoFrame(w, h, rtc.VideoBufferType.RGBA, im.tobytes()))
            except asyncio.CancelledError:
                raise
            except Exception:  # noqa: BLE001, S110 - a missed frame is skipped, the next one follows
                pass
            await asyncio.sleep(max(0.0, period - (loop.time() - start)))

    async def stop(self) -> None:
        if self.task is not None:
            self.task.cancel()
            with contextlib.suppress(asyncio.CancelledError):
                await self.task
            self.task = None
        if self.room is not None:
            room, self.room = self.room, None
            await room.disconnect()
