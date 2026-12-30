import { ScanLine } from 'lucide-react';
import { useCallback, useEffect, useId, useRef, useState } from 'react';
import { useKabinStore } from '../stores/useKabinStore';
import kabinLogo from '../assets/kabin-liquid.png';
import { ComputerMark } from '../features/computer-use/ComputerMark';
import { useLanguage, useText } from '../i18n';
import type { ConversationRecord } from '../types/kabin';
import { ChoiceSelect } from './ChoiceSelect';
import type { DeleteTarget } from './DeleteChatDialog';
import { ConversationTitle, measureConversationTitle } from './ConversationTitle';
import { Icon, type IconName } from './Icon';
import { MotionDisclosure } from './MotionDisclosure';

interface SidebarProps {
  onAddProject: () => void;
  onOpenCLIs: () => void;
  onComputerSettings: () => void;
  onNewConversation: (projectId?: string | null) => void;
  onRequestDelete: (target: DeleteTarget) => void;
  pickingProject: boolean;
}

function sessionMetaIcon(conversation: ConversationRecord): IconName {
  if (conversation.mode === 'fanout') return 'branch';
  try {
    const ids = JSON.parse(conversation.cliIdsJson || '[]');
    if (Array.isArray(ids) && ids.includes('browser')) return 'globe';
  } catch {
    // Ignore malformed CLI list.
  }
  if (/(?:^| · )[a-z0-9.-]+\.[a-z]{2,}(:\d+)?$/i.test(conversation.title.trim())) return 'globe';
  if (conversation.agentProfile || (conversation.cliIdsJson && conversation.cliIdsJson !== '[]')) return 'bot';
  return 'message';
}

function formatCreatedFull(ms: number, locale: 'en' | 'vi'): string {
  if (!ms) return '';
  return new Date(ms).toLocaleString(locale === 'vi' ? 'vi-VN' : 'en-US');
}

export function Sidebar({
  onAddProject,
  onOpenCLIs,
  onComputerSettings,
  onNewConversation,
  onRequestDelete,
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

  const [searchOpen, setSearchOpen] = useState(false);
  const [query, setQuery] = useState('');
  const search = useRef<HTMLInputElement>(null);
  const searchButton = useRef<HTMLButtonElement>(null);
  const options = useRef<HTMLDetailsElement>(null);
  const keyword = query.trim().toLowerCase();
  const matches = keyword ? conversations.filter(chat => chat.title.toLowerCase().includes(keyword)) : [];
  const generalSessions = conversations.filter(chat => !chat.projectId);
  const activeProject = projects.find(project => project.id === selectedProjectId);

  const openSearch = useCallback(() => {
    if (!sidebarOpen) toggleSidebar();
    setSearchOpen(true);
    requestAnimationFrame(() => search.current?.select());
  }, [sidebarOpen, toggleSidebar]);

  useEffect(() => {
    const shortcut = (event: KeyboardEvent) => {
      if (!(event.ctrlKey || event.metaKey) || event.key.toLowerCase() !== 'k' || event.defaultPrevented) return;
      event.preventDefault();
      openSearch();
    };
    window.addEventListener('keydown', shortcut);
    return () => window.removeEventListener('keydown', shortcut);
  }, [openSearch]);

  useEffect(() => {
    if (!sidebarOpen) {
      setSearchOpen(false);
      setQuery('');
      if (options.current) options.current.open = false;
    }
  }, [sidebarOpen]);

  const closeSearch = () => {
    setQuery('');
    setSearchOpen(false);
    searchButton.current?.focus();
  };

  const closeOverlay = () => {
    if (searchOpen) closeSearch();
    if (options.current) options.current.open = false;
    if (sidebarOpen && window.matchMedia('(max-width: 580px)').matches) toggleSidebar();
  };

  const openChat = (chat: ConversationRecord) => {
    closeOverlay();
    if (chat.projectId) setExpandedProjects(state => ({ ...state, [chat.projectId]: true }));
    selectConversation(chat);
  };

  const startConversation = (projectId: string | null) => {
    closeOverlay();
    if (projectId) setExpandedProjects((expanded) => ({ ...expanded, [projectId]: true }));
    onNewConversation(projectId);
  };

  const renderConversationRow = (conversation: ConversationRecord) => {
    const metaIcon = sessionMetaIcon(conversation);
    const createdFull = formatCreatedFull(conversation.createdAt, locale);
    return (
      <li key={conversation.id} className="sidebar-conversation-row">
        <button type="button" className="sidebar-item" title={createdFull ? `${conversation.title}\n${createdFull}` : conversation.title}
          aria-current={activeConversationId === conversation.id} onClick={() => openChat(conversation)}
          onPointerEnter={measureConversationTitle} onFocus={measureConversationTitle}>
           {conversation.id.startsWith('conv-screen-') ? <ScanLine size={17} aria-label="Screen AI" role="img" /> : <Icon name={metaIcon} />}
          <ConversationTitle title={conversation.title} />
          {conversation.status === 'applied' && <span className="sidebar-applied">{t('applied')}</span>}
        </button>
        <div className="sidebar-conversation-actions">
          <button type="button" className="icon-button sidebar-conversation-delete"
            aria-label={t('deleteConversation')} title={t('deleteConversation')}
            aria-haspopup="dialog" onClick={() => onRequestDelete({ kind: 'one', chat: conversation })}>
            <Icon name="trash" />
          </button>
        </div>
      </li>
    );
  };

  return (
    <aside className="sidebar" aria-label={t('workspaceSidebar')} data-collapsed={!sidebarOpen}>
      <div className="sidebar-brand">
        <img className="brand-mark" src={kabinLogo} alt="" width={39} height={39} />
        <div className="sidebar-brand-text">
          <strong className="text-accent">Kabin</strong>
        </div>
        <button type="button" className="icon-button sidebar-toggle" onClick={toggleSidebar}
          aria-expanded={sidebarOpen} aria-controls="sidebar-content"
          aria-label={t(sidebarOpen ? 'collapseSidebar' : 'expandSidebar')} title={t('toggleSidebar')}>
          <Icon name="panel" />
        </button>
      </div>

      <div className="sidebar-tools">
        <button type="button" className="new-conversation" onClick={() => startConversation(selectedProjectId)}
          title={activeProject ? t('newProjectConversation', { project: activeProject.name }) : t('newGeneralChat')}
          aria-label={t('newChat')}>
          <Icon name="compose" /><span>{t('newChat')}</span>
        </button>
        <button ref={searchButton} type="button" className="icon-button search-toggle"
          title={t('findChats') + ' (Ctrl+K)'} aria-label={t('findChats')} aria-keyshortcuts="Control+k Meta+k"
          aria-expanded={sidebarOpen && searchOpen} aria-controls="sidebar-search" onClick={searchOpen ? closeSearch : openSearch}>
          <Icon name="search" />
        </button>
      </div>
      <div id="sidebar-search" className="chat-search" hidden={!sidebarOpen || !searchOpen}>
        <Icon name="search" />
        <input ref={search} type="search" aria-label={t('findChats')} placeholder={t('findChats')} value={query}
          onChange={event => setQuery(event.target.value)}
          onKeyDown={event => {
            if (event.nativeEvent.isComposing) return;
            if (event.key === 'Escape') closeSearch();
            if (event.key === 'Enter' && matches.length === 1) {
              event.preventDefault();
              openChat(matches[0]);
            }
          }} />
        <button type="button" className="icon-button" onClick={closeSearch}
          aria-label={t('closeSearch')} title={t('closeSearch')}><Icon name="close" /></button>
      </div>
      <div id="sidebar-content" className="sidebar-content" hidden={!sidebarOpen}>
        {keyword ? (matches.length ?
          <ul className="sidebar-list" aria-label={t('findChats')}>{matches.map(renderConversationRow)}</ul>
          : <p className="sidebar-empty" role="status">{t('noChatMatches')}</p>
        ) : <>
          <section aria-labelledby="projects-heading">
            <div className="sidebar-section-heading">
              <h2 id="projects-heading">{t('projects')}</h2>
              {projects.length > 0 && (
                <button type="button" className="icon-button" onClick={onAddProject}
                  disabled={pickingProject} aria-label={t('addRepository')} title={t('addRepository')}>
                  <Icon name="folderPlus" />
                </button>
              )}
            </div>
            {projects.length === 0 ? (
              <button type="button" className="sidebar-add" onClick={onAddProject} disabled={pickingProject}>
                <Icon name="folderPlus" /> {t('openRepository')}
              </button>
            ) : (
              <ul className="sidebar-list">
                {projects.map((project) => {
                  const selected = selectedProjectId === project.id;
                  const sessions = conversations.filter(chat => chat.projectId === project.id);
                  const expanded = expandedProjects[project.id] ?? selected;
                  const controls = sessions.length ? `${groupId}-${project.id}` : undefined;
                  const newLabel = t('newProjectConversation', { project: project.name });
                  return (
                    <li key={project.id} className="sidebar-project">
                      <div className="sidebar-project-row" data-selected={selected}>
                        <button type="button" className="sidebar-item sidebar-project-toggle" title={project.repoDir}
                          aria-expanded={controls ? expanded : undefined} aria-controls={controls} aria-current={selected}
                          onClick={() => {
                            if (!selected) selectProject(project.id);
                            if (controls) setExpandedProjects(state => ({ ...state, [project.id]: !selected || !expanded }));
                          }}>
                          <Icon name="folder" /><span className="truncate">{project.name}</span>
                          {controls && <Icon name="chevron" />}
                        </button>
                        <button type="button" className="icon-button sidebar-project-new" aria-label={newLabel}
                          title={newLabel} onClick={() => startConversation(project.id)}><Icon name="compose" /></button>
                      </div>
                      {controls && <MotionDisclosure id={controls} open={expanded} className="sidebar-project-conversations">
                        <ul className="sidebar-list" aria-label={t('projectConversations', { project: project.name })}>
                          {sessions.map(renderConversationRow)}
                        </ul>
                      </MotionDisclosure>}
                    </li>
                  );
                })}
              </ul>
            )}
          </section>

          {conversations.length > 0 && <section aria-labelledby="general-chat-heading">
            <div className="sidebar-section-heading">
              <h2 id="general-chat-heading">{t('generalChat')}</h2>
              <details ref={options} className="chat-options"
                onBlur={event => {
                  if (!event.currentTarget.contains(event.relatedTarget)) event.currentTarget.open = false;
                }}
                onKeyDown={event => {
                  if (event.key !== 'Escape') return;
                  event.currentTarget.open = false;
                  event.currentTarget.querySelector('summary')?.focus();
                }}>
                <summary className="icon-button" aria-label={t('chatOptions')} title={t('chatOptions')}><Icon name="more" /></summary>
                <div className="menu-surface">
                  <button type="button" className="sidebar-item" onClick={() => startConversation(null)}>
                    <Icon name="compose" />{t('newGeneralChat')}
                  </button>
                  <button type="button" className="sidebar-item clear-chats" aria-haspopup="dialog" onClick={() => {
                    if (options.current) options.current.open = false;
                    options.current?.querySelector('summary')?.focus();
                    onRequestDelete({ kind: 'all' });
                  }}><Icon name="trash" />{t('clearAllChats')}</button>
                </div>
              </details>
            </div>
            {!!generalSessions.length && <ul className="sidebar-list" aria-label={t('generalChat')}>
              {generalSessions.map(renderConversationRow)}
            </ul>}
          </section>}
          {!conversations.length && selectedProjectId && (
            <button type="button" className="sidebar-item new-general" onClick={() => startConversation(null)}>
              <Icon name="message" />{t('newGeneralChat')}
            </button>
          )}
        </>}
      </div>

      <button type="button" className="sidebar-item sidebar-computer" aria-haspopup="dialog"
        onClick={() => { closeOverlay(); onComputerSettings(); }} aria-label="Computer Use" title="Computer Use">
        <ComputerMark /><span className="sidebar-cli-label">Computer Use</span>
      </button>
      <div className="sidebar-footer">
        <button type="button" className="sidebar-item sidebar-clis" onClick={() => { closeOverlay(); onOpenCLIs(); }}
          aria-label={scan === 'done' ? t('manageAgentsCount', { count: readyCount }) : t('manageAgents')} title={t('manageAgents')}>
          <Icon name="bot" />
          <span className="sidebar-cli-label">{t('agentsLabel')}</span>
          {scan === 'done' && <span className="sidebar-cli-count"><i data-ready={readyCount > 0} />{readyCount}</span>}
        </button>
        <div className="sidebar-language">
          <ChoiceSelect label={t('language')} value={locale} sidebar compactLabel={locale.toUpperCase()}
            options={[{ value: 'en', label: 'English', language: 'en' }, { value: 'vi', label: 'Tiếng Việt', language: 'vi' }]}
            onChange={(value) => setLocale(value === 'vi' ? 'vi' : 'en')} />
        </div>
      </div>
    </aside>
  );
}
