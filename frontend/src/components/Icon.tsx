import {
  Activity, ArrowDown, ArrowDownLeft, ArrowRight, ArrowUp, ArrowUpRight, Bot, Box, Bug, Check, ChevronDown,
  CircleAlert, CodeXml, Coffee, Copy, FileDiff, FileText, FlaskConical, Folder, Footprints, GitFork, Globe,
  Image, Languages, Layers, Lightbulb, ListChecks, MessageSquare, PanelLeft, Paperclip, Pause, Play, Plus, RefreshCw, Search,
  ShieldCheck, SlidersHorizontal, Sparkles, Square, SquareTerminal, Trash2, X,
  type LucideProps,
} from 'lucide-react';

const icons = {
  activity: Activity,
  arrowDown: ArrowDown,
  arrowDownLeft: ArrowDownLeft,
  arrowRight: ArrowRight,
  arrowUp: ArrowUp,
  arrowUpRight: ArrowUpRight,
  audit: FileDiff,
  bot: Bot,
  branch: GitFork,
  bug: Bug,
  alert: CircleAlert,
  check: Check,
  chevron: ChevronDown,
  close: X,
  code: CodeXml,
  coffee: Coffee,
  copy: Copy,
  cube: Box,
  file: FileText,
  flask: FlaskConical,
  folder: Folder,
  footsteps: Footprints,
  globe: Globe,
  image: Image,
  language: Languages,
  layers: Layers,
  lightbulb: Lightbulb,
  listChecks: ListChecks,
  message: MessageSquare,
  panel: PanelLeft,
  paperclip: Paperclip,
  pause: Pause,
  play: Play,
  plus: Plus,
  refresh: RefreshCw,
  search: Search,
  settings: SlidersHorizontal,
  shield: ShieldCheck,
  sparkles: Sparkles,
  stopsquare: Square,
  terminal: SquareTerminal,
  trash: Trash2,
} as const;

export type IconName = keyof typeof icons;

export function Icon({ name, ...props }: LucideProps & { name: IconName }) {
  const Glyph = icons[name];
  return <Glyph strokeWidth={1.75} aria-hidden="true" {...props} />;
}
