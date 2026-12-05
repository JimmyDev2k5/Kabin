import { ChoiceSelect } from '../../components/ChoiceSelect';
import { Icon } from '../../components/Icon';
import { agentStatusText, useText } from '../../i18n';
import { useKabinStore } from '../../stores/useKabinStore';

export function ChatPanel({ onClose }: { onClose: () => void }) {
  const t = useText();
  const selectedAgentId = useKabinStore((s) => s.selectedAgentId);
  const streamsByAgent = useKabinStore((s) => s.streamsByAgent);
  const agentsById = useKabinStore((s) => s.agentsById);
  const setSelectedAgentId = useKabinStore((s) => s.setSelectedAgentId);

  const agents = Object.values(agentsById);
  const items = selectedAgentId ? streamsByAgent[selectedAgentId] ?? [] : [];

  return (
    <aside id="activity-drawer" className="activity-drawer" aria-label={t('agentActivity')}
      onKeyDown={(event) => { if (event.key === 'Escape') onClose(); }}>
      <div className="drawer-header">
        <h2><Icon name="activity" /> {t('agentActivity')}</h2>
        <button type="button" onClick={onClose} aria-label={t('closeActivity')} className="icon-button">
          <Icon name="close" />
        </button>
      </div>
      {agents.length > 0 && (
        <div className="drawer-filter">
          <span>{t('workstation')}</span>
          <ChoiceSelect label={t('workstation')} placeholder={t('chooseAgent')}
            value={agents.some((agent) => agent.agentId === selectedAgentId) ? selectedAgentId ?? '' : ''}
            options={agents.map((agent) => ({
              value: agent.agentId, label: agent.agentId, detail: t(agentStatusText[agent.status] ?? 'error'),
            }))}
            onChange={setSelectedAgentId} />
        </div>
      )}

      <div className="drawer-feed">
        {items.length === 0 ? (
          <div className="drawer-empty">
            <Icon name="terminal" />
            <strong>{t(agents.length === 0 ? 'noActivity' : 'waitingOutput')}</strong>
            <p>{t(agents.length === 0 ? 'seeOutput' : 'streamOutput')}</p>
          </div>
        ) : (
          items.map((item) => (
            <div key={item.seq} className="drawer-event">
              <div>
                <strong>{item.kind}</strong>
                <span>#{item.seq}</span>
              </div>
              <pre>{item.payloadJson}</pre>
            </div>
          ))
        )}
      </div>
    </aside>
  );
}
