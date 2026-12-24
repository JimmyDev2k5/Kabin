import { isValidElement, memo, useEffect, useState, type ReactNode } from 'react';
import Markdown, { type Components } from 'react-markdown';
import { HtmlCard, isHtmlPage } from './HtmlCard';
import remarkGfm from 'remark-gfm';
import { Icon } from '../../components/Icon';
import { useText, type Message } from '../../i18n';

type DesktopRuntime = {
  ClipboardSetText?: (text: string) => Promise<boolean>;
  BrowserOpenURL?: (url: string) => void;
};
const runtime = () => (window as Window & { runtime?: DesktopRuntime }).runtime;

export function CopyChatText({ text, label, iconOnly }: { text: string; label: Message; iconOnly?: boolean }) {
  const t = useText();
  const [result, setResult] = useState<Message>();
  useEffect(() => {
    if (!result) return;
    const timer = window.setTimeout(() => setResult(undefined), 1600);
    return () => window.clearTimeout(timer);
  }, [result]);

  const copy = async () => {
    try {
      if (!(await runtime()?.ClipboardSetText?.(text))) await navigator.clipboard.writeText(text);
      setResult('chatCopied');
    } catch {
      setResult('chatCopyFailed');
    }
  };

  return (
    <button type="button" className="chat-copy" data-result={result} aria-label={t(label)}
      title={iconOnly ? t(result ?? label) : undefined} onClick={() => void copy()}>
      <Icon name={result === 'chatCopied' ? 'check' : result === 'chatCopyFailed' ? 'alert' : 'copy'} />
      {!iconOnly && <span aria-hidden="true">{t(result ?? label)}</span>}
      <span className="sr-only" role="status">{result && t(result)}</span>
    </button>
  );
}

function CodeBlock({ children }: { children?: ReactNode }) {
  const t = useText();
  const code = isValidElement<{ className?: string; children?: ReactNode }>(children) ? children.props : undefined;
  const text = typeof code?.children === 'string' ? code.children : '';
  const language = code?.className?.match(/\blanguage-([\w.+#-]+)/)?.[1];
  if (isHtmlPage(language, text)) {
    return <HtmlCard text={text} copy={<CopyChatText text={text} label="chatCopyCode" />} />;
  }
  return (
    <div className="chat-code">
      <div className="chat-code-toolbar">
        <span><Icon name="code" />{language || t('chatCode')}</span>
        {text && <CopyChatText text={text.replace(/\n$/, '')} label="chatCopyCode" />}
      </div>
      <pre tabIndex={0}>{children}</pre>
    </div>
  );
}

const components: Components = {
  pre: CodeBlock,
  table: ({ children }) => <div className="chat-table"><table>{children}</table></div>,
  a: ({ href, children }) => /^https?:\/\//i.test(href ?? '') ? (
    <a href={href} target="_blank" rel="noopener noreferrer" onClick={(event) => {
      const open = runtime()?.BrowserOpenURL;
      if (open && href) {
        event.preventDefault();
        open(href);
      }
    }}>{children}</a>
  ) : <span>{children}</span>,
  img: ({ alt }) => alt ? <span>{alt}</span> : null,
};

const markdownPlugins = [remarkGfm];

// Keep the rendered document stable while unrelated status and clock updates arrive.
export const ChatMarkdown = memo(function ChatMarkdown({ text }: { text: string }) {
  return <Markdown remarkPlugins={markdownPlugins} components={components} skipHtml>{text}</Markdown>;
});
