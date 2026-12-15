import { useEffect, useState } from 'react';
import { Icon } from '../../components/Icon';
import { KabinBot } from '../../components/KabinBot';
import { useLanguage, useText } from '../../i18n';

export function welcomeCopy(now: Date) {
  const hour = now.getHours();
  const day = now.getDay();
  const title = hour < 5 ? 'greetNight' : hour < 11 ? 'greetMorning' : hour < 13 ? 'greetNoon'
    : hour < 18 ? 'greetAfternoon' : hour < 23 ? 'greetEvening' : 'greetNight';
  const question = day === 0 || day === 6 ? 'weekend' : hour >= 18 || hour < 5 ? 'finishDay'
    : day === 1 ? 'startWeek' : 'dayQuestion';
  return { title, question } as const;
}

export function Welcome() {
  const t = useText();
  const locale = useLanguage(state => state.locale);
  const [now, setNow] = useState(() => new Date());
  const [line, setLine] = useState(0);
  const [paused, setPaused] = useState(false);
  useEffect(() => {
    const sync = () => setNow(new Date());
    const timer = window.setInterval(sync, 60_000);
    document.addEventListener('visibilitychange', sync);
    return () => {
      window.clearInterval(timer);
      document.removeEventListener('visibilitychange', sync);
    };
  }, []);
  useEffect(() => {
    if (paused) return;
    const motion = window.matchMedia('(prefers-reduced-motion: reduce)');
    const timer = window.setInterval(() => {
      if (!motion.matches && !document.hidden) setLine(current => (current + 1) % 3);
    }, 8000);
    return () => window.clearInterval(timer);
  }, [paused]);

  const { title, question } = welcomeCopy(now);
  const day = now.toLocaleDateString(locale === 'vi' ? 'vi-VN' : 'en-US', { weekday: 'long' });
  const [first, ...rest] = t(title).split(' ');
  const subtitle = [t(question, { day }), t('createTogether'), t('chatEmptyDescription')][line];
  return (
    <div className="chat-empty">
      <div className="welcome-bot"><KabinBot /></div>
      <h2 key={title}>{first} <em>{rest.join(' ')}</em></h2>
      <div className="welcome-question">
        <p key={subtitle}>{subtitle}</p>
        <button type="button" className="icon-button" aria-label={t(paused ? 'resumeGreeting' : 'pauseGreeting')}
          title={t(paused ? 'resumeGreeting' : 'pauseGreeting')} onClick={() => setPaused(value => !value)}>
          <Icon name={paused ? 'play' : 'pause'} />
        </button>
      </div>
    </div>
  );
}

const prompts = [
  ['globe', 'browseWeb', 'webStarter'],
  ['code', 'writeCode', 'codeStarter'],
  ['lightbulb', 'brainstormIdeas', 'ideaStarter'],
  ['pencil', 'writeContent', 'writingStarter'],
  ['listChecks', 'planStarterLabel', 'planStarter'],
  ['palette', 'designStarterLabel', 'designStarter'],
] as const;

export function PromptStarters({ session, choose }: { session: number; choose: (text: string) => void }) {
  const t = useText();
  const [offset, setOffset] = useState(session * 3);
  return (
    <div className="starters" role="group" aria-label={t('promptExamples')}>
      {[0, 1, 2].map(index => {
        const [icon, label, prompt] = prompts[(offset + index) % prompts.length];
        return (
          <button key={prompt} type="button" className="suggestion" onClick={() => choose(t(prompt))}>
            <strong><Icon name={icon} />{t(label)}<Icon name="arrowUpRight" /></strong>
            <span>{t(prompt)}</span>
          </button>
        );
      })}
      <button className="refresh-prompts" type="button" aria-label={t('morePrompts')} title={t('morePrompts')}
        onClick={() => setOffset(value => value + 1)}><Icon name="refresh" /></button>
    </div>
  );
}
