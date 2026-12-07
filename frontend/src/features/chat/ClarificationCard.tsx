import { useId, useState } from 'react';
import { useText } from '../../i18n';
import type { ClarificationQuestion } from '../../types/kabin';

interface Props {
  clarification: ClarificationQuestion;
  onAnswer?: (answer: string) => Promise<void>;
}

export function ClarificationCard({ clarification, onAnswer }: Props) {
  const t = useText();
  const id = useId();
  const [selection, setSelection] = useState<number | 'other'>();
  const [custom, setCustom] = useState('');
  const [pending, setPending] = useState(false);
  const [error, setError] = useState('');
  const answer = selection === 'other' ? custom.trim() : clarification.options[selection ?? -1]?.label;

  return (
    <section className="clarification-card" aria-labelledby={`${id}-question`}>
      <h3 id={`${id}-question`} className="text-accent">{clarification.question}</h3>
      {onAnswer ? (
        <form onSubmit={async (event) => {
          event.preventDefault();
          if (!answer || pending) return;
          setPending(true);
          setError('');
          try {
            await onAnswer(answer);
          } catch (err) {
            setError(err instanceof Error ? err.message : String(err));
          } finally {
            setPending(false);
          }
        }}>
          <fieldset className="clarification-options" disabled={pending}>
            <legend className="sr-only">{t('clarificationChoices')}</legend>
            {clarification.options.map((option, index) => (
              <label key={option.label} className="clarification-option">
                <input type="radio" name={id} checked={selection === index} onChange={() => setSelection(index)} />
                <span><strong>{option.label}</strong>{option.description && <small>{option.description}</small>}</span>
              </label>
            ))}
            <label className="clarification-option">
              <input type="radio" name={id} checked={selection === 'other'} onChange={() => setSelection('other')} />
              <span>{t('clarificationOther')}</span>
            </label>
            {selection === 'other' && (
              <label className="clarification-custom">
                {t('clarificationCustomAnswer')}
                <textarea rows={2} value={custom} onChange={(event) => setCustom(event.target.value)} required />
              </label>
            )}
          </fieldset>
          {error && <p className="clarification-error" role="alert">{error}</p>}
          <button className="clarification-send" type="submit" disabled={pending || !answer}>
            {t(pending ? 'clarificationSending' : 'clarificationSend')}
          </button>
        </form>
      ) : (
        <ul className="clarification-history">
          {clarification.options.map((option) => <li key={option.label}>{option.label}</li>)}
        </ul>
      )}
    </section>
  );
}
