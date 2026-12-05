import React from 'react';
import type { TelemetryAgentState } from '../../types/kabin';

interface AgentCardProps {
  agent: TelemetryAgentState;
  selected: boolean;
  onSelect: (id: string) => void;
}

export const AgentCard: React.FC<AgentCardProps> = ({ agent, selected, onSelect }) => {
  return (
    <button
      onClick={() => onSelect(agent.agentId)}
      className={`w-full rounded-lg border p-3 text-left transition ${
        selected
          ? 'border-sky-500 bg-slate-900 ring-1 ring-sky-500/40'
          : 'border-slate-800 bg-slate-900/60 hover:border-slate-700'
      }`}
    >
      <div className="flex items-center justify-between">
        <span className="font-mono text-xs font-semibold text-slate-100">{agent.agentId}</span>
        <span className="rounded bg-slate-800 px-1.5 py-0.5 text-[11px] text-slate-300">
          {agent.cliId}
        </span>
      </div>
      <div className="mt-2 flex items-center justify-between text-xs">
        <span className="text-slate-300">{agent.status}</span>
        <span className="text-slate-400">{agent.diffCount} diffs</span>
      </div>
      {agent.activeTool && (
        <p className="mt-1 truncate font-mono text-[11px] text-slate-500">{agent.activeTool}</p>
      )}
    </button>
  );
};
