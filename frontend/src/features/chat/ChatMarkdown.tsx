import { isValidElement, memo, useEffect, useState, type ReactNode } from 'react';
import Markdown, { type Components } from 'react-markdown';
import { HtmlCard, isHtmlPage } from './HtmlCard';
import { createPortal } from 'react-dom';
import { ArrowUpRight, Link2 } from 'lucide-react';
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

// Request only conventional icon paths on the linked site. Never forward
// the destination path, query, fragment or credentials to an icon service.
const iconPaths = ['/favicon.ico', '/favicon.png', '/apple-touch-icon.png'];

function SiteIcon({ host }: { host: string }) {
  const [attempt, setAttempt] = useState(0);
  const [loaded, setLoaded] = useState(false);
  const publicName = /\.[a-z][a-z0-9-]*$/i.test(host) &&
    !/\.(?:local|localhost|internal|lan|home|test|invalid|onion|arpa)$/i.test(host);
  const path = iconPaths[attempt];
  return (
    <span className="sa-link-web" aria-hidden="true">
      {!loaded && <Link2 size={15} />}
      {publicName && path && (
        <img
          key={path}
          alt=""
          width={16}
          height={16}
          loading="lazy"
          decoding="async"
          referrerPolicy="no-referrer"
          src={`https://${host}${path}`}
          onLoad={() => setLoaded(true)}
          onError={() => setAttempt(attempt + 1)}
          style={{ opacity: loaded ? 1 : 0 }}
        />
      )}
    </span>
  );
}

const screenComponents: Components = {
  ...components,
  a: ({ href, children }) => {
    if (!href || !/^https?:\/\//i.test(href)) return <span>{children}</span>;
    let url: URL;
    try {
      // Markdown percent-encodes the brackets around IPv6 literals.
      url = new URL(href.replace(/^(https?:\/\/)%5B([:\da-f.]+)%5D/i, '$1[$2]'));
    } catch {
      return <span>{children}</span>;
    }
    return <ScreenLink url={url}>{children}</ScreenLink>;
  },
};

function ScreenLink({ url, children }: { url: URL; children: ReactNode }) {
  const [anchor, setAnchor] = useState<DOMRect>();
  const raw = typeof children === 'string' && /^(https?:\/\/|www\.)/i.test(children);
  const host = url.host.replace(/^www\./i, '');
  const path = url.pathname === '/' ? '' : url.pathname;
  const shortPath = path.replace(/\/[^/]*%[0-9a-f]{2}.*$/i, '/…');
  const suffix = shortPath.length > 24 ? shortPath.slice(0, 23) + '…' : shortPath;
  useEffect(() => {
    if (!anchor) return;
    const hide = () => setAnchor(undefined);
    window.addEventListener('scroll', hide, true);
    window.addEventListener('resize', hide);
    return () => {
      window.removeEventListener('scroll', hide, true);
      window.removeEventListener('resize', hide);
    };
  }, [anchor]);
  return (
    <a className="sa-link" href={url.href} target="_blank" rel="noopener noreferrer"
      aria-label={raw ? host + suffix : undefined}
      onMouseEnter={event => setAnchor(event.currentTarget.getBoundingClientRect())}
      onMouseLeave={() => setAnchor(undefined)}
      onFocus={event => setAnchor(event.currentTarget.getBoundingClientRect())}
      onBlur={() => setAnchor(undefined)}
      onKeyDown={event => {
        if (event.key === 'Escape' && anchor) {
          event.stopPropagation();
          setAnchor(undefined);
        }
      }}
      onClick={event => {
        setAnchor(undefined);
        const open = runtime()?.BrowserOpenURL;
        if (open) {
          event.preventDefault();
          open(url.href);
        }
      }}>
      {!raw && children}
      <span className="sa-link-chip" aria-hidden="true">
        <SiteIcon key={url.hostname} host={url.hostname} />
        <ArrowUpRight size={11} strokeWidth={2.3} />
      </span>
      {anchor && createPortal(
        <span role="tooltip" className="sa-url-tip" dir="ltr" style={{
          left: Math.min(Math.max(8, anchor.left), Math.max(8, window.innerWidth - 228)),
          top: anchor.top >= 37 ? anchor.top - 34 : anchor.bottom + 6,
        }}>
          <b>{host}</b><span>{suffix}</span><ArrowUpRight size={12} />
        </span>, document.body,
      )}
    </a>
  );
}

const markdownPlugins = [remarkGfm];

// Keep the rendered document stable while unrelated status and clock updates arrive.
export const ChatMarkdown = memo(function ChatMarkdown({ text, compactLinks }: { text: string; compactLinks?: boolean }) {
  return <Markdown remarkPlugins={markdownPlugins} components={compactLinks ? screenComponents : components} skipHtml>{text}</Markdown>;
});
