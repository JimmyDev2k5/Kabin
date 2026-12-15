import {
  ArrowLeft, BrainCircuit, Camera, Clock3, Download, Eye, FilePenLine, FileText, FolderInput,
  Globe, Hourglass, Keyboard, ListChecks, Mouse, MousePointer2, MousePointerClick, PanelTopOpen,
  Search, Settings2, SquareTerminal, Trash2, Upload, Wrench, type LucideIcon,
} from 'lucide-react';
import type { Message } from '../../i18n';
import type { ChatReply } from '../../types/kabin';

export type Tool = NonNullable<ChatReply['tools']>[number];

const tools = new Map<string, [LucideIcon, Message]>([
  ['read', [FileText, 'toolRead']],
  ['edit', [FilePenLine, 'toolEdit']],
  ['delete', [Trash2, 'toolDelete']],
  ['move', [FolderInput, 'toolMove']],
  ['search', [Search, 'toolSearch']],
  ['execute', [SquareTerminal, 'toolExecute']],
  ['fetch', [Globe, 'toolFetch']],
  ['think', [BrainCircuit, 'toolThink']],
  ['switch_mode', [Settings2, 'toolMode']],
  ['browser.observe', [Eye, 'toolObserve']],
  ['browser.navigate', [PanelTopOpen, 'toolNavigate']],
  ['browser.back', [ArrowLeft, 'toolBack']],
  ['browser.click', [MousePointerClick, 'toolClick']],
  ['browser.hover', [MousePointer2, 'toolHover']],
  ['browser.fill', [Keyboard, 'toolFill']],
  ['browser.keypress', [Keyboard, 'toolKey']],
  ['browser.select', [ListChecks, 'toolSelect']],
  ['browser.scroll', [Mouse, 'toolScroll']],
  ['browser.wait', [Clock3, 'toolWait']],
  ['browser.wait_for_selector', [Hourglass, 'toolSelector']],
  ['browser.screenshot', [Camera, 'toolCapture']],
  ['browser.download', [Download, 'toolDownload']],
  ['browser.upload', [Upload, 'toolUpload']],
]);

// Some ACP drivers send only a tool title or the generic "other" kind.
const aliases = new Map([
  ['read_file', 'read'], ['write', 'edit'], ['write_file', 'edit'], ['apply_patch', 'edit'],
  ['grep', 'search'], ['glob', 'search'], ['web_search', 'search'], ['webfetch', 'fetch'],
  ['bash', 'execute'], ['powershell', 'execute'], ['run_command', 'execute'], ['exec_command', 'execute'],
  ['browser_snapshot', 'browser.observe'], ['browser_click', 'browser.click'],
]);

export function describeTool(tool: Tool) {
  const first = tool.title?.trim().toLowerCase().split(/[\s(:]/, 1)[0] ?? '';
  const kind = tool.kind && tools.has(tool.kind) ? tool.kind : aliases.get(first) ?? first;
  const [Glyph, label] = tools.get(kind) ?? [Wrench, 'chatTool'] as const;
  return { Glyph, label, motion: tools.has(kind) ? kind.replace('browser.', '') : 'other' };
}

export function recentTools(tools: readonly Tool[], current?: Tool) {
  const recent = tools.slice(-3);
  if (current && !recent.includes(current)) recent[0] = current;
  return recent;
}
