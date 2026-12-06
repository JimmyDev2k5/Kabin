import { useKabinStore } from '../stores/useKabinStore';
import officeMark from '../assets/kabin-office-mark.webp';
import { useLanguage, useText } from '../i18n';
import { ChoiceSelect } from './ChoiceSelect';
import { Icon } from './Icon';

interface SidebarProps {
  onAddProject: () => void;
  onOpenCLIs: () => void;
  onNewConversation: () => void;
  pickingProject: boolean;
}

export function Sidebar({ onAddProject, onOpenCLIs, onNewConversation, pickingProject }: SidebarProps) {
  const t = useText();
  const locale = useLanguage((s) => s.locale);
  const setLocale = useLanguage((s) => s.setLocale);
  const sidebarOpen = useKabinStore((s) => s.sidebarOpen);
  const toggleSidebar = useKabinStore((s) => s.toggleSidebar);
  const projects = useKabinStore((s) => s.projects);
  const selectedProjectId = useKabinStore((s) => s.selectedProjectId);
  const selectProject = useKabinStore((s) => s.selectProject);
  const conversations = useKabinStore((s) => s.conversations);
  const activeConversationId = useKabinStore((s) => s.activeConversationId);
  const selectConversation = useKabinStore((s) => s.selectConversation);
  const readyCount = useKabinStore((s) => s.clis.filter((cli) => cli.status === 'Ready').length);
  const scan = useKabinStore((s) => s.agentScan);

  return (
    <aside className="sidebar" aria-label={t('workspaceSidebar')} data-collapsed={!sidebarOpen}>
      <div className="sidebar-brand">
        <span className="brand-mark"><img src={officeMark} alt="" width="36" height="36" /></span>
        <div className="sidebar-brand-text">
          <strong className="text-accent">Kabin</strong>
          <span>{t('agentWorkspace')}</span>
        </div>
        <button type="button" className="icon-button sidebar-toggle" onClick={toggleSidebar}
          aria-expanded={sidebarOpen} aria-controls="sidebar-content"
          aria-label={t(sidebarOpen ? 'collapseSidebar' : 'expandSidebar')} title={t('toggleSidebar')}>
          <Icon name="panel" />
        </button>
      </div>

      <button type="button" className="new-conversation" onClick={onNewConversation}
        aria-label={t('newConversation')} title={t('newConversation')}>
        <Icon name="plus" /><span>{t('newConversation')}</span>
      </button>

      <div id="sidebar-content" className="sidebar-content" hidden={!sidebarOpen}>
        <section aria-labelledby="projects-heading">
          <div className="sidebar-section-heading">
            <h2 id="projects-heading">{t('projects')}</h2>
            {projects.length > 0 && (
              <button type="button" className="icon-button" onClick={onAddProject}
                disabled={pickingProject} aria-label={t('addRepository')} title={t('addRepository')}>
                <Icon name="plus" />
              </button>
            )}
          </div>
          {projects.length === 0 ? (
            <button type="button" className="sidebar-add" onClick={onAddProject} disabled={pickingProject}>
              <Icon name="folder" /> {t('openRepository')}
            </button>
          ) : (
            <ul className="sidebar-list">
              {projects.map((project) => (
                <li key={project.id}>
                  <button type="button" className="sidebar-item" title={project.repoDir}
                    aria-current={selectedProjectId === project.id} onClick={() => selectProject(project.id)}>
                    <Icon name="folder" /><span className="truncate">{project.name}</span>
                  </button>
                </li>
              ))}
            </ul>
          )}
        </section>

        <section aria-labelledby="conversations-heading">
          <div className="sidebar-section-heading">
            <h2 id="conversations-heading">{t('conversations')}</h2>
          </div>
          {conversations.length === 0 ? (
            <p className="sidebar-empty">{t('noConversations')}</p>
          ) : (
            <ul className="sidebar-list">
              {conversations.map((conversation) => (
                <li key={conversation.id}>
                  <button type="button" className="sidebar-item" title={conversation.title}
                    aria-current={activeConversationId === conversation.id} onClick={() => selectConversation(conversation)}>
                    <Icon name="message" />
                    <span className="truncate">{conversation.title}</span>
                    {conversation.status === 'applied' && <span className="sidebar-applied">{t('applied')}</span>}
                  </button>
                </li>
              ))}
            </ul>
          )}
        </section>
      </div>

      <div className="sidebar-footer">
        <button type="button" className="sidebar-item sidebar-clis" onClick={onOpenCLIs}
          aria-label={scan === 'done' ? t('manageAgentsCount', { count: readyCount }) : t('manageAgents')} title={t('manageAgents')}>
          <Icon name="bot" />
          <span className="sidebar-cli-label">{t('manageAgents')}</span>
          {scan === 'done' && <span className="sidebar-cli-count"><i data-ready={readyCount > 0} />{t('readyCount', { count: readyCount })}</span>}
        </button>
        <div className="sidebar-language">
          <Icon name="language" /><span className="sidebar-language-text">{t('language')}</span>
          <ChoiceSelect label={t('language')} value={locale} sidebar compactLabel={sidebarOpen ? undefined : locale.toUpperCase()}
            options={[{ value: 'en', label: 'English', language: 'en' }, { value: 'vi', label: 'Tiếng Việt', language: 'vi' }]}
            onChange={(value) => setLocale(value === 'vi' ? 'vi' : 'en')} />
        </div>
      </div>
    </aside>
  );
}
