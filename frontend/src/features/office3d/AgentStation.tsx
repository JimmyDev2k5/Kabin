import React, { useRef } from 'react';
import { Html } from '@react-three/drei';
import { useFrame } from '@react-three/fiber';
import type * as THREE from 'three';
import type { AgentStatus, TelemetryAgentState } from '../../types/kabin';
import { agentStatusText, useText } from '../../i18n';

interface AgentStationProps {
  agent: TelemetryAgentState;
  position: [number, number, number];
  selected: boolean;
  onSelect: (id: string) => void;
  animate: boolean;
}

const statusColorMap: Record<AgentStatus, string> = {
  Idle: '#535f55',
  Thinking: '#206d80',
  Coding: '#135a4c',
  WaitingPermission: '#815019',
  Done: '#217254',
  Error: '#a02748',
};

export const AgentStation: React.FC<AgentStationProps> = ({
  agent,
  position,
  selected,
  onSelect,
  animate,
}) => {
  const t = useText();
  const color = statusColorMap[agent.status] ?? statusColorMap.Idle;
  const headRef = useRef<THREE.Mesh>(null);
  const beaconRef = useRef<THREE.Mesh>(null);

  useFrame(({ clock }) => {
    const t = clock.getElapsedTime();
    if (headRef.current) {
      if (animate && (agent.status === 'Coding' || agent.status === 'Thinking')) {
        headRef.current.position.y = 1.02 + Math.sin(t * 4.5) * 0.03;
      } else {
        headRef.current.position.y = 1.02;
      }
    }
    if (beaconRef.current) {
      if (animate && agent.status === 'WaitingPermission') {
        const s = 1 + Math.sin(t * 6) * 0.28;
        beaconRef.current.scale.set(s, s, s);
      } else {
        beaconRef.current.scale.set(1, 1, 1);
      }
    }
  });

  return (
    <group
      position={position}
      onClick={(e) => {
        e.stopPropagation();
        onSelect(agent.agentId);
      }}
    >
      {/* Desk */}
      <mesh position={[0, 0.35, 0]} castShadow receiveShadow>
        <boxGeometry args={[1.8, 0.1, 1.0]} />
        <meshStandardMaterial color={selected ? '#cce5d9' : '#fffdf7'} />
      </mesh>

      {/* Monitor */}
      <mesh position={[0, 0.72, -0.25]} castShadow>
        <boxGeometry args={[0.92, 0.54, 0.06]} />
        <meshStandardMaterial
          color="#132f2a"
          emissive={color}
          emissiveIntensity={agent.status === 'Coding' || agent.status === 'Thinking' ? 0.55 : 0.15}
        />
      </mesh>

      {/* Agent Avatar (low-poly torso + head) */}
      <mesh position={[0, 0.55, 0.55]} castShadow>
        <cylinderGeometry args={[0.22, 0.28, 0.6, 12]} />
        <meshStandardMaterial color={selected ? '#135a4c' : '#81ae99'} />
      </mesh>
      <mesh ref={headRef} position={[0, 1.02, 0.55]} castShadow>
        <sphereGeometry args={[0.2, 16, 16]} />
        <meshStandardMaterial color="#e1efe3" />
      </mesh>

      {/* Status / Permission Beacon */}
      <mesh ref={beaconRef} position={[0.72, 0.52, -0.32]}>
        <sphereGeometry args={[0.1, 16, 16]} />
        <meshStandardMaterial color={color} emissive={color} emissiveIntensity={0.85} />
      </mesh>

      {/* Selection Ring */}
      {selected && (
        <mesh position={[0, 0.02, 0]} rotation={[-Math.PI / 2, 0, 0]}>
          <ringGeometry args={[1.15, 1.28, 32]} />
          <meshBasicMaterial color="#135a4c" />
        </mesh>
      )}

      <Html position={[0, 1.55, 0]} center distanceFactor={8}>
        <div className="pointer-events-none whitespace-nowrap rounded-full border border-[var(--color-border)] bg-[var(--color-card)] px-2.5 py-0.5 text-[11px] text-[var(--color-foreground)] shadow-sm">
          <span className="font-mono font-semibold">{agent.agentId}</span>
          <span className="ml-1.5 text-[var(--color-muted-foreground)]">({agent.cliId})</span>
          <span className="ml-1.5 font-semibold" style={{ color }}>
            • {t(agentStatusText[agent.status] ?? 'error')}
          </span>
        </div>
      </Html>
    </group>
  );
};
