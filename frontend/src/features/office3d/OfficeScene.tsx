import { Component, useCallback, useEffect, useLayoutEffect, useRef, useState, type ComponentRef, type ReactNode } from 'react';
import { Canvas, useThree } from '@react-three/fiber';
import { Html, OrbitControls } from '@react-three/drei';
import { OrthographicCamera } from 'three';
import { Icon, type IconName } from '../../components/Icon';
import { agentStatusText, useText, type Message } from '../../i18n';
import { useKabinStore } from '../../stores/useKabinStore';
import type { AgentProfile, OfficeAgentProfile, TelemetryAgentState } from '../../types/kabin';
import { agentColors } from '../agents/useAgentProfiles';
import { AgentStation, OfficePatrol } from './AgentStation';
import { desks, OfficeRoom, OfficeStairs } from './OfficeFurniture';
import { floorHeight, patrolPose, staircase, type Floor, type Point } from './officeLayout';

const cameraPosition: Point = [10, 11.2, 13.5];
const viewTarget: Point = [0.83, 0.87, -0.13];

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

function FloorPlan({ floor, patrols, seated, animate }: { floor: Floor; patrols: number; seated: number; animate: boolean }) {
  const t = useText();
  const people = Math.min(patrols + seated, 10);
  return (
    <div className="office-render-fallback" data-floor={floor}>
      <div className="office-floor-plan" aria-label={t(floor === 1 ? 'officeFloorOne' : 'officeFloorTwo')}>
        {floorRooms[floor].map(({ title, icon }) => (
          <div className="office-plan-room" key={title}><Icon name={icon} /><span>{t(title)}</span></div>
        ))}
        <div className="office-plan-hall" aria-hidden="true">
          {Array.from({ length: people }, (_, i) => (
            <span key={i} className="office-plan-robot" data-moving={animate && i < patrols}
              style={{ animationDelay: `${i * -4}s`, left: `${12 + i * Math.min(18, 72 / people)}%` }}><Icon name="bot" /></span>
          ))}
        </div>
        <span className="office-plan-stairs"><Icon name="layers" />{t('officeStairs')}</span>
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

function OfficeViewControls({ floor, reset, animate, motion }: { floor: Floor; reset: number; animate: boolean; motion: boolean }) {
  const { camera, size, invalidate } = useThree();
  const controls = useRef<ComponentRef<typeof OrbitControls>>(null);
  const elevation = useRef(0);

  useEffect(() => {
    if (!(camera instanceof OrthographicCamera)) return;
    camera.zoom = Math.min(size.width / 15.3, size.height / (floor === 1 ? 9.8 : 11.6));
    camera.updateProjectionMatrix();
    invalidate();
  }, [camera, floor, size.height, size.width, invalidate]);

  useLayoutEffect(() => {
    const next = floor === 2 ? floorHeight - 0.68 : 0;
    camera.position.y += next - elevation.current;
    if (controls.current) controls.current.target.y = viewTarget[1] + next;
    elevation.current = next;
    controls.current?.update();
    invalidate();
  }, [camera, floor, invalidate]);

  useEffect(() => {
    camera.position.set(cameraPosition[0], cameraPosition[1] + elevation.current, cameraPosition[2]);
    controls.current?.target.set(viewTarget[0], viewTarget[1] + elevation.current, viewTarget[2]);
    controls.current?.update();
    invalidate();
  }, [camera, invalidate, reset]);

  useEffect(() => {
    invalidate();
    if (!animate) return;
    let frame = 0;
    let lastFrame = 0;
    const tick = (time: number) => {
      if (time - lastFrame >= 32) {
        invalidate();
        lastFrame = time;
      }
      frame = requestAnimationFrame(tick);
    };
    frame = requestAnimationFrame(tick);
    return () => cancelAnimationFrame(frame);
  }, [animate, invalidate]);

  return (
    <OrbitControls ref={controls} target={viewTarget} enableDamping={motion} dampingFactor={0.14}
      enablePan={false} enableZoom={false} minPolarAngle={0.8} maxPolarAngle={1.05}
      minAzimuthAngle={0.24} maxAzimuthAngle={1.08} />
  );
}

interface OfficeSceneProps {
  members: OfficeAgentProfile[];
  onDraft: (prompt: string) => void;
  onManage: (profile?: OfficeAgentProfile) => void;
  onChat?: (profile: AgentProfile) => void;
}

type OfficeOccupant = TelemetryAgentState & { member?: OfficeAgentProfile };

export function OfficeScene({ members, onDraft, onManage, onChat }: OfficeSceneProps) {
  const t = useText();
  const agentsById = useKabinStore((s) => s.agentsById);
  const selectedAgentId = useKabinStore((s) => s.selectedAgentId);
  const setSelectedAgentId = useKabinStore((s) => s.setSelectedAgentId);
  const clis = useKabinStore((s) => s.clis);
  const [officeSelection, setOfficeSelection] = useState<string>();
  const [hidden, setHidden] = useState(() => document.hidden);
  const [reducedMotion, setReducedMotion] = useState(() => window.matchMedia('(prefers-reduced-motion: reduce)').matches);
  const [reset, setReset] = useState(0);
  const [paused, setPaused] = useState(false);
  const [floor, setFloor] = useState<Floor>(1);
  const [agentFloors, setAgentFloors] = useState<Record<string, Floor>>({});
  const [webGL] = useState(canRenderOffice);
  const recordFloor = useCallback((agentId: string, level: Floor) => {
    setAgentFloors((current) => current[agentId] === level ? current : { ...current, [agentId]: level });
  }, []);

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

  const profiles = new Map(members.map((item) => [item.profile.id, item]));
  const live: OfficeOccupant[] = Object.values(agentsById).sort((a, b) => a.agentId.localeCompare(b.agentId))
    .map((agent) => ({ ...agent, member: agent.profileId ? profiles.get(agent.profileId) : undefined }));
  const activeProfiles = new Set(live.map((agent) => agent.profileId));
  const agents: OfficeOccupant[] = [...live, ...members
    .filter(({ profile }) => !activeProfiles.has(profile.id))
    .map((member): OfficeOccupant => ({
      agentId: `profile-${member.profile.id}`, profileId: member.profile.id, displayName: member.profile.name,
      cliId: member.profile.cliId, status: 'Idle', diffCount: 0, hasPendingPermission: false, member,
    }))];
  const working = agents.filter((agent) => agent.status === 'Thinking' || agent.status === 'Coding').length;
  const waiting = agents.filter((agent) => agent.status === 'WaitingPermission').length;
  const motion = !reducedMotion && !hidden;
  const seated = agents.filter((agent) => agent.member || !['Idle', 'Done'].includes(agent.status)).slice(0, desks.length);
  const seatIds = new Set(seated.map((agent) => agent.agentId));
  const patrols = agents.length > 0
    ? agents.filter((agent) => !seatIds.has(agent.agentId)).map((agent, index) => ({ index, agent }))
    : [{ index: 0, agent: undefined, roaming: true }, { index: 1, agent: undefined, roaming: true }];
  const patrolsOnFloor = patrols.filter(({ index, agent }) =>
    (agent ? agentFloors[agent.agentId] ?? patrolPose(0, index).floor : patrolPose(0, index).floor) === floor);
  const activeAnimation = patrols.length > 0 || (floor === 1 && (working > 0 || waiting > 0));
  const motionLabel = t(paused ? 'resumeAnimation' : 'pauseAnimation');
  const canvasFallback = <FloorPlan floor={floor} patrols={patrolsOnFloor.length}
    seated={floor === 1 ? seated.length : 0} animate={motion && !paused} />;
  const selection = officeSelection ?? selectedAgentId;
  const selectedProfile = agents.find((agent) => (agent.profileId ?? agent.agentId) === selection)?.member;
  const agentFloor = (agent: OfficeOccupant): Floor => {
    const patrol = patrols.find((item) => item.agent?.agentId === agent.agentId);
    return patrol ? agentFloors[agent.agentId] ?? patrolPose(0, patrol.index).floor : 1;
  };
  const selectOccupant = (id: string) => {
    const agent = agents.find((item) => item.agentId === id);
    if (!agent) return;
    setOfficeSelection(agent.profileId ?? agent.agentId);
    if (agentsById[id]) setSelectedAgentId(id);
    setFloor(agentFloor(agent));
  };
  const accentFor = (agent: OfficeOccupant | undefined, fallback: string) =>
    agent?.member ? agentColors[agent.member.profile.color] : fallback;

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
        <button type="button" className="activity-toggle office-manage" onClick={() => onManage()}>
          <Icon name="plus" />{t('profileNew')}
        </button>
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
          <span><Icon name="layers" />{t('officeStairs')}</span>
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
            <directionalLight position={[2.5, 11, 5.5]} color="#fff3dc" intensity={2.85} castShadow
              shadow-mapSize={[1024, 1024]} shadow-camera-left={-8} shadow-camera-right={8}
              shadow-camera-top={8} shadow-camera-bottom={-8} shadow-normalBias={0.035} />
            <directionalLight position={[-4, 4, -5]} color="#a6dffa" intensity={0.85} />
            <mesh rotation={[-Math.PI / 2, 0, 0]} position={[0, -0.45, 0]} receiveShadow>
              <planeGeometry args={[36, 36]} />
              <shadowMaterial color="#0b211b" opacity={0.32} />
            </mesh>
            <group position={[0, floor === 2 ? floorHeight : 0, 0]}><OfficeRoom floor={floor} /></group>
            <OfficeStairs />
            <Html center position={[staircase.x + 0.6, floor === 1 ? 0.54 : floorHeight + 0.6,
              floor === 1 ? staircase.lowerLanding + 0.35 : staircase.upperLanding - 0.4]}
              zIndexRange={[3, 0]} style={{ pointerEvents: 'none' }}>
              <span className="office-stair-sign" aria-hidden="true">
                <Icon name={floor === 1 ? 'arrowUpRight' : 'arrowDownLeft'} />{t(floor === 1 ? 'officeFloorTwo' : 'officeFloorOne')}
              </span>
            </Html>
            {floor === 1 && desks.map(({ position, accent }, index) => {
              const occupant = seated[index];
              return (
                <AgentStation key={index} position={position} accent={accentFor(occupant, accent)} agent={occupant}
                  selected={occupant !== undefined && selection === (occupant.profileId ?? occupant.agentId)}
                  onSelect={selectOccupant} animate={motion && !paused} />
              );
            })}
            {patrols.map(({ index, agent }) => <OfficePatrol key={agent?.agentId ?? index} index={index} floor={floor} agent={agent}
              accent={accentFor(agent, desks[index % desks.length].accent)} animate={motion && !paused}
              onFloorChange={recordFloor} onSelect={selectOccupant} />)}
            <OfficeViewControls floor={floor} reset={reset} animate={motion && !paused && activeAnimation} motion={motion && !paused} />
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
          {agents.map((agent) => {
            const level = agentFloor(agent);
            return <button type="button" key={agent.agentId} className="office-desk" data-state={agent.status}
              aria-pressed={(agent.profileId ?? agent.agentId) === selection} onClick={() => selectOccupant(agent.agentId)}>
              <span className="office-desk-icon" style={{ backgroundColor: accentFor(agent, 'transparent') }}><Icon name="bot" /></span>
              <span className="office-desk-name" title={agent.displayName ?? agent.member?.profile.name ?? agent.agentId}>
                {agent.displayName ?? agent.member?.profile.name ?? agent.agentId}
              </span>
              <span className="office-desk-floor">{t(level === 1 ? 'officeFloorOne' : 'officeFloorTwo')}</span>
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
      {selectedProfile && (
        <div className="office-profile-summary">
          <span><strong>{selectedProfile.profile.name}</strong>{selectedProfile.profile.role}</span>
          <button type="button" className="activity-toggle" onClick={() => onManage(selectedProfile)}><Icon name="settings" />{t('profileEditTitle')}</button>
          {onChat && <button type="button" className="activity-toggle"
            disabled={!clis.some((cli) => cli.id === selectedProfile.profile.cliId && cli.status === 'Ready')}
            onClick={() => onChat(selectedProfile.profile)}><Icon name="message" />{t('profileUseInChat')}</button>}
        </div>
      )}
    </section>
  );
}
