import { useEffect, useRef, useState } from 'react';
import { useFrame } from '@react-three/fiber';
import type { Group, Mesh } from 'three';
import type { AgentStatus, TelemetryAgentState } from '../../types/kabin';
import { OfficeBadge } from './OfficeBadge';
import { Solid } from './OfficeFurniture';
import { patrolPose, type Floor, type Point } from './officeLayout';

const statusLights: Record<AgentStatus, string> = {
  Idle: '#9dbdaf',
  Thinking: '#8bd4ff',
  Coding: '#85f4c8',
  WaitingPermission: '#ffcc7d',
  Done: '#c9f0a4',
  Error: '#ff927f',
};

function Lamp({ color, position, size }: { color: string; position: Point; size: Point }) {
  return (
    <mesh position={position}>
      <boxGeometry args={size} />
      <meshStandardMaterial color={color} emissive={color} emissiveIntensity={0.42} />
    </mesh>
  );
}

function Monitor({ color, occupied }: { color: string; occupied: boolean }) {
  return (
    <group position={[-0.29, 0.84, -0.21]} rotation={[0, 0.17, 0]}>
      <Solid size={[0.49, 0.045, 0.33]} position={[0, 0.015, 0.05]} color="#2e5952" radius={0.018} />
      <Solid size={[0.11, 0.26, 0.13]} position={[0, 0.155, 0]} color="#44776a" radius={0.024} />
      <Solid size={[0.98, 0.59, 0.13]} position={[0, 0.4, 0.019]} color="#224942" radius={0.062} />
      <Solid size={[0.85, 0.47, 0.021]} position={[0, 0.408, 0.092]} color="#15322d" radius={0.01} />
      <Lamp color={occupied ? color : '#59786b'} position={[0.296, 0.208, 0.112]} size={[0.054, 0.016, 0.009]} />
      <Lamp color={occupied ? color : '#59786b'} position={[0.298, 0.399, -0.05]} size={[0.065, 0.022, 0.012]} />
      {[0.51, 0.36, 0.63, 0.28].map((width, line) => (
        <Lamp key={line} color={occupied && line % 2 === 0 ? color : '#416f64'}
          position={[-0.34 + width / 2, 0.552 - line * 0.075, 0.108]} size={[width, 0.019, 0.011]} />
      ))}
    </group>
  );
}

function Robot({ accent, status, animate, walking = false }: { accent: string; status: AgentStatus; animate: boolean; walking?: boolean }) {
  const head = useRef<Group>(null);
  const leftHand = useRef<Group>(null);
  const rightHand = useRef<Group>(null);
  const leftLeg = useRef<Group>(null);
  const rightLeg = useRef<Group>(null);
  const antenna = useRef<Mesh>(null);
  const light = statusLights[status];

  useFrame(({ clock }) => {
    const time = clock.elapsedTime;
    const gait = animate && walking ? Math.sin(time * 11) : 0;
    if (head.current) {
      head.current.rotation.x = animate && status === 'Coding' ? 0.12 + Math.sin(time * 4) * 0.035 : 0;
      head.current.rotation.z = animate && status === 'Thinking' ? Math.sin(time * 2.7) * 0.13 : 0;
    }
    if (leftHand.current && rightHand.current) {
      const typing = animate && status === 'Coding';
      const stride = gait * 0.27;
      leftHand.current.rotation.x = typing ? Math.sin(time * 10) * 0.19 : stride;
      rightHand.current.rotation.x = typing ? Math.sin(time * 10 + 2.3) * 0.19 : -stride;
    }
    if (leftLeg.current && rightLeg.current) {
      leftLeg.current.rotation.x = gait * 0.28;
      rightLeg.current.rotation.x = -gait * 0.28;
      leftLeg.current.position.y = 0.56 + Math.max(0, gait) * 0.055;
      rightLeg.current.position.y = 0.56 + Math.max(0, -gait) * 0.055;
    }
    if (antenna.current) {
      const pending = animate && status === 'WaitingPermission';
      antenna.current.scale.setScalar(pending ? 1 + Math.sin(time * 5) * 0.18 : 1);
    }
  });

  return (
    <group position={walking ? [0, -0.26, 0] : [0.02, 0, 0.91]} rotation={[0, walking ? 0 : Math.PI, 0]}>
      {walking && [-0.16, 0.16].map((x) => (
        <group key={x} ref={x < 0 ? leftLeg : rightLeg} position={[x, 0.56, 0]}>
          <Solid size={[0.115, 0.25, 0.12]} position={[0, -0.11, 0]} color="#30564e" />
          <Solid size={[0.19, 0.085, 0.26]} position={[0, -0.25, 0.028]} color={accent} radius={0.037} />
        </group>
      ))}
      <Solid size={[0.63, 0.38, 0.46]} position={[0, 0.78, 0]} color="#508276" radius={0.13} />
      <Solid size={[0.43, 0.235, 0.08]} position={[0, 0.79, 0.222]} color={accent} radius={0.07} />
      <Lamp color={light} position={[0, 0.796, 0.272]} size={[0.16, 0.025, 0.013]} />
      {[0.35, -0.35].map((x) => (
        <group key={x} ref={x < 0 ? leftHand : rightHand} position={[x, 0.84, 0.05]}>
          <Solid size={[0.19, 0.19, 0.44]} position={[0, -0.015, 0.20]} color="#71a296" radius={0.075} />
          <Solid size={[0.21, 0.143, 0.18]} position={[-Math.sign(x) * 0.055, 0.034, 0.424]} color={accent} radius={0.053} />
        </group>
      ))}
      <Solid size={[0.22, 0.16, 0.23]} position={[0, 1, 0]} color="#30564e" radius={0.04} />
      <group ref={head} position={[0, 1.25, 0.018]}>
        <Solid size={[0.78, 0.48, 0.57]} position={[0, 0, 0]} color={accent} radius={0.145} />
        <Solid size={[0.64, 0.32, 0.10]} position={[0, -0.014, 0.273]} color="#183731" radius={0.093} />
        <Solid size={[0.26, 0.022, 0.01]} position={[0, 0.104, 0.328]} color="#426058" radius={0.005} />
        {[-0.122, 0.122].map((x) => (
          <Lamp key={x} color={light} position={[x, -0.031, 0.333]} size={[0.088, 0.087, 0.013]} />
        ))}
        {[-0.38, 0.38].map((x) => (
          <Solid key={x} size={[0.113, 0.245, 0.29]} position={[x, 0, -0.005]} color="#3e7066" radius={0.052} />
        ))}
        <Solid size={[0.033, 0.145, 0.032]} position={[0.188, 0.274, 0]} color="#547567" radius={0.012} />
        <mesh ref={antenna} position={[0.188, 0.358, 0]} castShadow>
          <sphereGeometry args={[0.057, 12, 8]} />
          <meshStandardMaterial color={light} emissive={light} emissiveIntensity={0.45} />
        </mesh>
      </group>
    </group>
  );
}

export function OfficePatrol({ floor, index, accent, agent, animate, onFloorChange, onSelect }: {
  floor: Floor; index: number; accent: string; agent?: TelemetryAgentState; animate: boolean;
  onFloorChange: (agentId: string, floor: Floor) => void; onSelect: (agentId: string) => void;
}) {
  const robot = useRef<Group>(null);
  const elapsed = useRef(0);
  const [initial] = useState(() => patrolPose(0, index));
  const [location, setLocation] = useState(initial);
  const previous = useRef(initial);
  const agentId = agent?.agentId;
  const shown = location.floor === floor || location.onStairs;
  const status = agent?.status ?? 'Idle';

  useEffect(() => {
    if (agentId) onFloorChange(agentId, location.floor);
  }, [agentId, location.floor, onFloorChange]);

  useFrame((_, delta) => {
    if (!animate || !robot.current) return;
    const frame = Math.min(delta, 0.08);
    elapsed.current += frame;
    const pose = patrolPose(elapsed.current, index);
    const bounce = pose.action === 'Rest' ? 0 : Math.abs(Math.sin(elapsed.current * 11)) * 0.027;
    const turn = pose.heading - robot.current.rotation.y;
    robot.current.position.set(pose.x, pose.y + bounce, pose.z);
    robot.current.rotation.y += Math.atan2(Math.sin(turn), Math.cos(turn)) * (1 - Math.exp(-10 * frame));
    if (pose.floor !== previous.current.floor || pose.action !== previous.current.action) {
      previous.current = pose;
      setLocation(pose);
    }
  });
  return (
    <group ref={robot} position={[initial.x, initial.y, initial.z]} rotation={[0, initial.heading, 0]} visible={shown}
      scale={0.76} onClick={shown && agentId ? (event) => {
        event.stopPropagation();
        onSelect(agentId);
      } : undefined}>
      <Robot accent={accent} animate={animate && location.action !== 'Rest'} status={status} walking />
      {shown && <OfficeBadge status={status} action={animate || location.onStairs ? location.action : undefined}
        position={[0, 1.67, 0]} animate={animate} />}
    </group>
  );
}

interface AgentStationProps {
  agent?: TelemetryAgentState;
  position: Point;
  accent: string;
  selected: boolean;
  onSelect: (id: string) => void;
  animate: boolean;
}

export function AgentStation({ agent, position, accent, selected, onSelect, animate }: AgentStationProps) {
  const status = agent?.status ?? 'Idle';
  const light = statusLights[status];
  return (
    <group position={position} rotation={[0, -Math.PI / 2 + 0.15, 0]} onClick={agent ? (event) => {
      event.stopPropagation();
      onSelect(agent.agentId);
    } : undefined}>
      <Solid size={[2.27, 0.036, 2.04]} position={[0, 0.03, 0.36]} color={selected ? '#54a593' : '#99b3a4'} radius={0.017} />
      <Solid size={[2.14, 0.026, 1.91]} position={[0, 0.052, 0.36]} color={selected ? '#b7d9c6' : '#b2c7b9'} radius={0.012} />
      <Solid size={[2.16, 0.14, 1.11]} position={[0, 0.764, -0.055]} color="#e5bc8e" radius={0.068} />
      {[-0.87, 0.87].flatMap((x) => [-0.41, 0.34].map((z) => (
        <Solid key={`${x}:${z}`} size={[0.087, 0.68, 0.09]} position={[x, 0.37, z]} color="#51786b" radius={0.025} />
      )))}
      <Solid size={[1.65, 0.22, 0.055]} position={[0, 0.59, -0.47]} color="#9e7757" radius={0.025} />
      <Monitor color={light} occupied={Boolean(agent)} />
      <Solid size={[0.65, 0.035, 0.24]} position={[-0.12, 0.85, 0.28]} color="#f2ead3" radius={0.02} />
      {[0.226, 0.286, 0.349].map((z) => (
        <Solid key={z} size={[0.53, 0.014, 0.026]} position={[-0.12, 0.872, z]} color="#b0bba8" radius={0.005} />
      ))}
      <Solid size={[0.12, 0.075, 0.177]} position={[0.32, 0.868, 0.26]} color="#587e72" radius={0.036} />
      <mesh position={[0.78, 0.923, -0.2]} castShadow>
        <cylinderGeometry args={[0.09, 0.072, 0.18, 12]} />
        <meshStandardMaterial color={accent} roughness={0.66} />
      </mesh>
      <mesh position={[0.78, 1.015, -0.2]} rotation={[-Math.PI / 2, 0, 0]}>
        <circleGeometry args={[0.069, 12]} />
        <meshStandardMaterial color="#584734" />
      </mesh>
      <Solid size={[0.66, 0.15, 0.59]} position={[0.02, 0.442, 0.95]} color="#416d61" radius={0.067} />
      <Solid size={[0.61, 0.59, 0.16]} position={[0.02, 0.711, 1.23]} color="#5a887b" radius={0.071} />
      <Solid size={[0.13, 0.33, 0.13]} position={[0.02, 0.22, 0.95]} color="#3c665c" radius={0.028} />
      <Solid size={[0.53, 0.086, 0.15]} position={[0.02, 0.109, 0.95]} color="#41695f" radius={0.032} />
      <Solid size={[0.15, 0.086, 0.48]} position={[0.02, 0.109, 0.95]} color="#41695f" radius={0.032} />
      {agent && <>
        <Robot accent={accent} status={status} animate={animate} />
        <OfficeBadge status={status} position={[0.02, 1.98, 0.91]} animate={animate} />
      </>}
    </group>
  );
}
