import React from 'react';
import { useKabinStore } from '../../stores/useKabinStore';

export const ChatPanel: React.FC = () => {
  const selectedAgentId = useKabinStore((s) => s.selectedAgentId);
  const streamsByAgent = useKabinStore((s) => s.streamsByAgent);
  const agentsById = useKabinStore((s) => s.agentsById);

  if (!selectedAgentId) {
    return (
      <div className="flex h-full items-center justify-center text-sm text-slate-500">
        Select an agent to inspect its live stream.
      </div>
    );
  }

  const agent = agentsById[selectedAgentId];
  const items = streamsByAgent[selectedAgentId] ?? [];

  return (
    <div className="flex h-full flex-col border-r border-slate-800 bg-slate-950">
      <div className="flex items-center justify-between border-b border-slate-800 px-4 py-2.5">
        <div>
          <span className="font-mono text-sm font-semibold text-slate-100">{selectedAgentId}</span>
          {agent && (
            <span className="ml-2 text-xs text-slate-400">
              {agent.cliId} • {agent.status}
            </span>
          )}
        </div>
      </div>

      <div className="flex-1 space-y-2 overflow-auto p-4 font-mono text-xs">
        {items.length === 0 ? (
          <p className="text-slate-500">Waiting for stream events...</p>
        ) : (
          items.map((item) => (
            <div
              key={item.seq}
              className="rounded border border-slate-800 bg-slate-900/70 p-2.5 text-slate-200"
            >
              <div className="mb-1 flex items-center justify-between text-[10px] text-slate-500">
                <span>{item.kind}</span>
                <span>#{item.seq}</span>
              </div>
              <pre className="whitespace-pre-wrap break-words">{item.payloadJson}</pre>
            </div>
          ))
        )}
      </div>
    </div>
  );
};
