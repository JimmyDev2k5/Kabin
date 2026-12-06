import { describe, expect, it } from 'vitest';
import { floorHeight, patrolPose, staircase } from './officeLayout';

describe('office patrol', () => {
  it('traverses both landings on the stair treads and keeps opposite directions in separate lanes', () => {
    const poses = Array.from({ length: 270 }, (_, frame) => patrolPose(frame / 10, 0));
    const up = poses.filter(({ action }) => action === 'Up');
    const down = poses.filter(({ action }) => action === 'Down');
    for (const [steps, origin, destination] of [[up, 1, 2], [down, 2, 1]] as const) {
      expect(steps[0].floor).toBe(origin);
      expect(steps[0].y).toBe(origin === 1 ? 0 : floorHeight);
      expect(steps.some(({ y }) => y > 0 && y < floorHeight)).toBe(true);
      const last = steps[steps.length - 1];
      expect(last.floor).toBe(destination);
      expect(last.y).toBe(destination === 1 ? 0 : floorHeight);
    }
    expect(up[0].x).toBeLessThan(staircase.x);
    expect(down[0].x).toBeGreaterThan(staircase.x);
    expect(up.every(({ y }, index) => index === 0 || y >= up[index - 1].y)).toBe(true);
    expect(down.every(({ y }, index) => index === 0 || y <= down[index - 1].y)).toBe(true);
  });

  it('preserves a continuous position when stepping onto the stairs and around the loop', () => {
    for (let index = 0; index < 4; index += 1) {
      let previous = patrolPose(0, index);
      for (let frame = 1; frame <= 900; frame += 1) {
        const next = patrolPose(frame / 30, index);
        expect(Math.hypot(next.x - previous.x, next.y - previous.y, next.z - previous.z)).toBeLessThan(0.12);
        previous = next;
      }
    }
  });
});
