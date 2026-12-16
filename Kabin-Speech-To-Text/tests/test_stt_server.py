import asyncio
import json
import os
import sys

import numpy as np
import pytest
from websockets.asyncio.client import connect

sys.path.insert(0, os.path.dirname(os.path.dirname(__file__)))

from stt_engine import MAX_UTTERANCE_SAMPLES, SAMPLE_RATE, VAD_WINDOW_SAMPLES
from stt_server import STTServer


class FakeEngine:
    def __init__(self, device: str = "cuda") -> None:
        self.device = device
        self.calls: list[tuple[int, int, str]] = []

    def transcribe(self, audio: np.ndarray, beam_size: int = 4, initial_prompt: str = "") -> str:
        self.calls.append((audio.size, beam_size, initial_prompt))
        return "mở gemini"


class FakeVAD:
    def __init__(self, end_after_chunks: int | None = None) -> None:
        self.in_speech = False
        self.count = 0
        self.end_after_chunks = end_after_chunks

    def reset(self) -> None:
        self.in_speech = False
        self.count = 0

    def process_pcm16(self, pcm_bytes: bytes):
        samples = np.frombuffer(pcm_bytes, dtype=np.int16).astype(np.float32) / 32768.0
        self.in_speech = True
        self.count += 1
        ended = self.end_after_chunks is not None and self.count >= self.end_after_chunks
        if ended:
            self.in_speech = False
        return [samples], self.count == 1, ended


def test_rejects_invalid_token_and_origin() -> None:
    async def run() -> None:
        from websockets.asyncio.server import serve

        server = STTServer(FakeEngine(), token="secret-token", vad_factory=FakeVAD)
        async with serve(server.handle_connection, "127.0.0.1", 0) as ws_srv:
            port = ws_srv.sockets[0].getsockname()[1]

            async with connect(f"ws://127.0.0.1:{port}/stream?token=wrong", origin="http://localhost:5173") as ws:
                with pytest.raises(Exception):
                    await ws.recv()

            async with connect(f"ws://127.0.0.1:{port}/stream?token=secret-token", origin="https://evil.example") as ws:
                with pytest.raises(Exception):
                    await ws.recv()
        server.close()

    asyncio.run(run())


def test_single_session_lock_and_30s_segmentation() -> None:
    async def run() -> None:
        from websockets.asyncio.server import serve

        engine = FakeEngine(device="cuda")
        server = STTServer(engine, token="secret-token", vad_factory=FakeVAD)
        async with serve(server.handle_connection, "127.0.0.1", 0) as ws_srv:
            port = ws_srv.sockets[0].getsockname()[1]

            async with connect(f"ws://127.0.0.1:{port}/stream?token=secret-token", origin="http://wails.localhost") as ws1:
                await ws1.send(json.dumps({"type": "start", "sessionId": "s1", "initial_prompt": "Kabin, Gemini"}))
                assert json.loads(await ws1.recv())["state"] == "listening"

                async with connect(f"ws://127.0.0.1:{port}/stream?token=secret-token", origin="http://wails.localhost") as ws2:
                    err = json.loads(await ws2.recv())
                    assert err["code"] == "session_busy"

                big_pcm = np.zeros(MAX_UTTERANCE_SAMPLES, dtype=np.int16).tobytes()
                await ws1.send(big_pcm)
                events = [json.loads(await ws1.recv()), json.loads(await ws1.recv()), json.loads(await ws1.recv())]
                assert [e["type"] for e in events] == ["state", "segment", "state"]
                assert events[1]["text"] == "mở gemini"
                assert events[2]["state"] == "listening"

                small_pcm = np.zeros(VAD_WINDOW_SAMPLES, dtype=np.int16).tobytes()
                await ws1.send(small_pcm)
                await ws1.send(json.dumps({"type": "stop", "sessionId": "s1"}))
                final_events = [json.loads(await ws1.recv()), json.loads(await ws1.recv()), json.loads(await ws1.recv())]
                assert [e["type"] for e in final_events] == ["state", "final", "state"]
                assert final_events[1]["text"] == "mở gemini"
                assert final_events[2]["state"] == "idle"
        server.close()

    asyncio.run(run())


def test_finalize_error_emits_error_and_resets_started() -> None:
    class FailingEngine:
        device = "cuda"

        def transcribe(self, audio: np.ndarray, beam_size: int = 4, initial_prompt: str = "") -> str:
            raise RuntimeError("cublas64_12.dll missing")

    async def run() -> None:
        from websockets.asyncio.server import serve

        server = STTServer(FailingEngine(), token="secret-token", vad_factory=FakeVAD)
        async with serve(server.handle_connection, "127.0.0.1", 0) as ws_srv:
            port = ws_srv.sockets[0].getsockname()[1]
            async with connect(f"ws://127.0.0.1:{port}/stream?token=secret-token", origin="http://wails.localhost") as ws:
                await ws.send(json.dumps({"type": "start", "sessionId": "s1", "initial_prompt": "Kabin"}))
                assert json.loads(await ws.recv())["state"] == "listening"

                big_pcm = np.zeros(MAX_UTTERANCE_SAMPLES, dtype=np.int16).tobytes()
                await ws.send(big_pcm)
                ev1 = json.loads(await ws.recv())
                ev2 = json.loads(await ws.recv())
                ev3 = json.loads(await ws.recv())
                assert ev1["state"] == "finalizing"
                assert ev2["type"] == "error" and ev2["code"] == "inference_error"
                assert ev3["state"] == "idle"
                # Verify started was reset to False: sending stop now produces no final event.
                await ws.send(json.dumps({"type": "stop", "sessionId": "s1"}))
                with pytest.raises(asyncio.TimeoutError):
                    await asyncio.wait_for(ws.recv(), timeout=0.15)
        server.close()

    asyncio.run(run())


def test_partial_emission_and_error() -> None:
    class PartialEngine:
        device = "cuda"

        def __init__(self, fail: bool = False) -> None:
            self.fail = fail

        def transcribe(self, audio: np.ndarray, beam_size: int = 4, initial_prompt: str = "") -> str:
            if self.fail:
                raise RuntimeError("partial boom")
            return "đang nói"

    async def run() -> None:
        from websockets.asyncio.server import serve
        from stt_server import PARTIAL_MIN_INTERVAL_SAMPLES

        srv_ok = STTServer(PartialEngine(fail=False), token="secret-token", vad_factory=FakeVAD)
        async with serve(srv_ok.handle_connection, "127.0.0.1", 0) as ws_srv:
            port = ws_srv.sockets[0].getsockname()[1]
            async with connect(f"ws://127.0.0.1:{port}/stream?token=secret-token", origin="http://wails.localhost") as ws:
                await ws.send(json.dumps({"type": "start", "sessionId": "s1", "initial_prompt": "Kabin"}))
                assert json.loads(await ws.recv())["state"] == "listening"
                await ws.send(np.zeros(PARTIAL_MIN_INTERVAL_SAMPLES, dtype=np.int16).tobytes())
                ev = json.loads(await ws.recv())
                assert ev == {"type": "partial", "sessionId": "s1", "text": "đang nói"}
        srv_ok.close()

        srv_err = STTServer(PartialEngine(fail=True), token="secret-token", vad_factory=FakeVAD)
        async with serve(srv_err.handle_connection, "127.0.0.1", 0) as ws_srv:
            port = ws_srv.sockets[0].getsockname()[1]
            async with connect(f"ws://127.0.0.1:{port}/stream?token=secret-token", origin="http://wails.localhost") as ws:
                await ws.send(json.dumps({"type": "start", "sessionId": "s1", "initial_prompt": "Kabin"}))
                assert json.loads(await ws.recv())["state"] == "listening"
                await ws.send(np.zeros(PARTIAL_MIN_INTERVAL_SAMPLES, dtype=np.int16).tobytes())
                ev = json.loads(await ws.recv())
                assert ev["type"] == "error" and ev["code"] == "inference_error" and "partial boom" in ev["message"]
        srv_err.close()

    asyncio.run(run())


def test_stt_engine_falls_back_to_cpu_when_cuda_priming_fails(monkeypatch: pytest.MonkeyPatch) -> None:
    import faster_whisper
    import stt_engine

    calls: list[tuple[str, str]] = []

    class FakeModel:
        def __init__(self, model_dir: str, device: str, compute_type: str) -> None:
            calls.append((device, compute_type))
            self.device = device

        def transcribe(self, *args, **kwargs):
            if self.device == "cuda":
                def failing_gen():
                    raise RuntimeError("cublas64_12.dll missing")
                    yield  # pragma: no cover
                return failing_gen(), None
            return [], None

    monkeypatch.setattr(faster_whisper, "WhisperModel", FakeModel)
    eng = stt_engine.STTEngine(model_dir="fake-dir")
    assert eng.device == "cpu"
    assert eng.compute_type == "int8"
    assert calls == [("cuda", "int8_float16"), ("cpu", "int8")]


def test_macos_wails_origin(monkeypatch: pytest.MonkeyPatch) -> None:
    from stt_server import is_allowed_origin

    monkeypatch.setattr(sys, "platform", "darwin")
    assert is_allowed_origin("wails://wails")
    assert not is_allowed_origin("https://wails")
    assert not is_allowed_origin("wails://wails.example.com")
    assert not is_allowed_origin("null")
    monkeypatch.setattr(sys, "platform", "win32")
    assert not is_allowed_origin("wails://wails")
