export type Point = [number, number, number];
export type Floor = 1 | 2;
export type PatrolAction = 'Walk' | 'Rest' | 'Up' | 'Down';

export const floorHeight = 2.72;
export const staircase = {
  x: 5.86,
  width: 1.56,
  frontEdge: 2.4,
  depth: 0.31,
  steps: 12,
  lowerLanding: 2.93,
  upperLanding: -1.78,
};

const upLane = staircase.x - 0.31;
const downLane = staircase.x + 0.31;
const lowerDoor = staircase.lowerLanding;
const upperDoor = staircase.upperLanding;

const stops: { at: Point; floor: Floor; action?: PatrolAction }[] = [
  { at: [4.55, 0, lowerDoor], floor: 1 },
  { at: [upLane, 0, lowerDoor], floor: 1, action: 'Up' },
  { at: [upLane, floorHeight, upperDoor], floor: 2 },
  { at: [4.48, floorHeight, upperDoor], floor: 2 },
  { at: [1.16, floorHeight, upperDoor], floor: 2 },
  { at: [0.63, floorHeight, -0.78], floor: 2, action: 'Rest' },
  { at: [0.63, floorHeight, -0.78], floor: 2 },
  { at: [4.48, floorHeight, -0.78], floor: 2 },
  { at: [4.48, floorHeight, upperDoor], floor: 2 },
  { at: [downLane, floorHeight, upperDoor], floor: 2, action: 'Down' },
  { at: [downLane, 0, lowerDoor], floor: 1 },
  { at: [4.35, 0, lowerDoor], floor: 1 },
  { at: [2.41, 0, 3.11], floor: 1 },
  { at: [-2.82, 0, 3.11], floor: 1, action: 'Rest' },
  { at: [-2.82, 0, 3.11], floor: 1 },
  { at: [3.77, 0, 3.11], floor: 1 },
];

let endTime = 0;
let lastHeading = Math.PI / 2;
const legs = stops.map(({ at, floor, action = 'Walk' }, index) => {
  const to = stops[(index + 1) % stops.length].at;
  const dx = to[0] - at[0];
  const dz = to[2] - at[2];
  const duration = action === 'Rest' ? 2.25 : Math.hypot(dx, dz) / 1.16;
  const start = endTime;
  endTime += duration;
  if (action !== 'Rest') lastHeading = Math.atan2(dx, dz);
  return { at, to, floor, action, start, end: endTime, duration, heading: lastHeading };
});

const starts = [legs[0].start, legs[4].start + 1, legs[12].start + 1, legs[8].start];

function stepHeight(z: number) {
  const { frontEdge, depth, steps } = staircase;
  // Lift the feet just before each riser, then hold the height across the tread.
  const distance = (frontEdge - z) / depth + 0.5;
  const level = Math.floor(distance);
  const progress = Math.min(1, (distance - level) * 2);
  const height = level + progress * progress * (3 - 2 * progress);
  return floorHeight * Math.min(steps, Math.max(0, height)) / steps;
}

export function patrolPose(seconds: number, index: number) {
  const now = (seconds + starts[index % starts.length]) % endTime;
  const leg = legs.find(({ end }) => now < end) ?? legs[0];
  const progress = (now - leg.start) / leg.duration;
  const x = leg.at[0] + (leg.to[0] - leg.at[0]) * progress;
  const z = leg.at[2] + (leg.to[2] - leg.at[2]) * progress;
  const onStairs = leg.action === 'Up' || leg.action === 'Down';
  const y = onStairs ? stepHeight(z) : leg.at[1];
  const floor = onStairs ? (y >= floorHeight / 2 ? 2 : 1) : leg.floor;
  return { x, y, z, heading: leg.heading, action: leg.action, floor, onStairs };
}
