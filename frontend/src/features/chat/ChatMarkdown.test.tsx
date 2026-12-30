import { renderToStaticMarkup } from 'react-dom/server';
import { expect, it } from 'vitest';
import { ChatMarkdown } from './ChatMarkdown';

const render = (text: string, compactLinks = true) =>
  renderToStaticMarkup(<ChatMarkdown text={text} compactLinks={compactLinks} />);

it('collapses raw YouTube URLs while preserving the full destination', () => {
  const url = 'https://www.youtube.com/results?search_query=V%C6%B0%E1%BB%9Dn+Hoa';
  const html = render('YouTube: ' + url);
  expect(html).toContain('src="https://www.youtube.com/favicon.ico"');
  expect(html).toContain('href="' + url + '"');
  expect(html).toContain('aria-label="youtube.com/results"');
  expect(html).toContain('lucide-arrow-up-right');
  expect(html).not.toContain('title="' + url + '"');
  expect(html).not.toContain('>' + url);
  expect(render(url, false)).toContain('>' + url);
});

it('keeps descriptive labels, code and punctuation and blocks non-web targets', () => {
  const html = render('[Docs](https://example.org) https://youtube.com.example.org/a. `https://example.org`');
  expect(html).toContain('Docs');
  expect(html).toContain('sa-link-web');
  expect(html).toContain('src="https://youtube.com.example.org/favicon.ico"');
  expect(html).toContain('</a>.');
  expect(html).toContain('<code>https://example.org</code>');
  expect(render('[unsafe](javascript:alert)')).not.toContain('<a ');
});

it('loads icons from just the hostname and keeps normal Chat unchanged', () => {
  const url = 'https://news.example.com:8443/read?key=abc#top';
  const html = render(url);
  expect(html).toContain('src="https://news.example.com/favicon.ico"');
  expect(html.toLowerCase()).toContain('referrerpolicy="no-referrer"');
  expect(html).toContain('lucide-link');
  expect(render(url, false)).not.toContain('<img');
});

it.each(['localhost', '127.0.0.1', '[::1]', 'files.internal', 'printer.local'])(
  'keeps the fallback icon for %s without requesting an image',
  (host) => {
    const html = render('[Open](http://' + host + '/)');
    expect(html).not.toContain('<img');
    expect(html).toContain('sa-link-web');
  },
);

it('shortens an encoded path without changing the link destination', () => {
  const url = 'https://open.spotify.com/search/V%C6%B0%E1%BB%9Dn%20Hoa?ref=music';
  const html = render(url);
  expect(html).toContain('aria-label="open.spotify.com/search/…"');
  expect(html).toContain('href="' + url + '"');
});

it('keeps primary source labels and compact links next to the corresponding claims', () => {
  const html = render(
    'Lịch chạy. [Metro A](https://a.example/schedule)\n\n- Giá vé. [Metro B](https://b.example/fares)',
  );
  expect(html).toMatch(/<p>Lịch chạy\. <a [^>]*href="https:\/\/a.example\/schedule"[^>]*>Metro A<span class="sa-link-chip".*?<\/a><\/p>/);
  expect(html).toMatch(/<li>Giá vé\. <a [^>]*href="https:\/\/b.example\/fares"[^>]*>Metro B<span class="sa-link-chip".*?<\/a><\/li>/);
});
