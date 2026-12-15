const WORKLET_PROCESSOR_SOURCE = `
class KabinPCMProcessor extends AudioWorkletProcessor {
  constructor() {
    super();
    this._buffer = [];
    this._chunkSize = 512;
    this._phase = 0;
  }

  process(inputs) {
    const input = inputs[0];
    if (!input || !input[0] || input[0].length === 0) return true;
    const channel = input[0];
    const ratio = sampleRate / 16000;
    if (Math.abs(ratio - 1) < 0.01) {
      for (let i = 0; i < channel.length; i++) {
        this._buffer.push(channel[i]);
      }
    } else {
      let pos = this._phase;
      while (pos < channel.length - 1) {
        const idx = Math.floor(pos);
        const frac = pos - idx;
        const a = channel[idx];
        const b = channel[idx + 1];
        this._buffer.push(a + (b - a) * frac);
        pos += ratio;
      }
      this._phase = pos - channel.length;
      if (this._phase < 0) this._phase = 0;
    }
    while (this._buffer.length >= this._chunkSize) {
      const slice = this._buffer.splice(0, this._chunkSize);
      const pcm = new Int16Array(slice.length);
      for (let i = 0; i < slice.length; i++) {
        const s = Math.max(-1, Math.min(1, slice[i]));
        pcm[i] = s < 0 ? s * 0x8000 : s * 0x7fff;
      }
      this.port.postMessage(pcm.buffer, [pcm.buffer]);
    }
    return true;
  }
}
registerProcessor('kabin-pcm-processor', KabinPCMProcessor);
`;

export function createPCMWorkletURL(): string {
  const blob = new Blob([WORKLET_PROCESSOR_SOURCE], { type: 'application/javascript' });
  return URL.createObjectURL(blob);
}
