import { Component, useEffect, useRef, useState, type ComponentRef, type ReactNode } from 'react';
import { Canvas, useThree } from '@react-three/fiber';
import { OrbitControls } from '@react-three/drei';
import { OrthographicCamera } from 'three';
import { Icon, type IconName } from '../../components/Icon';
import { agentStatusText, useText, type Message } from '../../i18n';
import { useKabinStore } from '../../stores/useKabinStore';
import { AgentStation, OfficePatrol } from './AgentStation';
import { desks, OfficeRoom, type Floor, type Point } from './OfficeFurniture';

const cameraPosition: Point = [10, 11.2, 13.5];
const viewTarget: Point = [0, 0.9, -0.13];

const floorRooms: Record<Floor, { title: Message; icon: IconName }[]> = {
  1: [{ title: 'roomReception', icon: 'panel' }, { title: 'roomDesks', icon: 'terminal' }, { title: 'roomLounge', icon: 'bot' }],
  2: [{ title: 'roomMeeting', icon: 'message' }, { title: 'roomReview', icon: 'audit' }, { title: 'roomTesting', icon: 'flask' }],
};

function canRenderOffice() {
  try {
    const gl = document.createElement('canvas').getContext('webgl2');
    gl?.getExtension('WEBGL_lose_context')?.loseContext();
    return gl !== null;
  } catch {
    return false;
  }
}

function FloorPlan({ floor, patrols, animate }: { floor: Floor; patrols: number; animate: boolean }) {
  const t = useText();
  return (
    <div className="office-render-fallback" data-floor={floor}>
      <div className="office-floor-plan" aria-label={t(floor === 1 ? 'officeFloorOne' : 'officeFloorTwo')}>
        {floorRooms[floor].map(({ title, icon }) => (
          <div className="office-plan-room" key={title}><Icon name={icon} /><span>{t(title)}</span></div>
        ))}
        <div className="office-plan-hall" aria-hidden="true">
          {Array.from({ length: patrols }, (_, i) => (
            <span key={i} className="office-plan-robot" data-moving={animate}
              style={{ animationDelay: `${i * -4}s`, left: `${12 + i * 18}%` }}><Icon name="bot" /></span>
          ))}
        </div>
      </div>
      <span className="office-plan-caption">{t('officeFloorPlan')}</span>
    </div>
  );
}

const suggestions: { icon: IconName; title: Message; prompt: Message }[] = [
  { icon: 'code', title: 'exploreTitle', prompt: 'explorePrompt' },
  { icon: 'bug', title: 'bugTitle', prompt: 'bugPrompt' },
  { icon: 'flask', title: 'testsTitle', prompt: 'testsPrompt' },
];

class OfficeCanvasBoundary extends Component<{ children: ReactNode; fallback: ReactNode }, { failed: boolean }> {
  state = { failed: false };

  static getDerivedStateFromError() {
    return { failed: true };
  }

  render() {
    return this.state.failed ? this.props.fallback : this.props.children;
  }
}

function OfficeViewControls({ reset, animate, motion }: { reset: number; animate: boolean; motion: boolean }) {
  const { camera, size, invalidate } = useThree();
  const controls = useRef<ComponentRef<typeof OrbitControls>>(null);

  useEffect(() => {
    if (!(camera instanceof OrthographicCamera)) return;
    camera.zoom = Math.min(size.width / 13.8, size.height / 8.9);
    camera.updateProjectionMatrix();
    invalidate();
  }, [camera, size.height, size.width, invalidate]);

  useEffect(() => {
    camera.position.set(...cameraPosition);
    controls.current?.target.set(...viewTarget);
    controls.current?.update();
    invalidate();
  }, [camera, invalidate, reset]);

  useEffect(() => {
    invalidate();
    if (!animate) return;
    const interval = window.setInterval(invalidate, 1000 / 30);
    return () => window.clearInterval(interval);
  }, [animate, invalidate]);

  return (
    <OrbitControls ref={controls} target={viewTarget} enableDamping={motion} dampingFactor={0.14}
      enablePan={false} enableZoom={false} minPolarAngle={0.8} maxPolarAngle={1.05}
      minAzimuthAngle={0.24} maxAzimuthAngle={1.08} />
  );
}

export function OfficeScene({ onDraft }: { onDraft: (prompt: string) => void }) {
  const t = useText();
  const agentsById = useKabinStore((s) => s.agentsById);
  const selectedAgentId = useKabinStore((s) => s.selectedAgentId);
  const setSelectedAgentId = useKabinStore((s) => s.setSelectedAgentId);
  const [hidden, setHidden] = useState(() => document.hidden);
  const [reducedMotion, setReducedMotion] = useState(() => window.matchMedia('(prefers-reduced-motion: reduce)').matches);
  const [reset, setReset] = useState(0);
  const [paused, setPaused] = useState(false);
  const [floor, setFloor] = useState<Floor>(1);
  const [webGL] = useState(canRenderOffice);

  useEffect(() => {
    const onVisibilityChange = () => setHidden(document.hidden);
    document.addEventListener('visibilitychange', onVisibilityChange);
    return () => document.removeEventListener('visibilitychange', onVisibilityChange);
  }, []);

  useEffect(() => {
    const media = window.matchMedia('(prefers-reduced-motion: reduce)');
    const onMotionChange = () => setReducedMotion(media.matches);
    media.addEventListener('change', onMotionChange);
    return () => media.removeEventListener('change', onMotionChange);
  }, []);

  const agents = Object.values(agentsById).sort((a, b) => a.agentId.localeCompare(b.agentId));
  const working = agents.filter((agent) => agent.status === 'Thinking' || agent.status === 'Coding').length;
  const waiting = agents.filter((agent) => agent.status === 'WaitingPermission').length;
  const motion = !reducedMotion && !hidden;
  const roster = agents.length > 0
    ? agents.map((agent, index) => ({ index, floor: index % 2 === 0 ? 1 : 2,
      roaming: agent.status === 'Done' || agent.status === 'Idle' }))
    : [{ index: 0, floor: 1, roaming: true }, { index: 1, floor: 2, roaming: true }];
  const patrols = roster.filter((slot) => slot.roaming && slot.floor === floor);
  const activeAnimation = patrols.length > 0 || (floor === 1 && (working > 0 || waiting > 0));
  const motionLabel = t(paused ? 'resumeAnimation' : 'pauseAnimation');
  const canvasFallback = <FloorPlan floor={floor} patrols={patrols.length} animate={motion && !paused} />;

  return (
    <section className="office-page" aria-labelledby="office-title">
      <header className="office-heading">
        <div className="office-heading-icon"><Icon name="cube" /></div>
        <div className="office-heading-copy">
          <h1 id="office-title" className="text-accent">{t('office')}</h1>
          <p>{t(agents.length === 0 ? 'officeStandby' : 'officeOccupied', { count: agents.length })}</p>
        </div>
        {(working > 0 || waiting > 0) && (
          <div className="office-live-summary" role="status">
            {working > 0 && <span data-state="Coding"><i />{t('officeWorking', { count: working })}</span>}
            {waiting > 0 && <span data-state="WaitingPermission"><i />{t('officeWaiting', { count: waiting })}</span>}
          </div>
        )}
      </header>

      <div className="office-floor-toolbar">
        <div className="office-floor-switch" role="group" aria-label={t('officeFloors')}>
          {([1, 2] as const).map((level) => (
            <button key={level} type="button" aria-pressed={floor === level} onClick={() => setFloor(level)}>
              {t(level === 1 ? 'officeFloorOne' : 'officeFloorTwo')}
            </button>
          ))}
        </div>
        <div className="office-room-list">
          {floorRooms[floor].map(({ title, icon }) => <span key={title}><Icon name={icon} />{t(title)}</span>)}
        </div>
        {activeAnimation && !reducedMotion && (
          <button type="button" className="icon-button office-motion-control" title={motionLabel} aria-label={motionLabel}
            onClick={() => setPaused((value) => !value)}><Icon name={paused ? 'play' : 'pause'} /></button>
        )}
      </div>
      <div className="office-stage">
        {webGL ? <OfficeCanvasBoundary fallback={canvasFallback}>
          <Canvas orthographic dpr={[1, 1.4]} shadows frameloop={hidden ? 'never' : 'demand'}
            camera={{ position: cameraPosition, near: 0.1, far: 65 }}
            gl={{ alpha: true, antialias: true }} fallback={canvasFallback}>
            <hemisphereLight args={['#e0f5ef', '#c39174', 2.35]} />
            <directionalLight position={[2.5, 9, 5.5]} color="#fff3dc" intensity={2.85} castShadow
              shadow-mapSize={[1024, 1024]} shadow-camera-left={-7} shadow-camera-right={7}
              shadow-camera-top={7} shadow-camera-bottom={-7} shadow-normalBias={0.035} />
            <directionalLight position={[-4, 4, -5]} color="#a6dffa" intensity={0.85} />
            <mesh rotation={[-Math.PI / 2, 0, 0]} position={[0, -0.45, 0]} receiveShadow>
              <planeGeometry args={[36, 36]} />
              <shadowMaterial color="#0b211b" opacity={0.32} />
            </mesh>
            <OfficeRoom floor={floor} />
            {floor === 1 && desks.map(({ position, accent }, index) => {
              const occupant = agents[index];
              const agent = roster[index]?.roaming ? undefined : occupant;
              return (
                <AgentStation key={index} position={position} accent={accent} agent={agent}
                  selected={occupant !== undefined && selectedAgentId === occupant.agentId}
                  onSelect={setSelectedAgentId} animate={motion && !paused} />
              );
            })}
            {patrols.map(({ index }) => <OfficePatrol key={`${floor}-${index}`} index={index} floor={floor}
              accent={desks[index % desks.length].accent} animate={motion && !paused} />)}
            <OfficeViewControls reset={reset} animate={motion && !paused && activeAnimation} motion={motion && !paused} />
          </Canvas>
        </OfficeCanvasBoundary> : canvasFallback}
        <div className="office-view-actions">
          <button type="button" className="icon-button" title={t('resetOfficeView')}
            aria-label={t('resetOfficeView')} onClick={() => setReset((value) => value + 1)}>
            <Icon name="refresh" />
          </button>
        </div>
        <span className="office-orbit-hint">{t('rotateOffice')}</span>
      </div>

      {agents.length > 0 ? (
        <div className="office-desk-list" role="group" aria-label={t('workstations')}>
          {agents.map((agent, index) => {
            const agentFloor = roster[index]?.roaming && roster[index]?.floor === 2 ? 2 : 1;
            return <button type="button" key={agent.agentId} className="office-desk" data-state={agent.status}
              aria-pressed={agent.agentId === selectedAgentId} onClick={() => {
                setSelectedAgentId(agent.agentId);
                setFloor(agentFloor);
              }}>
              <span className="office-desk-icon"><Icon name="bot" /></span>
              <span className="office-desk-name">{agent.agentId}</span>
              <span className="office-desk-floor">{t(agentFloor === 1 ? 'officeFloorOne' : 'officeFloorTwo')}</span>
              <span className="office-desk-state"><i />{t(agentStatusText[agent.status] ?? 'error')}</span>
            </button>;
          })}
        </div>
      ) : (
        <div className="office-suggestions" role="group" aria-label={t('suggestedPrompts')}>
          {suggestions.map(({ icon, title, prompt }) => (
            <button type="button" key={title} onClick={() => onDraft(t(prompt))}>
              <Icon name={icon} /><span>{t(title)}</span><Icon name="arrowRight" />
            </button>
          ))}
        </div>
      )}
    </section>
  );
}
