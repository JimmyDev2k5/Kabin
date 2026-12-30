import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { GuideSession, type GuideFrame, type GuideStep } from './guideSession';

const first: GuideStep = {
  state: 'next',
  title: 'Choose New',
  detail: 'Press New',
  kind: 'click',
  expected: 'Name field appears',
  box: [42, 100, 260, 230],
};
const wait = (ms: number) => vi.advanceTimersByTimeAsync(ms);
function fixture() {
  const state = { front: true, revision: 1, png: 'initial', step: first };
  const panel = vi.fn(async (op: string, _?: Record<string, unknown>) => {
    if (op === 'guide.status') return { front: state.front, revision: state.revision };
    if (op === 'guide.frame') return { png: state.png };
    return true;
  });
  const api = {
    VisualGuideStep: vi.fn(async (): Promise<GuideStep> => state.step),
    CancelVisualGuide: vi.fn(async () => {}),
  };
  const onPhase = vi.fn();
  const frames: GuideFrame[] = [];
  const session = new GuideSession({
    source: { pid: 10, id: 20, name: 'Demo' },
    api,
    goal: 'Demo',
    panel,
    model: 'm',
    cli: 'c',
    locale: 'vi',
    onPhase,
    onFrame: (f) => frames.push(f),
  });
  return { session, state, panel, api, frames, onPhase };
}
describe('desktop Visual Guide', () => {
  beforeEach(() => {
    vi.useFakeTimers();
  });
  afterEach(() => {
    vi.clearAllTimers();
    vi.useRealTimers();
  });
  it('waits for the selected window, deduplicates unchanged images and never advances on retry', async () => {
    const { state, session, api, frames, panel } = fixture();
    state.front = false;
    await session.start();
    await wait(2000);
    expect(panel.mock.calls.some(([op]) => op === 'guide.frame')).toBe(false);
    state.front = true;
    await wait(1500);
    expect(frames[0].number).toBe(1);
    state.revision++;
    await wait(3200);
    expect(api.VisualGuideStep).toHaveBeenCalledTimes(1);
    state.revision++;
    state.png = 'wrong click';
    state.step = { ...first, state: 'retry' };
    await wait(1600);
    expect(frames[frames.length - 1]?.number).toBe(1);
    state.revision++;
    state.png = 'dialog';
    state.step = { ...first, kind: 'input' };
    await wait(1600);
    expect(frames[frames.length - 1]?.number).toBe(2);
    state.png = 'typing';
    for (let i = 0; i < 5; i++) {
      state.revision++;
      await wait(400);
    }
    expect(api.VisualGuideStep).toHaveBeenCalledTimes(3);
    state.step = { ...first, state: 'done' };
    await wait(1800);
    expect(frames[frames.length - 1]?.step.state).toBe('done');
    expect(panel).toHaveBeenCalledWith('guide.stop');
    expect(vi.getTimerCount()).toBe(0);
  });
  it('drops delayed responses on a focus change and cancels work on pause', async () => {
    const { state, session, api, frames, panel } = fixture();
    let resolve!: (v: GuideStep) => void;
    api.VisualGuideStep.mockImplementationOnce(
      () =>
        new Promise((r) => {
          resolve = r;
        }),
    );
    await session.start();
    await wait(1100);
    state.front = false;
    state.revision++;
    await wait(500);
    resolve(first);
    await wait(700);
    expect(api.CancelVisualGuide).toHaveBeenCalledOnce();
    expect(frames).toEqual([]);
    expect(panel.mock.calls.some(([op]) => op === 'guide.mark')).toBe(false);
    state.front = true;
    state.revision++;
    await wait(1700);
    expect(frames).toHaveLength(1);
    session.pause();
    state.revision++;
    state.png = 'different';
    await wait(5000);
    expect(frames).toHaveLength(1);
    expect(vi.getTimerCount()).toBe(0);
  });
  it('requires a current revision before showing a mark and stops on errors', async () => {
    const { state, session, api, frames, onPhase } = fixture();
    api.VisualGuideStep.mockImplementationOnce(async () => {
      state.revision++;
      return first;
    });
    await session.start();
    await wait(900);
    expect(frames).toHaveLength(0);
    api.VisualGuideStep.mockRejectedValueOnce(new Error('unavailable'));
    await wait(1800);
    expect(onPhase).toHaveBeenLastCalledWith('error', 'agent');
    expect(vi.getTimerCount()).toBe(0);
  });
  it('cancels a pending analysis and cannot re-show a mark after stop', async () => {
    const { session, api, frames } = fixture();
    let resolve!: (v: GuideStep) => void;
    api.VisualGuideStep.mockImplementationOnce(
      () =>
        new Promise((r) => {
          resolve = r;
        }),
    );
    await session.start();
    await wait(1000);
    session.stop();
    resolve(first);
    await wait(2000);
    expect(frames).toEqual([]);
    expect(api.CancelVisualGuide).toHaveBeenCalledOnce();
  });
});

it('does not request a screenshot when the selection cannot be bound', async () => {
  const { session, panel, api, onPhase } = fixture();
  panel.mockRejectedValueOnce(new Error('No window'));
  await session.start();
  expect(onPhase).toHaveBeenLastCalledWith('error', 'window');
  expect(api.VisualGuideStep).not.toHaveBeenCalled();
  expect(panel.mock.calls.map(([op]) => op)).toEqual(['guide.bind', 'guide.stop']);
});
