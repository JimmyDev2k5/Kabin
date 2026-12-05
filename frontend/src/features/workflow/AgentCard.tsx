import React from 'react';
import { agentStatusText, useText } from '../../i18n';
import type { TelemetryAgentState } from '../../types/kabin';

interface AgentCardProps {
  agent: TelemetryAgentState;
  selected: boolean;
  onSelect: (id: string) => void;
}

export const AgentCard: React.FC<AgentCardProps> = ({ agent, selected, onSelect }) => {
  const t = useText();
  const isBusy = agent.status === 'Thinking' || agent.status === 'Coding';

  return (
    <button
      type="button"
      aria-pressed={selected}
      onClick={() => onSelect(agent.agentId)}
      className={`w-full rounded-xl border p-3 text-left transition ${
        selected
          ? 'border-[var(--color-ring)] bg-[var(--color-card)] shadow-sm ring-2 ring-[var(--color-tint)]'
          : 'border-[var(--color-border)] bg-[var(--color-card)] hover:border-[var(--color-ring)]'
      }`}
    >
      <div className="flex items-center justify-between">
        <div className="flex items-center gap-2">
          <span
            className={`h-2 w-2 rounded-full ${
              isBusy
                ? 'animate-pulse bg-[var(--color-success)]'
                : agent.status === 'WaitingPermission'
                ? 'animate-pulse bg-[var(--color-warning)]'
                : agent.status === 'Error'
                ? 'bg-[var(--color-destructive)]'
                : 'bg-[var(--color-muted-foreground)]'
            }`}
          />
          <span className="font-mono text-xs font-semibold">{agent.agentId}</span>
        </div>
        <span className="rounded-md bg-[var(--color-tint)] px-1.5 py-0.5 text-[11px] font-medium text-[var(--color-primary)]">
          {agent.cliId}
        </span>
      </div>
      <div className="mt-2 flex items-center justify-between text-xs">
        <span className="font-medium">{t(agentStatusText[agent.status] ?? 'error')}</span>
        <span className="text-[var(--color-muted-foreground)]">{t('diffsCount', { count: agent.diffCount })}</span>
      </div>
      {agent.activeTool && (
        <p className="mt-1 truncate font-mono text-[11px] text-[var(--color-muted-foreground)]">{agent.activeTool}</p>
      )}
    </button>
  );
};
