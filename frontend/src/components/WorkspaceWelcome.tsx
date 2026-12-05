import { useEffect, useState } from 'react';
import officeMark from '../assets/kabin-office-mark.webp';
import { useText, type Message } from '../i18n';
import { Icon, type IconName } from './Icon';

const suggestions: { icon: IconName; title: Message; detail: Message; prompt: Message }[] = [
  {
    icon: 'code',
    title: 'exploreTitle',
    detail: 'exploreDetail',
    prompt: 'explorePrompt',
  },
  {
    icon: 'bug',
    title: 'bugTitle',
    detail: 'bugDetail',
    prompt: 'bugPrompt',
  },
  {
    icon: 'flask',
    title: 'testsTitle',
    detail: 'testsDetail',
    prompt: 'testsPrompt',
  },
];

function WelcomeAgent() {
  const t = useText();
  const [paused, setPaused] = useState(false);
  const [hidden, setHidden] = useState(() => document.hidden);

  useEffect(() => {
    const updateVisibility = () => setHidden(document.hidden);
    document.addEventListener('visibilitychange', updateVisibility);
    return () => document.removeEventListener('visibilitychange', updateVisibility);
  }, []);

  const label = t(paused ? 'resumeAnimation' : 'pauseAnimation');
  const handStyle = { backgroundImage: `url("${officeMark}")` };

  return (
    <div className="welcome-mark">
      <div className="welcome-agent" data-paused={paused || hidden} aria-hidden="true">
        <img src={officeMark} alt="" width="160" height="160" />
        <span className="welcome-agent-hand welcome-agent-hand-near" style={handStyle} />
        <span className="welcome-agent-hand welcome-agent-hand-far" style={handStyle} />
        <span className="welcome-agent-light" />
      </div>
      <button type="button" className="icon-button welcome-motion-toggle" aria-label={label} title={label}
        onClick={() => setPaused((value) => !value)}>
        <Icon name={paused ? 'play' : 'pause'} />
      </button>
    </div>
  );
}

export function WorkspaceWelcome({ onDraft }: { onDraft: (prompt: string) => void }) {
  const t = useText();
  return (
    <div className="workspace-welcome">
      <div className="welcome-content">
        <WelcomeAgent />
        <h1>{t('introStart')} <em>{t('introEmphasis')}</em></h1>
        <p>{t('introDescription')}</p>
        <div className="welcome-suggestions" aria-label={t('suggestedPrompts')}>
          {suggestions.map(({ icon, title, detail, prompt }) => (
            <button type="button" className="suggestion" key={title} onClick={() => onDraft(t(prompt))}>
              <span className="suggestion-top">
                <span className="suggestion-icon"><Icon name={icon} /></span>
                <Icon name="arrowRight" className="suggestion-arrow" />
              </span>
              <strong>{t(title)}</strong>
              <span className="suggestion-detail">{t(detail)}</span>
            </button>
          ))}
        </div>
      </div>
    </div>
  );
}
