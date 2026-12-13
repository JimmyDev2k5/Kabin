import { useEffect, useState } from 'react';
import { useText } from '../i18n';
import type { AgentPromptOptions, DefaultACPConfig, PromptPreference, PromptSelector } from '../types/kabin';
import { Icon } from './Icon';

interface Props {
  open: boolean;
  agents: { id: string; name: string }[];
  preferences: Record<string, PromptPreference>;
  onPreference: (id: string, value: PromptPreference) => void;
  fetchOptions: (id: string, model: string) => Promise<AgentPromptOptions>;
  defaultAcp?: DefaultACPConfig | null;
  onSetDefault?: (cfg: DefaultACPConfig) => Promise<void> | void;
}

export function PromptOptionsPanel({ open, agents, preferences, onPreference, fetchOptions, defaultAcp, onSetDefault }: Props) {
  const t = useText();
  const [selected, setSelected] = useState(agents[0]?.id ?? '');
  const id = agents.some((agent) => agent.id === selected) ? selected : agents[0]?.id ?? '';
  const preference = preferences[id];
  const model = preference?.model ?? '';
  const [result, setResult] = useState<{ id: string; model: string; options?: AgentPromptOptions; stale?: boolean }>();
  const [refresh, setRefresh] = useState(0);
  const [savedDefault, setSavedDefault] = useState(false);
  const current = result?.id === id ? result : undefined;
  const busy = current?.model !== model;

  useEffect(() => {
    if (!open || !id) return;
    let cancelled = false;
    const load = async () => {
      try {
        const options = await fetchOptions(id, model);
        if (!cancelled) setResult({ id, model, options });
      } catch {
        if (cancelled) return;
        if (model) {
          try {
            const options = await fetchOptions(id, '');
            if (!cancelled) setResult({ id, model, options, stale: true });
            return;
          } catch { /* Show the loading error below. */ }
        }
        if (!cancelled) setResult({ id, model });
      }
    };
    void load();
    return () => { cancelled = true; };
  }, [open, id, model, refresh, fetchOptions]);

  const options = current?.options;
  const renderChoices = (label: string, selector: PromptSelector, value: string | undefined, kind: 'model' | 'effort') => (
    <fieldset className="prompt-setting-group" disabled={kind === 'effort' && (busy || current?.stale)}>
      <legend>{label}</legend>
      <div className={kind === 'model' ? 'prompt-model-list' : 'prompt-effort-list'}>
        {selector.choices.map((choice) => {
          const checked = choice.value === (value ?? selector.current);
          return <button key={choice.value} type="button" className="menu-row prompt-setting-choice" aria-pressed={checked}
            onClick={() => {
              if (kind === 'model' && choice.value === preference?.model && !current?.stale) return;
              onPreference(id, kind === 'model' ? { model: choice.value, modelName: choice.name }
                : { ...preference, effort: choice.value, effortName: choice.name });
            }}>
            <span>{choice.name}</span>{checked && <Icon name="check" />}
          </button>;
        })}
      </div>
    </fieldset>
  );

  return <div id="composer-models" className="composer-popover prompt-model-popover menu-surface"
    hidden={!open} {...(!open ? { inert: '' } : {})} role="group" aria-label={t('modelAndEffort')}>
    <h2><span className="text-accent">{t('modelAndEffort')}</span></h2>
    {agents.length > 1 && <div className="prompt-effort-list" role="group" aria-label={t('chooseAgent')}>
      {agents.map((agent) => <button type="button" key={agent.id} className="menu-row prompt-setting-choice"
        aria-pressed={agent.id === id} onClick={() => setSelected(agent.id)}>{agent.name}</button>)}
    </div>}
    {busy && <p role="status">{t('loadingModelOptions')}</p>}
    {!busy && !options && <p role="status">{t('modelOptionsError')} <button type="button" className="cli-info"
      onClick={() => { setResult(undefined); setRefresh((value) => value + 1); }}>{t('retry')}</button></p>}
    {!busy && options && !options.model && !options.effort && <p>{t('modelOptionsUnavailable')}</p>}
    {current?.stale && !busy && <p role="status">{t('modelChoiceUnavailable')}</p>}
    {options?.model && renderChoices(t('model'), options.model, preference?.model, 'model')}
    {options?.effort && renderChoices(t('reasoningEffort'), options.effort, preference?.effort, 'effort')}
    {id && onSetDefault && (
      <div className="prompt-setting-footer" style={{ marginTop: 8, paddingTop: 8, borderTop: '1px solid var(--border-subtle, rgba(0,0,0,0.08))' }}>
        <button
          type="button"
          className="menu-row prompt-setting-choice"
          aria-pressed={defaultAcp?.cliId === id && (defaultAcp.model ?? '') === (preference?.model ?? options?.model?.current ?? '') && (defaultAcp.effort ?? '') === (preference?.effort ?? options?.effort?.current ?? '')}
          onClick={() => {
            const cfg: DefaultACPConfig = {
              cliId: id,
              model: preference?.model ?? options?.model?.current ?? '',
              effort: preference?.effort ?? options?.effort?.current ?? '',
            };
            void Promise.resolve(onSetDefault(cfg)).then(() => {
              setSavedDefault(true);
              window.setTimeout(() => setSavedDefault(false), 2000);
            });
          }}
        >
          <span>{savedDefault ? t('defaultSaved') : t('setAsDefault')}</span>
          {(savedDefault || (defaultAcp?.cliId === id && (defaultAcp.model ?? '') === (preference?.model ?? options?.model?.current ?? '') && (defaultAcp.effort ?? '') === (preference?.effort ?? options?.effort?.current ?? ''))) && <Icon name="check" />}
        </button>
      </div>
    )}
  </div>;
}
