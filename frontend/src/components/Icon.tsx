import {
  Activity, ArrowDown, ArrowRight, ArrowUp, Bot, Box, Bug, Check, ChevronDown, CodeXml, Copy, FileDiff,
  FlaskConical, Folder, GitFork, Languages, MessageSquare, PanelLeft, Pause, Play, Plus,
  RefreshCw, ShieldCheck, SlidersHorizontal, Square, SquareTerminal, X,
  type LucideProps,
} from 'lucide-react';

const icons = {
  activity: Activity,
  arrowDown: ArrowDown,
  arrowRight: ArrowRight,
  arrowUp: ArrowUp,
  audit: FileDiff,
  bot: Bot,
  branch: GitFork,
  bug: Bug,
  check: Check,
  chevron: ChevronDown,
  close: X,
  code: CodeXml,
  copy: Copy,
  cube: Box,
  flask: FlaskConical,
  folder: Folder,
  language: Languages,
  message: MessageSquare,
  panel: PanelLeft,
  pause: Pause,
  play: Play,
  plus: Plus,
  refresh: RefreshCw,
  settings: SlidersHorizontal,
  shield: ShieldCheck,
  stopsquare: Square,
  terminal: SquareTerminal,
} as const;

export type IconName = keyof typeof icons;

export function Icon({ name, ...props }: LucideProps & { name: IconName }) {
  const Glyph = icons[name];
  return <Glyph strokeWidth={1.75} aria-hidden="true" {...props} />;
}
