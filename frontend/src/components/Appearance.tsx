import { useLayoutEffect, useState } from 'react';
import { useText } from '../i18n';
import { ChoiceSelect } from './ChoiceSelect';

const storageKey = 'kabin.theme';
const themes = ['sunset', 'midnight', 'minimal'] as const;

export function Appearance() {
  const t = useText();
  const [theme, setTheme] = useState(() => {
    try {
      const saved = localStorage.getItem(storageKey);
      return themes.find(item => item === saved) ?? themes[0];
    } catch { return themes[0]; }
  });
  useLayoutEffect(() => {
    document.documentElement.dataset.theme = theme;
    try { localStorage.setItem(storageKey, theme); } catch { /* Storage may be disabled. */ }
  }, [theme]);
  return (
    <div className="appearance" title={t('appearance')}>
      <ChoiceSelect label={t('appearance')} value={theme} icon="palette" iconOnly compactLabel={t(theme)}
        options={themes.map(value => ({ value, label: t(value) }))}
        onChange={value => setTheme(themes.find(item => item === value) ?? themes[0])} />
    </div>
  );
}
