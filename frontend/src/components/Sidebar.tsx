import { useId, useState } from 'react';
import { useKabinStore } from '../stores/useKabinStore';
import officeMark from '../assets/kabin-office-mark.webp';
import { useLanguage, useText } from '../i18n';
import { ChoiceSelect } from './ChoiceSelect';
import { ConversationTitle, measureConversationTitle } from './ConversationTitle';
import { Icon } from './Icon';
import { MotionDisclosure } from './MotionDisclosure';

interface SidebarProps {
  onAddProject: () => void;
  onOpenCLIs: () => void;
  onNewConversation: (projectId?: string | null) => void;
  onDeleteConversation: (conversationId: string) => void;
  onClearAllChats: () => void;
  pickingProject: boolean;
}

export function Sidebar({
  onAddProject,
  onOpenCLIs,
  onNewConversation,
  onDeleteConversation,
  onClearAllChats,
  pickingProject,
}: SidebarProps) {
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
  const groupId = useId();
  const [expandedProjects, setExpandedProjects] = useState<Record<string, boolean>>({});

  const startConversation = (projectId: string | null) => {
    if (projectId) setExpandedProjects((expanded) => ({ ...expanded, [projectId]: true }));
    onNewConversation(projectId);
  };

  const generalSessions = conversations.filter((conversation) => !conversation.projectId);

  const renderConversationRow = (conversation: (typeof conversations)[number]) => (
    <li key={conversation.id} className="sidebar-conversation-row">
      <button type="button" className="sidebar-item" title={conversation.title}
        aria-current={activeConversationId === conversation.id} onClick={() => selectConversation(conversation)}
        onPointerEnter={measureConversationTitle} onFocus={measureConversationTitle}>
        <Icon name="message" />
        <ConversationTitle title={conversation.title} />
        {conversation.status === 'applied' && <span className="sidebar-applied">{t('applied')}</span>}
      </button>
      <button type="button" className="icon-button sidebar-conversation-delete"
        aria-label={t('deleteConversation')} title={t('deleteConversation')}
        onClick={() => onDeleteConversation(conversation.id)}>
        <Icon name="trash" />
      </button>
    </li>
  );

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

      <button type="button" className="new-conversation" onClick={() => startConversation(selectedProjectId)}
        aria-label={t('newConversation')} title={t('newConversation')}>
        <Icon name="plus" /><span>{t('newConversation')}</span>
      </button>

      <div id="sidebar-content" className="sidebar-content" hidden={!sidebarOpen}>
        <section aria-labelledby="general-chat-heading">
          <div className="sidebar-section-heading">
            <h2 id="general-chat-heading">{t('generalChat')}</h2>
            <div className="sidebar-section-actions">
              {conversations.length > 0 && (
                <button type="button" className="icon-button" onClick={onClearAllChats}
                  aria-label={t('clearAllChats')} title={t('clearAllChats')}>
                  <Icon name="trash" />
                </button>
              )}
              <button type="button" className="icon-button" onClick={() => startConversation(null)}
                aria-label={t('generalChat')} title={t('generalChat')}>
                <Icon name="plus" />
              </button>
            </div>
          </div>
          {generalSessions.length === 0 ? <p className="sidebar-empty">{t('noConversations')}</p> : (
            <ul className="sidebar-list" aria-label={t('generalChat')}>
              {generalSessions.map(renderConversationRow)}
            </ul>
          )}
        </section>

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
              {projects.map((project) => {
                const selected = selectedProjectId === project.id;
                const expanded = expandedProjects[project.id] ?? selected;
                const sessions = conversations.filter((conversation) => conversation.projectId === project.id);
                const controls = `${groupId}-${project.id}`;
                return (
                  <li key={project.id} className="sidebar-project">
                    <div className="sidebar-project-row" data-selected={selected}>
                      <button type="button" className="sidebar-item sidebar-project-toggle" title={project.repoDir}
                        aria-expanded={expanded} aria-controls={controls} aria-current={selected}
                        onClick={() => {
                          setExpandedProjects((state) => ({ ...state, [project.id]: !expanded }));
                          if (!expanded) selectProject(project.id);
                        }}>
                        <Icon name="chevron" /><Icon name="folder" /><span className="truncate">{project.name}</span>
                      </button>
                      <button type="button" className="icon-button sidebar-project-new"
                        aria-label={t('newProjectConversation', { project: project.name })}
                        title={t('newProjectConversation', { project: project.name })}
                        onClick={() => startConversation(project.id)}><Icon name="plus" /></button>
                    </div>
                    <MotionDisclosure id={controls} open={expanded} className="sidebar-project-conversations">
                      {sessions.length === 0 ? <p className="sidebar-empty">{t('noConversations')}</p> : (
                        <ul className="sidebar-list" aria-label={t('projectConversations', { project: project.name })}>
                          {sessions.map(renderConversationRow)}
                        </ul>
                      )}
                    </MotionDisclosure>
                  </li>
                );
              })}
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
