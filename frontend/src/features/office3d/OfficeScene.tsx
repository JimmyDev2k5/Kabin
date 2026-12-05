import React, { useEffect, useState } from 'react';
import { Canvas, useFrame, useThree } from '@react-three/fiber';
import { OrbitControls } from '@react-three/drei';
import { agentStatusText, useText } from '../../i18n';
import { useKabinStore } from '../../stores/useKabinStore';
import { AgentStation } from './AgentStation';

const TelemetryInvalidator: React.FC<{ agentsKey: string }> = ({ agentsKey }) => {
  const { invalidate } = useThree();
  useEffect(() => {
    invalidate();
  }, [agentsKey, invalidate]);
  return null;
};

// Hybrid demand-driven animation: invalidates only while at least one agent is active.
const ActiveAnimationDriver: React.FC<{ active: boolean }> = ({ active }) => {
  const { invalidate } = useThree();
  useFrame(() => {
    if (active) {
      invalidate();
    }
  });
  return null;
};

const stationPositions: [number, number, number][] = [
  [-2.2, 0, -1.6],
  [2.2, 0, -1.6],
  [-2.2, 0, 1.8],
  [2.2, 0, 1.8],
];

export const OfficeScene: React.FC = () => {
  const t = useText();
  const activeTab = useKabinStore((s) => s.activeTab);
  const agentsById = useKabinStore((s) => s.agentsById);
  const selectedAgentId = useKabinStore((s) => s.selectedAgentId);
  const setSelectedAgentId = useKabinStore((s) => s.setSelectedAgentId);
  const [docHidden, setDocHidden] = useState(
    typeof document !== 'undefined' ? document.hidden : false,
  );
  const [reduceMotion, setReduceMotion] = useState(() => window.matchMedia('(prefers-reduced-motion: reduce)').matches);

  useEffect(() => {
    const onVis = () => setDocHidden(document.hidden);
    document.addEventListener('visibilitychange', onVis);
    return () => document.removeEventListener('visibilitychange', onVis);
  }, []);

  useEffect(() => {
    const media = window.matchMedia('(prefers-reduced-motion: reduce)');
    const updateMotion = () => setReduceMotion(media.matches);
    media.addEventListener('change', updateMotion);
    updateMotion();
    return () => media.removeEventListener('change', updateMotion);
  }, []);

  const agents = Object.values(agentsById);
  const hasActiveAgents = agents.some(
    (a) => a.status === 'Thinking' || a.status === 'Coding' || a.status === 'WaitingPermission',
  );
  const agentsKey = JSON.stringify(agentsById);
  const frameloop = activeTab === 'office3d' && !docHidden ? 'demand' : 'never';

  return (
    <div className="office-scene">
      <Canvas
        shadows
        frameloop={frameloop}
        camera={{ position: [5.5, 4.8, 6.2], fov: 45 }}
        className="h-full w-full"
        fallback={<div className="workspace-loading">{t('noWebGL')}</div>}
      >
        <color attach="background" args={['#f8f6ee']} />
        <ambientLight intensity={0.9} />
        <directionalLight position={[6, 10, 6]} intensity={1.0} castShadow />

        {/* Soft Studio Light Office Floor */}
        <mesh rotation={[-Math.PI / 2, 0, 0]} position={[0, 0, 0]} receiveShadow>
          <planeGeometry args={[12, 10]} />
          <meshStandardMaterial color="#e5e9da" />
        </mesh>
        <gridHelper args={[12, 12, '#9cad9b', '#cbd5c2']} position={[0, 0.01, 0]} />

        {agents.map((agent, idx) => (
          <AgentStation
            key={agent.agentId}
            agent={agent}
            position={stationPositions[idx % stationPositions.length]}
            selected={selectedAgentId === agent.agentId}
            onSelect={setSelectedAgentId}
            animate={!reduceMotion}
          />
        ))}

        <OrbitControls makeDefault enableDamping={!reduceMotion} dampingFactor={0.08} />
        <TelemetryInvalidator agentsKey={agentsKey} />
        <ActiveAnimationDriver active={hasActiveAgents && !reduceMotion} />
      </Canvas>

      <div className="office-workstations" role="group" aria-label={t('workstations')}>
        {agents.map((agent) => (
          <button key={agent.agentId} type="button" aria-pressed={selectedAgentId === agent.agentId}
            onClick={() => setSelectedAgentId(agent.agentId)}>
            <strong>{agent.agentId}</strong><span>{t(agentStatusText[agent.status] ?? 'error')}</span>
          </button>
        ))}
      </div>
    </div>
  );
};
