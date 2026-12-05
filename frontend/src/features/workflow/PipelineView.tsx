import React from 'react';
import { useKabinStore } from '../../stores/useKabinStore';
import { AgentCard } from './AgentCard';

export const PipelineView: React.FC = () => {
  const runStatus = useKabinStore((s) => s.runStatus);
  const agentsById = useKabinStore((s) => s.agentsById);
  const overlappingFiles = useKabinStore((s) => s.overlappingFiles);
  const selectedAgentId = useKabinStore((s) => s.selectedAgentId);
  const setSelectedAgentId = useKabinStore((s) => s.setSelectedAgentId);

  const agents = Object.values(agentsById);

  return (
    <div className="flex h-full flex-col gap-6 overflow-auto p-6">
      <div className="grid grid-cols-1 items-center gap-6 md:grid-cols-3">
        {/* Stage 1: Fan-Out */}
        <div className="rounded-xl border border-slate-800 bg-slate-900 p-4">
          <div className="text-xs uppercase tracking-wider text-slate-500">Stage 1</div>
          <div className="mt-1 text-base font-semibold text-slate-100">Base Snapshot &amp; Fan-Out</div>
          <p className="mt-1 text-xs text-slate-400">
            Captures working tree into <code>refs/kabin/base</code> and creates isolated worktrees.
          </p>
        </div>

        {/* Stage 2: Parallel Workers */}
        <div className="space-y-3 rounded-xl border border-slate-800 bg-slate-900/40 p-4">
          <div className="flex items-center justify-between">
            <span className="text-xs uppercase tracking-wider text-slate-500">
              Stage 2 • Parallel Workers ({agents.length})
            </span>
            <span className="font-mono text-xs text-sky-400">{runStatus}</span>
          </div>
          {agents.length === 0 ? (
            <p className="text-xs text-slate-500">No workers running.</p>
          ) : (
            <div className="space-y-2">
              {agents.map((agent) => (
                <AgentCard
                  key={agent.agentId}
                  agent={agent}
                  selected={selectedAgentId === agent.agentId}
                  onSelect={setSelectedAgentId}
                />
              ))}
            </div>
          )}
        </div>

        {/* Stage 3: Fan-In Overlap Check */}
        <div className="rounded-xl border border-slate-800 bg-slate-900 p-4">
          <div className="text-xs uppercase tracking-wider text-slate-500">Stage 3</div>
          <div className="mt-1 text-base font-semibold text-slate-100">
            Overlap Check &amp; Manual Apply
          </div>
          {overlappingFiles.length > 0 ? (
            <div className="mt-2 rounded border border-amber-500/40 bg-amber-950/40 p-2 text-xs text-amber-200">
              <div className="font-semibold">Overlapping files ({overlappingFiles.length}):</div>
              <ul className="mt-1 list-disc pl-4 font-mono">
                {overlappingFiles.map((f) => (
                  <li key={f}>{f}</li>
                ))}
              </ul>
            </div>
          ) : (
            <p className="mt-1 text-xs text-slate-400">
              Review per-worker diffs in Audit Dashboard before applying to target branch.
            </p>
          )}
        </div>
      </div>
    </div>
  );
};
