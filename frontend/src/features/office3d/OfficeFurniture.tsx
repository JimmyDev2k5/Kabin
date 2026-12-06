import { RoundedBox } from '@react-three/drei';
import type { ThreeElements } from '@react-three/fiber';
import { floorHeight, staircase, type Floor, type Point } from './officeLayout';

interface SolidProps {
  size: Point;
  position: Point;
  color: string;
  radius?: number;
  rotation?: ThreeElements['mesh']['rotation'];
}

export function Solid({ size, position, color, radius, rotation }: SolidProps) {
  if (radius) {
    return (
      <RoundedBox args={size} position={position} rotation={rotation} radius={radius} smoothness={2} castShadow receiveShadow>
        <meshStandardMaterial color={color} roughness={0.78} />
      </RoundedBox>
    );
  }
  return (
    <mesh position={position} rotation={rotation} castShadow receiveShadow>
      <boxGeometry args={size} />
      <meshStandardMaterial color={color} roughness={0.78} />
    </mesh>
  );
}

export const desks: { position: Point; accent: string }[] = [
  { position: [1.4, 0, 1.98], accent: '#facd94' },
  { position: [-2.05, 0, 1.98], accent: '#a7e2d1' },
  { position: [1.4, 0, -0.77], accent: '#a5c9fa' },
  { position: [-2.05, 0, -0.77], accent: '#ead0fb' },
];

const colors = {
  frame: '#1c403b',
  oak: '#d9aa77',
  oakLight: '#e8caa4',
  wall: '#e7eee2',
  floor: '#ded9c8',
  lightFloor: '#e5ddca',
  teal: '#3a776d',
};

const plankColors = ['#ead5b7', '#e7cfae', '#eedbc0', '#e3c9a8'];
const plantColors = ['#557a4a', '#85a65d', '#3f825d', '#a9bc76'];

function Plant({ position, scale = 1, container = '#d79c7c' }: { position: Point; scale?: number; container?: string }) {
  return (
    <group position={position} scale={scale}>
      <mesh position={[0, 0.17, 0]} castShadow receiveShadow>
        <cylinderGeometry args={[0.26, 0.19, 0.34, 18]} />
        <meshStandardMaterial color={container} />
      </mesh>
      <mesh position={[0, 0.341, 0]} rotation={[-Math.PI / 2, 0, 0]}>
        <circleGeometry args={[0.235, 18]} />
        <meshStandardMaterial color="#493d30" />
      </mesh>
      {plantColors.map((color, index) => {
        const angle = index * 1.65;
        return (
          <group key={color} rotation={[0, angle, 0]}>
            <mesh position={[0.115, 0.61, 0]} rotation={[0, 0, -0.32]} castShadow>
              <cylinderGeometry args={[0.017, 0.022, 0.62, 5]} />
              <meshStandardMaterial color="#426249" />
            </mesh>
            <mesh position={[0.23, 0.85 + (index % 2) * 0.17, 0]} rotation={[0, 0, -0.64]} scale={[0.145, 0.38, 0.047]} castShadow>
              <sphereGeometry args={[1, 10, 8]} />
              <meshStandardMaterial color={color} roughness={0.84} />
            </mesh>
          </group>
        );
      })}
    </group>
  );
}

function BackWall() {
  return (
    <group position={[0, 0, -3.47]}>
      <Solid size={[9.9, 0.64, 0.18]} position={[0, 0.32, 0]} color={colors.wall} />
      <Solid size={[9.9, 0.1, 0.23]} position={[0, 0.09, 0]} color={colors.teal} />
      <Solid size={[9.93, 0.14, 0.22]} position={[0, 2.45, 0]} color={colors.frame} radius={0.045} />
      <Solid size={[9.9, 0.08, 0.22]} position={[0, 0.69, 0]} color={colors.frame} />
      {[-4.87, -3.19, -1.59, 0, 1.59, 3.19, 4.87].map((x) => (
        <Solid key={x} size={[0.105, 1.76, 0.16]} position={[x, 1.56, 0]} color={colors.frame} />
      ))}
      <mesh position={[0, 1.55, -0.035]}>
        <planeGeometry args={[9.74, 1.7]} />
        <meshBasicMaterial color="#9bd0cc" transparent opacity={0.27} depthWrite={false} />
      </mesh>
      <Solid size={[9.8, 0.035, 0.07]} position={[0, 1.76, 0.055]} color="#bddbd1" />
      <Solid size={[9.8, 0.025, 0.06]} position={[0, 1.83, 0.055]} color="#cce3d8" />
    </group>
  );
}

function SideWall() {
  return (
    <group position={[-4.9, 0, -1.72]}>
      <Solid size={[0.2, 2.48, 3.52]} position={[0, 1.23, 0]} color={colors.wall} />
      <Solid size={[0.23, 0.1, 3.53]} position={[0.01, 0.08, 0]} color={colors.teal} />
      <Solid size={[0.22, 0.12, 3.57]} position={[0, 2.47, 0]} color={colors.frame} radius={0.04} />
      <Solid size={[0.075, 1.07, 1.81]} position={[0.14, 1.65, 0.13]} color="#416e66" radius={0.036} />
      <Solid size={[0.07, 0.93, 1.67]} position={[0.185, 1.65, 0.13]} color="#f4f0d9" radius={0.025} />
      {[[-0.37, '#e5ae78'], [0.18, '#7caa9b'], [0.56, '#adc08d']].map(([z, color]) => (
        <Solid key={z} size={[0.02, 0.3, 0.25]} position={[0.229, 1.78, Number(z)]} color={String(color)} radius={0.009} />
      ))}
      <Solid size={[0.026, 0.035, 1.15]} position={[0.232, 1.46, 0.13]} color="#b7c6aa" />
      <Solid size={[0.026, 0.028, 0.82]} position={[0.232, 1.36, 0.31]} color="#c5ceba" />
    </group>
  );
}

function Storage() {
  return (
    <group position={[-2.36, 0, -2.87]}>
      <Solid size={[3.08, 0.7, 0.63]} position={[0, 0.39, 0]} color={colors.teal} radius={0.07} />
      <Solid size={[3.22, 0.095, 0.72]} position={[0, 0.78, 0]} color={colors.oakLight} radius={0.048} />
      {[-1, 0, 1].map((x) => (
        <group key={x} position={[x, 0, 0.33]}>
          <Solid size={[0.93, 0.54, 0.055]} position={[0, 0.4, 0]} color="#497c6e" radius={0.035} />
          <Solid size={[0.19, 0.044, 0.043]} position={[0, 0.52, 0.047]} color="#e7c193" radius={0.018} />
        </group>
      ))}
      <Plant position={[-1.14, 0.83, 0.005]} scale={0.53} container="#f2d7a9" />
      {['#71988a', '#c48261', '#d9b66e', '#a1b786'].map((color, index) => (
        <Solid key={color} size={[0.095, 0.35 + index * 0.045, 0.29]}
          position={[-0.31 + 0.105 * index, 0.99 + index * 0.023, -0.04]} color={color} radius={0.012} />
      ))}
      <Solid size={[0.68, 0.16, 0.43]} position={[0.91, 0.92, 0]} color="#e8d8b7" radius={0.025} />
      <Solid size={[0.69, 0.044, 0.44]} position={[0.91, 1.01, 0]} color="#faf4de" radius={0.018} />
    </group>
  );
}

function Lounge() {
  return (
    <group position={[2.93, 0, -2.35]}>
      <Solid size={[2.9, 0.025, 1.88]} position={[0.32, 0.021, 0.43]} color="#ab9374" radius={0.012} />
      <Solid size={[2.79, 0.022, 1.77]} position={[0.32, 0.037, 0.43]} color="#d3ba95" radius={0.01} />
      <Solid size={[2.34, 0.27, 0.86]} position={[0, 0.28, 0]} color="#aa6150" radius={0.12} />
      <Solid size={[2.32, 0.62, 0.22]} position={[0, 0.63, -0.33]} color="#bb745d" radius={0.1} />
      {[-1.08, 1.08].map((x) => (
        <Solid key={x} size={[0.24, 0.34, 0.78]} position={[x, 0.48, 0.07]} color="#ba775f" radius={0.1} />
      ))}
      {[-0.48, 0.48].map((x) => (
        <Solid key={x} size={[0.91, 0.16, 0.68]} position={[x, 0.48, 0.08]} color="#d38d6e" radius={0.073} />
      ))}
      <Solid size={[0.39, 0.35, 0.15]} position={[-0.74, 0.7, -0.19]} rotation={[0.26, 0, -0.25]} color="#e7bd83" radius={0.072} />
      <Solid size={[0.35, 0.35, 0.15]} position={[0.65, 0.7, -0.17]} rotation={[0.22, 0, 0.11]} color="#678c7a" radius={0.072} />
      <Solid size={[0.9, 0.09, 0.58]} position={[0.34, 0.37, 1.07]} color={colors.oak} radius={0.043} />
      <Solid size={[0.58, 0.31, 0.39]} position={[0.34, 0.18, 1.07]} color={colors.frame} radius={0.048} />
      <Solid size={[0.26, 0.037, 0.17]} position={[0.59, 0.438, 1.13]} rotation={[0, 0.26, 0]} color="#e4e4ce" radius={0.013} />
      <Plant position={[1.42, 0, -0.2]} scale={0.95} container="#e6d6ad" />
    </group>
  );
}

export function OfficeStairs() {
  const { x, width, frontEdge, depth, steps, lowerLanding, upperLanding } = staircase;
  const rise = floorHeight / steps;
  const backEdge = frontEdge - depth * steps;
  const slope = Math.atan2(floorHeight, frontEdge - backEdge);
  const railLength = Math.hypot(floorHeight, frontEdge - backEdge);
  const railX = [x - width / 2 + 0.07, x + width / 2 - 0.07];
  return (
    <group>
      {Array.from({ length: steps }, (_, i) => {
        const y = (i + 1) * rise;
        const z = frontEdge - (i + 0.5) * depth;
        return <group key={i}>
          <Solid size={[width, rise + 0.045, depth + 0.022]} position={[x, y - (rise + 0.045) / 2, z]} color={colors.oak} />
          <Solid size={[width + 0.045, 0.056, 0.052]} position={[x, y - 0.028, z + depth / 2]} color={colors.oakLight} />
        </group>;
      })}
      {railX.map((rail) => (
        <group key={rail}>
          <Solid size={[0.09, 0.15, railLength]} position={[rail, floorHeight / 2 - 0.16, (frontEdge + backEdge) / 2]}
            rotation={[slope, 0, 0]} color={colors.frame} />
          <Solid size={[0.085, 0.095, railLength]} position={[rail, floorHeight / 2 + 0.62, (frontEdge + backEdge) / 2]}
            rotation={[slope, 0, 0]} color={colors.teal} radius={0.037} />
          {[0, 3, 7, 11].map((i) => (
            <Solid key={i} size={[0.051, 0.64, 0.051]} position={[rail, (i + 1) * rise + 0.28, frontEdge - (i + 0.5) * depth]}
              color={colors.teal} />
          ))}
        </group>
      ))}
      <Solid size={[1.94, 0.19, 1.04]} position={[5.7, -0.095, lowerLanding]} color={colors.frame} radius={0.04} />
      <Solid size={[1.89, 0.055, 1.04]} position={[5.7, -0.0275, lowerLanding]} color={colors.oakLight} />
      <Solid size={[1.94, 0.22, 0.95]} position={[5.7, floorHeight - 0.11, upperLanding]} color={colors.frame} radius={0.042} />
      <Solid size={[1.89, 0.055, 0.95]} position={[5.7, floorHeight - 0.0275, upperLanding]} color={colors.oakLight} />
      <Solid size={[0.13, floorHeight, 0.13]} position={[6.51, floorHeight / 2 - 0.12, upperLanding - 0.37]} color={colors.frame} />
    </group>
  );
}

export function OfficeRoom({ floor }: { floor: Floor }) {
  return (
    <group>
      <Solid size={[10.18, 0.37, 7.28]} position={[0, -0.26, 0]} color={colors.frame} radius={0.16} />
      <Solid size={[9.99, 0.12, 7.09]} position={[0, -0.065, 0]} color={colors.floor} radius={0.055} />
      {floor === 1 && Array.from({ length: 18 }, (_, row) => (
        <group key={row} position={[0, 0, 3.28 - row * 0.388]}>
          {Array.from({ length: 5 }, (_, col) => (
            <Solid key={col} size={[1.966, 0.016, 0.373]} position={[-3.946 + col * 1.972, 0.003, 0]}
              color={plankColors[(row * 3 + col) % plankColors.length]} />
          ))}
        </group>
      ))}
      <BackWall />
      <SideWall />
      {floor === 1 ? <>
        <Storage />
        <Lounge />
        <Solid size={[1.54, 0.035, 1.6]} position={[3.82, 0.018, 1.55]} color="#a5c5bc" radius={0.012} />
        <Solid size={[0.58, 0.73, 1.45]} position={[4.35, 0.37, 1.35]} color="#588577" radius={0.055} />
        <Solid size={[0.68, 0.11, 1.58]} position={[4.31, 0.78, 1.35]} color={colors.oakLight} radius={0.038} />
        <Solid size={[0.34, 0.26, 0.08]} position={[4.13, 0.96, 1.22]} color={colors.frame} radius={0.026} />
        <Solid size={[0.46, 0.074, 0.43]} position={[4.13, 0.85, 1.28]} color="#87a698" radius={0.02} />
      </> : <UpperFloor />}
      <Plant position={[-4.23, 0, 2.63]} scale={1.02} />
      <Plant position={floor === 1 ? [3.75, 0, 2.17] : [4.32, 0, 2.93]} scale={0.65} container="#d1d6ae" />
      <Solid size={[1.3, 0.02, 0.58]} position={[3.73, 0.019, 2.91]} color={colors.lightFloor} radius={0.009} />
      <Solid size={[9.98, 0.05, 0.085]} position={[0, 0, 3.52]} color={colors.oakLight} />
      <Solid size={[0.082, 0.05, 7]} position={[4.95, 0, 0]} color={colors.oakLight} />
      <Plant position={[-4.19, 0, -0.83]} scale={0.54} container="#c5c5a2" />
    </group>
  );
}

function UpperFloor() {
  return (
    <group>
      <Solid size={[9.78, 0.03, 6.8]} position={[0, 0.006, 0]} color="#d1dbd7" />
      <Solid size={[4.35, 0.046, 3.48]} position={[-2.49, 0.031, -1.27]} color="#afc7c2" radius={0.02} />
      <Solid size={[4.25, 0.046, 3.0]} position={[2.36, 0.031, -1.48]} color="#c5bcda" radius={0.02} />
      <Solid size={[4.18, 0.046, 1.95]} position={[2.43, 0.031, 1.93]} color="#b7c7da" radius={0.02} />
      <Solid size={[0.12, 1.25, 2.26]} position={[-0.26, 0.65, -2.04]} color="#72948a" />
      <Solid size={[3.25, 0.85, 0.12]} position={[2.91, 0.45, 0.35]} color="#8095ad" />
      <Solid size={[3.05, 0.14, 1.28]} position={[-2.58, 0.78, -1.35]} color={colors.oakLight} radius={0.065} />
      <Solid size={[0.71, 0.71, 0.55]} position={[-2.58, 0.36, -1.35]} color={colors.frame} radius={0.08} />
      {[-3.52, -2.55, -1.58].flatMap((x) => [-2.29, -0.42].map((z) => (
        <group key={`${x}/${z}`} position={[x, 0, z]}>
          <Solid size={[0.57, 0.12, 0.54]} position={[0, 0.42, 0]} color="#597a72" radius={0.055} />
          <Solid size={[0.47, 0.49, 0.13]} position={[0, 0.64, z < -1 ? -0.2 : 0.2]} color="#668d83" radius={0.047} />
          <Solid size={[0.12, 0.37, 0.12]} position={[0, 0.21, 0]} color="#3b625a" />
        </group>
      )))}
      <Solid size={[0.6, 0.055, 0.41]} position={[-2.41, 0.884, -1.32]} color="#405e5a" radius={0.018} />
      {[0.72, 1.78, 2.84, 3.9].map((x, i) => (
        <group key={x} position={[x, 0, -2.48]}>
          <Solid size={[0.95, 0.57, 0.16]} position={[0, 1.37, 0]} color="#423d5a" radius={0.055} />
          <Solid size={[0.78, 0.39, 0.026]} position={[0, 1.37, 0.09]} color={i % 2 ? '#9fa0dc' : '#92c3cf'} radius={0.012} />
          <Solid size={[0.93, 0.81, 0.53]} position={[0, 0.42, 0.051]} color="#716883" radius={0.045} />
        </group>
      ))}
      {[1.02, 2.38, 3.75].map((x) => (
        <group key={x} position={[x, 0, 2.5]}>
          <Solid size={[1.15, 0.72, 0.72]} position={[0, 0.38, 0]} color="#5d7b91" radius={0.045} />
          <Solid size={[1.2, 0.12, 0.77]} position={[0, 0.78, 0]} color="#e6ede5" radius={0.03} />
          <Solid size={[0.63, 0.29, 0.27]} position={[0, 0.99, 0.02]} color="#809eaa" radius={0.053} />
          <Solid size={[0.18, 0.05, 0.025]} position={[0.135, 1.01, 0.16]} color="#b5ead1" />
        </group>
      ))}
      <Plant position={[-4.28, 0, -2.71]} scale={0.79} />
    </group>
  );
}
