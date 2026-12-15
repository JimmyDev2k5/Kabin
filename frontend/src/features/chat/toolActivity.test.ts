import { describe, expect, it } from 'vitest';
import { describeTool, recentTools } from './toolActivity';

describe('tool activity', () => {
  it('distinguishes reading the page from reading a file and keeps unknown tools visible', () => {
    const tool = { id: '1', status: 'in_progress' };
    expect(describeTool({ ...tool, kind: 'browser.observe' }).motion).toBe('observe');
    expect(describeTool({ ...tool, kind: 'read' }).motion).toBe('read');
    expect(describeTool({ ...tool, title: 'Grep README', kind: 'other' }).label).toBe('toolSearch');
    expect(describeTool({ ...tool, title: 'custom' }).label).toBe('chatTool');
  });

  it('keeps an earlier parallel call visible when newer calls finish', () => {
    const tools = ['a', 'b', 'c', 'd', 'e'].map(id => ({ id, status: id === 'a' ? 'in_progress' : 'completed' }));
    expect(recentTools(tools, tools[0]).map(t => t.id)).toEqual(['a', 'd', 'e']);
    expect(recentTools(tools).map(t => t.id)).toEqual(['c', 'd', 'e']);
  });
});
