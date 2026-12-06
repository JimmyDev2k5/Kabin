import { Html } from '@react-three/drei';
import { Icon, type IconName } from '../../components/Icon';
import { agentStatusText, useText, type Message } from '../../i18n';
import type { AgentStatus } from '../../types/kabin';
import type { PatrolAction, Point } from './officeLayout';

const statusIcon: Record<AgentStatus, IconName> = {
  Idle: 'bot', Thinking: 'lightbulb', Coding: 'code', WaitingPermission: 'shield', Done: 'check', Error: 'alert',
};
const actionDetails: Record<PatrolAction, { icon: IconName; label: Message }> = {
  Walk: { icon: 'footsteps', label: 'officeWalking' },
  Rest: { icon: 'coffee', label: 'officeResting' },
  Up: { icon: 'arrowUpRight', label: 'officeGoingUp' },
  Down: { icon: 'arrowDownLeft', label: 'officeGoingDown' },
};

export function OfficeBadge({ status, action, position, animate }: {
  status: AgentStatus; action?: PatrolAction; position: Point; animate: boolean;
}) {
  const t = useText();
  const { icon, label } = action ? actionDetails[action] : { icon: statusIcon[status], label: agentStatusText[status] };
  return (
    <Html center position={position} zIndexRange={[4, 1]} style={{ pointerEvents: 'none' }}>
      <span className="office-action-badge" aria-hidden="true" data-action={action ?? status} data-animate={animate}>
        <Icon name={icon} />
        {(action === 'Up' || action === 'Down') && <span>{t(label)}</span>}
      </span>
    </Html>
  );
}
