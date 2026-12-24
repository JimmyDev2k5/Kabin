import { afterEach, expect, it, vi } from 'vitest';
import { suggestions } from './screenRequests';

afterEach(() => {
  vi.useRealTimers();
});
it('stops waiting at 10 seconds and ignores late results', async () => {
  vi.useFakeTimers();
  const cancel = vi.fn(),
    done = vi.fn();
  let resolve!: (value: string[]) => void;
  suggestions(
    new Promise<string[]>((r) => {
      resolve = r;
    }),
    cancel,
    done,
  );
  vi.advanceTimersByTime(9999);
  expect(done).not.toHaveBeenCalled();
  vi.advanceTimersByTime(1);
  expect(done).toHaveBeenCalledWith([]);
  expect(cancel).toHaveBeenCalledOnce();
  resolve(['old']);
  await Promise.resolve();
  expect(done).toHaveBeenCalledOnce();
});
it('prioritizes submission and never replaces the answer', async () => {
  vi.useFakeTimers();
  const done = vi.fn(),
    cancel = vi.fn();
  const stop = suggestions(Promise.resolve(['late']), cancel, done);
  stop();
  stop();
  await vi.runAllTimersAsync();
  expect(cancel).toHaveBeenCalledOnce();
  expect(done).not.toHaveBeenCalled();
});
