from __future__ import annotations

import os
import sys
from collections import deque
from dataclasses import dataclass
from pathlib import Path
from typing import Any

import numpy as np
import torch

_DLL_HANDLES: list[Any] = []


def register_cuda_dll_dirs() -> None:
    """Register pip-installed NVIDIA CUDA/cuDNN bin directories on Windows."""
    if os.name != "nt":
        return
    nvidia_root = Path(sys.prefix) / "Lib" / "site-packages" / "nvidia"
    if not nvidia_root.is_dir():
        return
    current_path = os.environ.get("PATH", "")
    path_parts = current_path.split(os.pathsep) if current_path else []
    added: list[str] = []
    for bin_dir in nvidia_root.glob("*/bin"):
        if not bin_dir.is_dir():
            continue
        dir_str = str(bin_dir)
        if hasattr(os, "add_dll_directory"):
            try:
                _DLL_HANDLES.append(os.add_dll_directory(dir_str))
            except OSError:
                pass
        if dir_str not in path_parts:
            added.append(dir_str)
    if added:
        os.environ["PATH"] = os.pathsep.join(added + path_parts)


register_cuda_dll_dirs()

SAMPLE_RATE = 16000
VAD_WINDOW_SAMPLES = 512  # 32 ms at 16 kHz (required by silero-vad v5)
VAD_THRESHOLD = 0.5
SILENCE_END_MS = 1100
PRE_ROLL_MS = 320
MAX_UTTERANCE_SEC = 30
MAX_UTTERANCE_SAMPLES = SAMPLE_RATE * MAX_UTTERANCE_SEC
MAX_INITIAL_PROMPT_CHARS = 200


def default_model_dir() -> str:
    local_app_data = os.environ.get("LOCALAPPDATA") or os.path.expanduser("~")
    if sys.platform == "darwin":
        local_app_data = os.path.expanduser("~/Library/Application Support")
    root = os.path.join(local_app_data, "Kabin", "stt-models")
    medium_dir = os.path.join(root, "PhoWhisper-medium-ct2")
    if os.path.isfile(os.path.join(medium_dir, "model.bin")):
        return medium_dir
    return os.path.join(root, "PhoWhisper-small-ct2")


class VADDetector:
    """Buffers arbitrary int16 PCM chunks into 512-sample float32 frames for Silero VAD."""

    def __init__(self, model: Any = None, threshold: float = VAD_THRESHOLD, silence_end_ms: int = SILENCE_END_MS) -> None:
        if model is None:
            from silero_vad import load_silero_vad

            model = load_silero_vad(onnx=True)
        self._model = model
        self._threshold = threshold
        self._silence_frames_needed = max(1, round(silence_end_ms / 32))
        self._pending = np.zeros(0, dtype=np.float32)
        self._pre_roll: deque[np.ndarray] = deque(maxlen=max(1, round(PRE_ROLL_MS / 32)))
        self.in_speech = False
        self._silence_frames = 0

    def reset(self) -> None:
        self._pending = np.zeros(0, dtype=np.float32)
        self._pre_roll.clear()
        self.in_speech = False
        self._silence_frames = 0
        if hasattr(self._model, "reset_states"):
            self._model.reset_states()

    def process_pcm16(self, pcm_bytes: bytes) -> tuple[list[np.ndarray], bool, bool]:
        """Process raw 16 kHz mono int16 PCM bytes.

        Returns (speech_chunks_to_append, speech_started, speech_ended).
        """
        if not pcm_bytes:
            return [], False, False
        samples = np.frombuffer(pcm_bytes, dtype=np.int16).astype(np.float32) / 32768.0
        if self._pending.size > 0:
            samples = np.concatenate((self._pending, samples))

        out_chunks: list[np.ndarray] = []
        started = False
        ended = False
        offset = 0

        while offset + VAD_WINDOW_SAMPLES <= samples.size:
            frame = samples[offset : offset + VAD_WINDOW_SAMPLES]
            offset += VAD_WINDOW_SAMPLES
            prob = float(self._model(torch.from_numpy(frame), SAMPLE_RATE))
            if prob >= self._threshold:
                self._silence_frames = 0
                if not self.in_speech:
                    self.in_speech = True
                    started = True
                    if self._pre_roll:
                        out_chunks.extend(self._pre_roll)
                        self._pre_roll.clear()
                out_chunks.append(frame)
            else:
                if self.in_speech:
                    out_chunks.append(frame)
                    self._silence_frames += 1
                    if self._silence_frames >= self._silence_frames_needed:
                        self.in_speech = False
                        self._silence_frames = 0
                        ended = True
                else:
                    self._pre_roll.append(frame)

        self._pending = samples[offset:].copy()
        return out_chunks, started, ended


class STTEngine:
    """Wraps faster-whisper PhoWhisper CTranslate2 model with CUDA -> CPU fallback."""

    def __init__(self, model_dir: str | None = None) -> None:
        self.model_dir = model_dir or default_model_dir()
        self.device = "cpu"
        self.compute_type = "int8"
        self._model = self._load_model()

    def _load_model(self) -> Any:
        from faster_whisper import WhisperModel

        try:
            model = WhisperModel(self.model_dir, device="cuda", compute_type="int8_float16")
            # Prime both encoder and decoder by consuming the lazy generator so missing CUDA DLLs fail here.
            segments, _ = model.transcribe(
                np.zeros(SAMPLE_RATE // 2, dtype=np.float32),
                language="vi",
                task="transcribe",
                beam_size=1,
                vad_filter=False,
                condition_on_previous_text=False,
            )
            list(segments)
            self.device = "cuda"
            self.compute_type = "int8_float16"
            return model
        except Exception:
            model = WhisperModel(self.model_dir, device="cpu", compute_type="int8")
            self.device = "cpu"
            self.compute_type = "int8"
            return model

    def transcribe(self, audio: np.ndarray, beam_size: int = 4, initial_prompt: str = "") -> str:
        if audio.size == 0:
            return ""
        prompt = (initial_prompt or "").strip()[:MAX_INITIAL_PROMPT_CHARS] or None
        segments, _ = self._model.transcribe(
            audio,
            language="vi",
            task="transcribe",
            beam_size=beam_size,
            temperature=0.0,
            vad_filter=False,
            condition_on_previous_text=False,
            repetition_penalty=1.05,
            no_speech_threshold=0.6,
            initial_prompt=prompt,
        )
        return " ".join(seg.text.strip() for seg in segments if seg.text and seg.text.strip()).strip()
