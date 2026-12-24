import { renderToStaticMarkup } from 'react-dom/server';
import { expect, it } from 'vitest';
import { ChatMarkdown } from './ChatMarkdown';

it('keeps each primary source link with the paragraph or bullet it supports', () => {
  const text = 'Lịch chạy. [Metro A](https://a.example/schedule)\n\n- Giá vé. [Metro B](https://b.example/fares)';
  const html = renderToStaticMarkup(<ChatMarkdown text={text} />);
  expect(html).toMatch(/<p>Lịch chạy\. <a [^>]*href="https:\/\/a.example\/schedule"[^>]*>Metro A<\/a><\/p>/);
  expect(html).toMatch(/<li>Giá vé\. <a [^>]*href="https:\/\/b.example\/fares"[^>]*>Metro B<\/a><\/li>/);
});
