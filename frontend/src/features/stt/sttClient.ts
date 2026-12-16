import type { STTConfig } from '../../types/kabin';
import { createPCMWorkletURL } from './pcmWorklet';

export interface STTClientCallbacks {
  onState?: (state: 'listening' | 'finalizing' | 'idle') => void;
  onPartial?: (text: string) => void;
  onSegment?: (text: string) => void;
  onFinal?: (text: string) => void;
  onError?: (message: string) => void;
}

export class STTClient {
  private ws: WebSocket | null = null;
  private stream: MediaStream | null = null;
  private audioCtx: AudioContext | null = null;
  private workletNode: AudioWorkletNode | null = null;
  private sourceNode: MediaStreamAudioSourceNode | null = null;
  private activeSessionId = '';
  private disposed = false;

  async start(config: STTConfig, initialPrompt: string, callbacks: STTClientCallbacks): Promise<void> {
    this.stopResources();
    this.disposed = false;
    const sessionId = crypto.randomUUID();
    this.activeSessionId = sessionId;

    let stream: MediaStream;
    try {
      stream = await navigator.mediaDevices.getUserMedia({
        audio: {
          channelCount: 1,
          echoCancellation: true,
          noiseSuppression: true,
          autoGainControl: true,
        },
      });
    } catch (err) {
      const msg = err instanceof DOMException && err.name === 'NotAllowedError'
        ? 'Trình duyệt hoặc hệ điều hành đang chặn quyền micro.'
        : 'Không mở được micro trên máy này.';
      throw new Error(msg);
    }

    if (this.disposed || this.activeSessionId !== sessionId) {
      stream.getTracks().forEach((track) => track.stop());
      return;
    }
    this.stream = stream;

    const AudioCtx = window.AudioContext || (window as unknown as { webkitAudioContext: typeof AudioContext }).webkitAudioContext;
    const audioCtx = new AudioCtx({ sampleRate: 16000 });
    this.audioCtx = audioCtx;
    if (audioCtx.state === 'suspended') {
      await audioCtx.resume();
    }
    const workletUrl = createPCMWorkletURL();
    try {
      await audioCtx.audioWorklet.addModule(workletUrl);
    } finally {
      URL.revokeObjectURL(workletUrl);
    }

    if (this.disposed || this.activeSessionId !== sessionId) {
      this.stopResources();
      return;
    }

    const ws = new WebSocket(`${config.wsUrl}?token=${encodeURIComponent(config.token)}`);
    ws.binaryType = 'arraybuffer';
    this.ws = ws;

    await new Promise<void>((resolve, reject) => {
      const timer = setTimeout(() => reject(new Error('Hết thời gian kết nối dịch vụ Speech-to-Text.')), 5000);
      ws.onopen = () => {
        clearTimeout(timer);
        resolve();
      };
      ws.onerror = () => {
        clearTimeout(timer);
        reject(new Error('Không kết nối được tới dịch vụ Speech-to-Text.'));
      };
    });

    if (this.disposed || this.activeSessionId !== sessionId) {
      this.stopResources();
      return;
    }

    ws.onmessage = (event) => {
      if (this.disposed || typeof event.data !== 'string') return;
      let msg: { type?: string; sessionId?: string; state?: string; text?: string; message?: string };
      try {
        msg = JSON.parse(event.data);
      } catch {
        return;
      }
      if (msg.sessionId && msg.sessionId !== this.activeSessionId) return;
      switch (msg.type) {
        case 'state':
          if (msg.state === 'listening' || msg.state === 'finalizing' || msg.state === 'idle') {
            callbacks.onState?.(msg.state);
          }
          break;
        case 'partial':
          if (typeof msg.text === 'string') callbacks.onPartial?.(msg.text);
          break;
        case 'segment':
          if (typeof msg.text === 'string') callbacks.onSegment?.(msg.text);
          break;
        case 'final':
          callbacks.onFinal?.(typeof msg.text === 'string' ? msg.text : '');
          this.stopResources();
          break;
        case 'error':
          callbacks.onError?.(msg.message || 'Lỗi nhận diện giọng nói.');
          this.stopResources();
          break;
      }
    };

    ws.onclose = (event) => {
      if (!this.disposed && this.activeSessionId === sessionId) {
        this.activeSessionId = '';
        this.stopResources();
        if (event.code !== 1000) {
          callbacks.onError?.(event.reason ? `Kết nối STT đã đóng (${event.code}: ${event.reason}).` : `Kết nối STT đã đóng (${event.code}).`);
        } else {
          callbacks.onState?.('idle');
        }
      }
    };

    ws.send(JSON.stringify({ type: 'start', sessionId, initial_prompt: initialPrompt }));

    const source = audioCtx.createMediaStreamSource(stream);
    const worklet = new AudioWorkletNode(audioCtx, 'kabin-pcm-processor');
    this.sourceNode = source;
    this.workletNode = worklet;
    worklet.port.onmessage = (event) => {
      if (ws.readyState === WebSocket.OPEN && event.data instanceof ArrayBuffer) {
        ws.send(event.data);
      }
    };
    source.connect(worklet);
    worklet.connect(audioCtx.destination);
  }

  stop(): void {
    const sid = this.activeSessionId;
    if (this.stream) {
      this.stream.getTracks().forEach((track) => track.stop());
      this.stream = null;
    }
    if (this.workletNode) {
      this.workletNode.disconnect();
      this.workletNode = null;
    }
    if (this.sourceNode) {
      this.sourceNode.disconnect();
      this.sourceNode = null;
    }
    if (this.audioCtx) {
      void this.audioCtx.close().catch(() => {});
      this.audioCtx = null;
    }
    if (this.ws && this.ws.readyState === WebSocket.OPEN) {
      this.ws.send(JSON.stringify({ type: 'stop', sessionId: sid }));
    } else {
      this.stopResources();
    }
  }

  dispose(): void {
    this.disposed = true;
    this.activeSessionId = '';
    this.stopResources();
  }

  private stopResources(): void {
    if (this.stream) {
      this.stream.getTracks().forEach((track) => track.stop());
      this.stream = null;
    }
    if (this.workletNode) {
      this.workletNode.disconnect();
      this.workletNode = null;
    }
    if (this.sourceNode) {
      this.sourceNode.disconnect();
      this.sourceNode = null;
    }
    if (this.audioCtx) {
      void this.audioCtx.close().catch(() => {});
      this.audioCtx = null;
    }
    if (this.ws) {
      try {
        this.ws.close();
      } catch {
        // Ignore close errors.
      }
      this.ws = null;
    }
  }
}
