from __future__ import annotations

import asyncio
import hmac
import json
import os
import sys
from concurrent.futures import ThreadPoolExecutor
from typing import Any
from urllib.parse import parse_qs, urlparse

import numpy as np
from websockets.asyncio.server import ServerConnection, serve

from stt_engine import MAX_UTTERANCE_SAMPLES, SAMPLE_RATE, STTEngine, VADDetector

PARTIAL_MIN_INTERVAL_SAMPLES = int(SAMPLE_RATE * 0.45)  # ~450 ms of new speech
ALLOWED_HOSTS = {"wails.localhost", "localhost", "127.0.0.1"}


def is_allowed_origin(origin: str | None) -> bool:
    if sys.platform == "darwin" and origin == "wails://wails":
        return True
    if not origin:
        return False
    try:
        parsed = urlparse(origin)
        return parsed.scheme in {"http", "https", "wails"} and parsed.hostname in ALLOWED_HOSTS
    except Exception:
        return False


def valid_token(provided: str, expected: str) -> bool:
    return bool(expected) and hmac.compare_digest(provided, expected)


class STTServer:
    """Single-session authenticated WebSocket server for streaming Vietnamese STT."""

    def __init__(self, engine: STTEngine, token: str, vad_factory: Any = VADDetector) -> None:
        self.engine = engine
        self.token = token
        self.vad_factory = vad_factory
        self._executor = ThreadPoolExecutor(max_workers=1, thread_name_prefix="kabin-stt")
        self._active_lock = asyncio.Lock()

    async def handle_connection(self, ws: ServerConnection) -> None:
        request = ws.request
        origin = request.headers.get("Origin") if request else None
        if not is_allowed_origin(origin):
            await ws.close(code=4003, reason="forbidden_origin")
            return

        query = parse_qs(urlparse(request.path).query) if request else {}
        token = (query.get("token") or [""])[0]
        if not valid_token(token, self.token):
            await ws.close(code=4001, reason="unauthorized")
            return

        if self._active_lock.locked():
            try:
                await asyncio.wait_for(self._active_lock.acquire(), timeout=0.5)
            except asyncio.TimeoutError:
                await ws.send(json.dumps({"type": "error", "code": "session_busy", "message": "Another STT session is active."}))
                await ws.close(code=4009, reason="session_busy")
                return
            try:
                await self._run_session(ws)
            finally:
                self._active_lock.release()
            return

        async with self._active_lock:
            await self._run_session(ws)

    async def _run_session(self, ws: ServerConnection) -> None:
        loop = asyncio.get_running_loop()
        vad = self.vad_factory()
        session_id = ""
        initial_prompt = ""
        audio_chunks: list[np.ndarray] = []
        total_samples = 0
        samples_since_partial = 0
        partial_task: asyncio.Task[None] | None = None
        started = False

        async def send_json(payload: dict[str, Any]) -> None:
            try:
                await ws.send(json.dumps(payload))
            except Exception:
                pass

        async def run_partial(snapshot: np.ndarray, sid: str, prompt: str) -> None:
            try:
                text = await loop.run_in_executor(self._executor, self.engine.transcribe, snapshot, 1, prompt)
                if text:
                    await send_json({"type": "partial", "sessionId": sid, "text": text})
            except asyncio.CancelledError:
                raise
            except Exception as exc:
                await send_json({"type": "error", "sessionId": sid, "code": "inference_error", "message": str(exc)})

        async def finalize(kind: str) -> bool:
            nonlocal audio_chunks, total_samples, samples_since_partial, partial_task
            if partial_task and not partial_task.done():
                partial_task.cancel()
                partial_task = None
            if not audio_chunks:
                if kind == "final":
                    await send_json({"type": "final", "sessionId": session_id, "text": ""})
                    await send_json({"type": "state", "sessionId": session_id, "state": "idle"})
                return True
            buf = np.concatenate(audio_chunks)
            audio_chunks = []
            total_samples = 0
            samples_since_partial = 0
            await send_json({"type": "state", "sessionId": session_id, "state": "finalizing"})
            try:
                text = await loop.run_in_executor(self._executor, self.engine.transcribe, buf, 4, initial_prompt)
            except Exception as exc:
                await send_json({"type": "error", "sessionId": session_id, "code": "inference_error", "message": str(exc)})
                await send_json({"type": "state", "sessionId": session_id, "state": "idle"})
                return False
            finally:
                del buf
            await send_json({"type": kind, "sessionId": session_id, "text": text})
            if kind == "segment":
                await send_json({"type": "state", "sessionId": session_id, "state": "listening"})
            else:
                await send_json({"type": "state", "sessionId": session_id, "state": "idle"})
            return True

        try:
            async for message in ws:
                if isinstance(message, str):
                    try:
                        data = json.loads(message)
                    except json.JSONDecodeError:
                        await send_json({"type": "error", "sessionId": session_id, "code": "invalid_json", "message": "Invalid JSON message."})
                        continue
                    msg_type = data.get("type")
                    if msg_type == "start":
                        if partial_task and not partial_task.done():
                            partial_task.cancel()
                            partial_task = None
                        session_id = str(data.get("sessionId") or "")
                        initial_prompt = str(data.get("initial_prompt") or "")
                        vad.reset()
                        audio_chunks = []
                        total_samples = 0
                        samples_since_partial = 0
                        started = True
                        await send_json({"type": "state", "sessionId": session_id, "state": "listening"})
                    elif msg_type == "stop" and started:
                        await finalize("final")
                        started = False
                    continue

                if not started:
                    continue

                chunks, _, speech_ended = vad.process_pcm16(message)
                for chunk in chunks:
                    audio_chunks.append(chunk)
                    total_samples += chunk.size
                    samples_since_partial += chunk.size

                if total_samples >= MAX_UTTERANCE_SAMPLES:
                    ok = await finalize("segment")
                    vad.reset()
                    if not ok:
                        started = False
                    continue

                if speech_ended and total_samples > 0:
                    await finalize("final")
                    vad.reset()
                    started = False
                    continue

                if (
                    self.engine.device == "cuda"
                    and vad.in_speech
                    and samples_since_partial >= PARTIAL_MIN_INTERVAL_SAMPLES
                    and (partial_task is None or partial_task.done())
                    and audio_chunks
                ):
                    samples_since_partial = 0
                    snapshot = np.concatenate(audio_chunks)
                    partial_task = asyncio.create_task(run_partial(snapshot, session_id, initial_prompt))
        finally:
            if partial_task and not partial_task.done():
                partial_task.cancel()
            audio_chunks.clear()
            vad.reset()

    def close(self) -> None:
        self._executor.shutdown(wait=False, cancel_futures=True)


async def main() -> None:
    token = os.environ.get("KABIN_STT_TOKEN", "")
    if not token:
        print(json.dumps({"status": "error", "message": "KABIN_STT_TOKEN is required"}), flush=True)
        sys.exit(2)

    engine = STTEngine()
    server_app = STTServer(engine=engine, token=token)
    async with serve(server_app.handle_connection, "127.0.0.1", 0) as ws_server:
        port = ws_server.sockets[0].getsockname()[1]
        print(json.dumps({"port": port, "status": "listening", "device": engine.device}), flush=True)
        try:
            await asyncio.Future()
        except asyncio.CancelledError:
            pass
    server_app.close()


if __name__ == "__main__":
    try:
        asyncio.run(main())
    except KeyboardInterrupt:
        pass
