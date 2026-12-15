import { describe, expect, it } from 'vitest';
import { welcomeCopy } from './Welcome';

describe('local session greetings', () => {
  it.each([
    [0, 'greetNight'], [4, 'greetNight'], [5, 'greetMorning'], [10, 'greetMorning'],
    [11, 'greetNoon'], [12, 'greetNoon'], [13, 'greetAfternoon'], [17, 'greetAfternoon'],
    [18, 'greetEvening'], [22, 'greetEvening'], [23, 'greetNight'],
  ] as const)('selects the greeting at %i:00', (hour, title) => {
    expect(welcomeCopy(new Date(2026, 11, 15, hour)).title).toBe(title);
  });

  it('adapts the question across day boundaries', () => {
    expect(welcomeCopy(new Date(2026, 11, 13, 23)).question).toBe('weekend');
    expect(welcomeCopy(new Date(2026, 11, 14, 8)).question).toBe('startWeek');
    expect(welcomeCopy(new Date(2026, 11, 14, 20)).question).toBe('finishDay');
    expect(welcomeCopy(new Date(2026, 11, 15, 9)).question).toBe('dayQuestion');
  });
});
