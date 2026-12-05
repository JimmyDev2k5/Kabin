import React, { useEffect, useState } from 'react';
import { Canvas, useThree } from '@react-three/fiber';
import { OrbitControls } from '@react-three/drei';
import { useKabinStore } from '../../stores/useKabinStore';
import { AgentStation } from './AgentStation';

const TelemetryInvalidator: React.FC<{ agentsKey: string }> = ({ agentsKey }) => {
  const { invalidate } = useThree();
  useEffect(() => {
    invalidate();
  }, [agentsKey, invalidate]);
  return null;
};

const stationPositions: [number, number, number][] = [
  [-2.2, 0, -1.6],
  [2.2, 0, -1.6],
  [-2.2, 0, 1.8],
  [2.2, 0, 1.8],
];

export const OfficeScene: React.FC = () => {
  const activeTab = useKabinStore((s) => s.activeTab);
  const agentsById = useKabinStore((s) => s.agentsById);
  const selectedAgentId = useKabinStore((s) => s.selectedAgentId);
  const setSelectedAgentId = useKabinStore((s) => s.setSelectedAgentId);
  const [docHidden, setDocHidden] = useState(
    typeof document !== 'undefined' ? document.hidden : false,
  );

  useEffect(() => {
    const onVis = () => setDocHidden(document.hidden);
    document.addEventListener('visibilitychange', onVis);
    return () => document.removeEventListener('visibilitychange', onVis);
  }, []);

  const agents = Object.values(agentsById);
  const agentsKey = JSON.stringify(agentsById);
  const frameloop = activeTab === 'office3d' && !docHidden ? 'demand' : 'never';

  return (
    <div className="relative h-full w-full bg-slate-950">
      <Canvas
        frameloop={frameloop}
        camera={{ position: [5.5, 4.8, 6.2], fov: 45 }}
        className="h-full w-full"
      >
        <color attach="background" args={['#020617']} />
        <ambientLight intensity={0.75} />
        <directionalLight position={[6, 10, 6]} intensity={1.1} />

        {/* Office Floor */}
        <mesh rotation={[-Math.PI / 2, 0, 0]} position={[0, 0, 0]} receiveShadow>
          <planeGeometry args={[12, 10]} />
          <meshStandardMaterial color="#0f172a" />
        </mesh>
        <gridHelper args={[12, 12, '#1e293b', '#1e293b']} position={[0, 0.01, 0]} />

        {agents.map((agent, idx) => (
          <AgentStation
            key={agent.agentId}
            agent={agent}
            position={stationPositions[idx % stationPositions.length]}
            selected={selectedAgentId === agent.agentId}
            onSelect={setSelectedAgentId}
          />
        ))}

        <OrbitControls makeDefault enableDamping dampingFactor={0.08} />
        <TelemetryInvalidator agentsKey={agentsKey} />
      </Canvas>

      {agents.length === 0 && (
        <div className="pointer-events-none absolute inset-0 flex items-center justify-center">
          <div className="rounded-lg border border-slate-800 bg-slate-900/90 px-4 py-2 text-sm text-slate-400">
            No active run. Start a Fan-Out run to spawn agent workstations.
          </div>
        </div>
      )}
    </div>
  );
};
