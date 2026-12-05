import React from 'react';
import { Html } from '@react-three/drei';
import type { AgentStatus, TelemetryAgentState } from '../../types/kabin';

interface AgentStationProps {
  agent: TelemetryAgentState;
  position: [number, number, number];
  selected: boolean;
  onSelect: (id: string) => void;
}

const statusColorMap: Record<AgentStatus, string> = {
  Idle: '#64748b',
  Thinking: '#38bdf8',
  Coding: '#10b981',
  WaitingPermission: '#f59e0b',
  Done: '#22c55e',
  Error: '#ef4444',
};

export const AgentStation: React.FC<AgentStationProps> = ({
  agent,
  position,
  selected,
  onSelect,
}) => {
  const color = statusColorMap[agent.status] ?? '#64748b';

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
        <meshStandardMaterial color={selected ? '#334155' : '#1e293b'} />
      </mesh>

      {/* Monitor */}
      <mesh position={[0, 0.72, -0.25]}>
        <boxGeometry args={[0.9, 0.52, 0.06]} />
        <meshStandardMaterial
          color="#0f172a"
          emissive={color}
          emissiveIntensity={agent.status === 'Coding' || agent.status === 'Thinking' ? 0.65 : 0.15}
        />
      </mesh>

      {/* Agent Avatar (low-poly torso + head) */}
      <mesh position={[0, 0.55, 0.55]}>
        <cylinderGeometry args={[0.22, 0.28, 0.6, 8]} />
        <meshStandardMaterial color={selected ? '#e2e8f0' : '#94a3b8'} />
      </mesh>
      <mesh position={[0, 1.02, 0.55]}>
        <sphereGeometry args={[0.2, 12, 12]} />
        <meshStandardMaterial color="#cbd5e1" />
      </mesh>

      {/* Status / Permission Beacon */}
      <mesh position={[0.72, 0.52, -0.32]}>
        <sphereGeometry args={[0.1, 12, 12]} />
        <meshStandardMaterial color={color} emissive={color} emissiveIntensity={1.2} />
      </mesh>

      {/* Selection Ring */}
      {selected && (
        <mesh position={[0, 0.02, 0]} rotation={[-Math.PI / 2, 0, 0]}>
          <ringGeometry args={[1.15, 1.28, 32]} />
          <meshBasicMaterial color="#38bdf8" />
        </mesh>
      )}

      <Html position={[0, 1.55, 0]} center distanceFactor={8}>
        <div className="pointer-events-none whitespace-nowrap rounded border border-slate-700 bg-slate-900/90 px-2 py-0.5 text-[11px] text-slate-100 shadow">
          <span className="font-mono font-semibold">{agent.agentId}</span>
          <span className="ml-1.5 text-slate-400">({agent.cliId})</span>
          <span className="ml-1.5" style={{ color }}>
            • {agent.status}
          </span>
        </div>
      </Html>
    </group>
  );
};
