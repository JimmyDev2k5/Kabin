import { useRef, useState } from 'react';
import { Icon, type IconName } from '../../components/Icon';
import { availabilityText, useText, type Message } from '../../i18n';
import type { AgentColor, AgentProfile, CLIStatus, OfficeAgentProfile } from '../../types/kabin';
import { agentColors, type AgentProfilesState } from './useAgentProfiles';
import './agentProfiles.css';

const colors: Record<AgentColor, Message> = {
  mint: 'profileMint', sky: 'profileSky', violet: 'profileViolet', amber: 'profileAmber',
};
const templates: { role: Message; instructions: Message; icon: IconName; color: AgentColor }[] = [
  { role: 'profileWriter', instructions: 'profileWriterInstructions', icon: 'file', color: 'mint' },
  { role: 'profileAuditor', instructions: 'profileAuditorInstructions', icon: 'shield', color: 'violet' },
  { role: 'profileResearcher', instructions: 'profileResearcherInstructions', icon: 'search', color: 'sky' },
];
const emptyProfile: AgentProfile = { id: '', name: '', role: '', cliId: '', instructions: '', color: 'mint' };

interface Props {
  agents: AgentProfilesState;
  roomName?: string;
  clis: CLIStatus[];
  canChat: boolean;
  initial?: OfficeAgentProfile;
  onConnections: () => void;
  onOffice: () => void;
  onChat: (profile: AgentProfile) => void;
}

export function AgentProfilesView({ agents, roomName, clis, canChat, initial, onConnections, onOffice, onChat }: Props) {
  const t = useText();
  const [profile, setProfile] = useState(initial?.profile ?? emptyProfile);
  const [assigned, setAssigned] = useState(initial?.assigned ?? true);
  const [busy, setBusy] = useState<string>();
  const [notice, setNotice] = useState<{ label: Message; failed?: boolean }>();
  const nameField = useRef<HTMLInputElement>(null);
  const operation = useRef(false);
  const provider = profile.cliId || clis.find((cli) => cli.id === 'agy' && cli.status === 'Ready')?.id ||
    clis.find((cli) => cli.status === 'Ready')?.id || '';
  const office = roomName || t('profileOfficeDefault');
  const members = agents.items?.filter((item) => item.assigned).length ?? 0;
  const list = agents.items?.slice().sort((a, b) => Number(b.assigned) - Number(a.assigned));

  const choose = (item?: OfficeAgentProfile) => {
    setProfile(item?.profile ?? emptyProfile);
    setAssigned(item?.assigned ?? true);
    setNotice(undefined);
    nameField.current?.focus();
  };
  const change = <K extends keyof AgentProfile>(key: K, value: AgentProfile[K]) =>
    setProfile((previous) => ({ ...previous, [key]: value }));

  const save = async () => {
    if (operation.current) return;
    operation.current = true;
    setBusy('form');
    setNotice(undefined);
    try {
      const saved = await agents.save({ ...profile, cliId: provider }, assigned);
      setProfile(saved.profile);
      setNotice({ label: 'profileSaved' });
    } catch {
      setNotice({ label: 'profileSaveFailed', failed: true });
    } finally {
      operation.current = false;
      setBusy(undefined);
    }
  };

  const assign = async (item: OfficeAgentProfile) => {
    if (operation.current) return;
    operation.current = true;
    setBusy(item.profile.id);
    setNotice(undefined);
    try {
      await agents.assign(item);
      if (profile.id === item.profile.id) setAssigned(!item.assigned);
      setNotice({ label: item.assigned ? 'profileLeft' : 'profileJoined' });
    } catch {
      setNotice({ label: 'profileAssignmentFailed', failed: true });
    } finally {
      operation.current = false;
      setBusy(undefined);
    }
  };

  return (
    <section className="workspace-detail profiles-page" aria-labelledby="profiles-title">
      <header className="detail-intro profiles-heading">
        <div>
          <h1 id="profiles-title">{t('manageAgents')}</h1>
          <p>{t('profilesDescription')}</p>
        </div>
        <div className="profile-actions">
          <button type="button" className="profile-button" onClick={onConnections}>
            <Icon name="terminal" />{t('profileConnections')}
          </button>
          <button type="button" className="profile-button primary" disabled={Boolean(busy)} onClick={() => choose()}>
            <Icon name="plus" />{t('profileNew')}
          </button>
        </div>
      </header>
      <div className="profile-office">
        <div className="profile-avatar"><Icon name="cube" /></div>
        <div>
          <strong>{office}</strong>
          {agents.items && <p>{t('profileAssignedCount', { count: members })}</p>}
        </div>
        <button type="button" className="profile-button" onClick={onOffice}>{t('profileOpenOffice')}<Icon name="arrowRight" /></button>
      </div>
      {notice && <p className="profile-notice" role={notice.failed ? 'alert' : 'status'} data-failed={notice.failed}>{t(notice.label)}</p>}
      <div className="profiles-layout">
        <section className="profiles-list" aria-labelledby="profile-list-title">
          <h2 id="profile-list-title">{t('profileList')}</h2>
          {agents.failed ? (
            <div className="profile-empty" role="alert">
              <p>{t('profileReadFailed')}</p>
              <button type="button" className="profile-button" onClick={agents.reload}>{t('retry')}</button>
            </div>
          ) : !list ? (
            <p role="status" className="profile-empty">{t('profileLoading')}</p>
          ) : !list.length ? (
            <div className="profile-empty">
              <div className="profile-avatar"><Icon name="bot" /></div>
              <h3>{t('profileEmptyTitle')}</h3>
              <p>{t('profileEmpty')}</p>
            </div>
          ) : (
            <ul className="profile-roster">
              {list.map((item) => {
                const { profile: person } = item;
                const cli = clis.find((value) => value.id === person.cliId);
                return <li className="profile-card" data-selected={profile.id === person.id} key={person.id}>
                  <div className="profile-avatar" style={{ backgroundColor: agentColors[person.color] }}><Icon name="bot" /></div>
                  <div className="profile-card-copy">
                    <h3>{person.name}</h3>
                    <p>{person.role}</p>
                    <span className="profile-connection">{cli?.name ?? person.cliId}{cli ? ` · ${t(availabilityText[cli.status])}` : ''}</span>
                  </div>
                  {item.assigned && <span className="profile-assigned"><Icon name="check" />{t('profileInOffice')}</span>}
                  <div className="profile-actions">
                    <button type="button" className="profile-button" disabled={Boolean(busy)} onClick={() => choose(item)}>
                      <Icon name="settings" />{t('profileEditTitle')}
                    </button>
                    <button type="button" className="profile-button" aria-busy={busy === person.id}
                      disabled={Boolean(busy)} onClick={() => void assign(item)}>
                      <Icon name={item.assigned ? 'close' : 'plus'} />{t(item.assigned ? 'profileLeave' : 'profileJoin')}
                    </button>
                    <button type="button" className="profile-button" disabled={Boolean(busy) || !canChat || cli?.status !== 'Ready'}
                      title={!canChat ? t('repositoryRequired') : undefined} onClick={() => onChat(person)}>
                      <Icon name="message" />{t('profileUseInChat')}
                    </button>
                  </div>
                </li>;
              })}
            </ul>
          )}
        </section>
        <form className="profile-editor" onSubmit={(event) => { event.preventDefault(); void save(); }}>
          <h2>{t(profile.id ? 'profileEditTitle' : 'profileNew')}</h2>
          {!profile.id && <div className="profile-templates">
            <p>{t('profileTemplates')}</p>
            <div className="profile-actions">
              {templates.map((template) => <button type="button" key={template.role} className="profile-button"
                disabled={Boolean(busy)} onClick={() => {
                  const role = t(template.role);
                  setProfile((previous) => ({
                    ...previous, name: role, role, instructions: t(template.instructions), color: template.color,
                  }));
                }}><Icon name={template.icon} />{t(template.role)}</button>)}
            </div>
          </div>}
          <fieldset disabled={Boolean(busy)}>
            <label className="profile-field">{t('profileName')}
              <input ref={nameField} required maxLength={56} value={profile.name} onChange={(event) => change('name', event.target.value)} />
            </label>
            <label className="profile-field">{t('profileRole')}
              <input required maxLength={80} value={profile.role} onChange={(event) => change('role', event.target.value)} />
            </label>
            <label className="profile-field">{t('profileProvider')}
              <select required value={provider} onChange={(event) => change('cliId', event.target.value)}>
                <option value="" disabled>{t('profileChooseProvider')}</option>
                {provider && !clis.some((cli) => cli.id === provider) && <option value={provider}>{provider}</option>}
                {clis.map((cli) => <option key={cli.id} value={cli.id}>{cli.name} · {t(availabilityText[cli.status])}</option>)}
              </select>
            </label>
            <div className="profile-field">
              <label htmlFor="profile-instructions">{t('profileInstructions')}</label>
              <textarea id="profile-instructions" rows={4} maxLength={4000} value={profile.instructions} aria-describedby="profile-instructions-help"
                onChange={(event) => change('instructions', event.target.value)} />
              <span id="profile-instructions-help">{t('profileInstructionsHint')}</span>
            </div>
            <fieldset className="profile-colors">
              <legend>{t('profileColor')}</legend>
              {(Object.keys(colors) as AgentColor[]).map((color) => <label key={color} title={t(colors[color])}>
                <input type="radio" name="profile-color" checked={profile.color === color} onChange={() => change('color', color)} />
                <span style={{ backgroundColor: agentColors[color] }}><Icon name="check" /></span>
                <span className="sr-only">{t(colors[color])}</span>
              </label>)}
            </fieldset>
            <label className="profile-room-choice">
              <input type="checkbox" checked={assigned} onChange={(event) => setAssigned(event.target.checked)} />
              <span>{t('profileJoin')} · {office}</span>
            </label>
          </fieldset>
          <button type="submit" className="profile-button primary" disabled={Boolean(busy) || !agents.items || !provider || !profile.name.trim() || !profile.role.trim()}>
            <Icon name="check" />{t(busy === 'form' ? 'profileSaving' : 'profileSave')}
          </button>
        </form>
      </div>
    </section>
  );
}
