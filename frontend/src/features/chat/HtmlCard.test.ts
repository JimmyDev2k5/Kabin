import { expect, it } from 'vitest';
import { isHtmlPage } from './HtmlCard';

it('groups fenced HTML pages, including unlabelled and streaming documents', () => {
  expect(isHtmlPage('html', '<!DOCTYPE html>\n<html lang="vi">')).toBe(true);
  expect(isHtmlPage(undefined, '  <!-- page -->\n<HTML>')).toBe(true);
});

it('leaves code examples and other languages in code blocks', () => {
  expect(isHtmlPage('html', '<div>Example</div>')).toBe(false);
  expect(isHtmlPage('xml', '<html>')).toBe(false);
  expect(isHtmlPage('html', '<html-widget>')).toBe(false);
});
