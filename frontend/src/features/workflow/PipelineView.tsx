import React from 'react';
import { useText } from '../../i18n';
import { useKabinStore } from '../../stores/useKabinStore';
import { AgentCard } from './AgentCard';

export const PipelineView: React.FC = () => {
  const t = useText();
  const runStatus = useKabinStore((s) => s.runStatus);
  const agentsById = useKabinStore((s) => s.agentsById);
  const overlappingFiles = useKabinStore((s) => s.overlappingFiles);
  const selectedAgentId = useKabinStore((s) => s.selectedAgentId);
  const setSelectedAgentId = useKabinStore((s) => s.setSelectedAgentId);

  const agents = Object.values(agentsById);

  return (
    <div className="workspace-detail">
      <div className="detail-intro">
        <h1 className="text-accent">{t('runPipeline')}</h1>
        <p>{t('pipelineDescription')}</p>
      </div>
      <div className="pipeline-grid">
        {/* Stage 1: Fan-Out */}
        <div className="pipeline-step animate-kabin-enter">
          <h2>{t('prepareWorktrees')}</h2>
          <p>{t('prepareDescription')}</p>
        </div>

        {/* Stage 2: Parallel Workers */}
        <div className="pipeline-step animate-kabin-enter">
          <div className="flex items-center justify-between">
            <h2>{t('agentWork')} <small>{agents.length}</small></h2>
          </div>
          {agents.length === 0 ? (
            <p>{t(runStatus === 'Idle' ? 'startRun' : 'waitingWorkstations')}</p>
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
        <div className="pipeline-step animate-kabin-enter">
          <h2>{t('reviewChanges')}</h2>
          {overlappingFiles.length > 0 ? (
            <div className="mt-2 rounded-xl border border-amber-300 bg-amber-50 p-2.5 text-xs text-amber-900">
              <div className="font-semibold">{t('overlapsCount', { count: overlappingFiles.length })}</div>
              <ul className="mt-1 list-disc pl-4 font-mono">
                {overlappingFiles.map((f) => (
                  <li key={f}>{f}</li>
                ))}
              </ul>
            </div>
          ) : (
            <p>{t('reviewBeforeApply')}</p>
          )}
        </div>
      </div>
    </div>
  );
};
