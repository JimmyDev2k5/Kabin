export interface GuideStep {
  state: 'next' | 'retry' | 'done' | 'blocked';
  title: string;
  detail: string;
  expected?: string;
  kind?: 'click' | 'input';
  box?: [number, number, number, number];
}
export type GuideSource = { id: number; pid: number; name: string };
export type GuidePanel = (op: string, extra?: Record<string, unknown>) => Promise<unknown>;
export type GuidePhase =
  | 'waiting'
  | 'settling'
  | 'analyzing'
  | 'active'
  | 'paused'
  | 'done'
  | 'blocked'
  | 'error';
export type GuideFrame = { step: GuideStep; number: number; png: string; revision: number };
export interface GuideAPI {
  VisualGuideQuestion(
    id: string,
    cli: string,
    model: string,
    png: string,
    question: string,
    locale: string,
  ): Promise<string>;
  VisualGuideStep(
    id: string,
    cli: string,
    model: string,
    png: string,
    goal: string,
    previous: string,
    locale: string,
  ): Promise<GuideStep>;
  CancelVisualGuide(id: string): Promise<void>;
}

type Options = {
  panel: GuidePanel;
  api: Pick<GuideAPI, 'VisualGuideStep' | 'CancelVisualGuide'>;
  cli: string;
  model: string;
  goal: string;
  locale: string;
  source: GuideSource;
  onPhase: (phase: GuidePhase, issue?: string) => void;
  onFrame: (frame: GuideFrame) => void;
};
type Status = { front: boolean; revision: number };

// One loop per user grant. The native revision changes on input, geometry
// changes and focus transitions. Never paint a result for a stale revision.
export class GuideSession {
  private timer?: ReturnType<typeof setInterval>;
  private epoch = 0;
  private request = '';
  private latest?: GuideFrame;
  private seen = -1;
  private handled = -1;
  private settledAt = 0;
  private frames = 0;
  private deadline = 0;
  private pending = false;
  private busy = false;
  private retry = false;
  private visible = true;
  private phase: GuidePhase = 'waiting';

  constructor(private readonly opt: Options) {}

  private status(phase: GuidePhase, issue?: string) {
    this.phase = phase;
    this.opt.onPhase(phase, issue);
  }
  async start() {
    const token = ++this.epoch;
    this.frames = 0;
    this.deadline = Date.now() + 10 * 60_000;
    this.seen = this.handled = -1;
    this.busy = this.pending = this.retry = false;
    this.status('waiting');
    try {
      await this.opt.panel('guide.bind', { id: this.opt.source.id, pid: this.opt.source.pid });
      if (token !== this.epoch) return;
      this.timer = setInterval(() => void this.poll(token), 400);
      void this.poll(token);
    } catch {
      if (token === this.epoch) this.fail('window');
    }
  }
  stop() {
    ++this.epoch;
    clearInterval(this.timer);
    this.timer = undefined;
    this.cancel();
    void this.opt.panel('guide.stop').catch(() => {});
  }
  pause() {
    this.stop();
    this.status('paused');
  }
  private cancel() {
    if (this.request) void this.opt.api.CancelVisualGuide(this.request).catch(() => {});
    this.request = '';
  }
  private fail(issue: string) {
    this.stop();
    this.status('error', issue);
  }
  refresh() {
    if (!this.timer || this.busy) return;
    void this.opt.panel('guide.clear').catch(() => {});
    this.latest = this.latest && { ...this.latest, png: '' };
    this.handled = -1;
    this.retry = false;
    this.settledAt = Date.now();
  }
  setVisible(show: boolean) {
    this.visible = show;
    if (!this.timer) return;
    if (!show) void this.opt.panel('guide.clear').catch(() => {});
    else if (this.latest && this.phase === 'active') void this.mark(this.latest).catch(() => {});
  }
  private mark(frame: GuideFrame) {
    return this.opt.panel('guide.mark', {
      revision: frame.revision,
      box: this.visible ? frame.step.box : [],
      step: frame.number,
      input: frame.step.kind === 'input',
    });
  }
  private async poll(token: number) {
    if (this.pending || token !== this.epoch) return;
    if (Date.now() > this.deadline) {
      this.pause();
      return;
    }
    this.pending = true;
    try {
      const status = (await this.opt.panel('guide.status')) as Status;
      if (token !== this.epoch) return;
      if (!status.front) {
        this.cancel();
        this.seen = -1;
        this.status('waiting');
        return;
      }
      if (this.seen !== status.revision) {
        if (this.request) this.cancel();
        this.seen = status.revision;
        this.settledAt = Date.now() + (this.latest?.step.kind === 'input' ? 1200 : 600);
        this.retry = false;
        this.status('settling');
      }
      if (this.busy || this.handled === this.seen || Date.now() < this.settledAt) return;
      this.busy = true;
      void this.capture(token, status.revision);
    } catch {
      if (token === this.epoch) this.fail('window');
    } finally {
      if (token === this.epoch) this.pending = false;
    }
  }
  private async capture(token: number, revision: number) {
    const valid = () => token === this.epoch && this.seen === revision;
    try {
      const frame = (await this.opt.panel('guide.frame', { revision })) as { png?: string; stale?: boolean };
      if (!valid() || frame.stale) return;
      if (!frame.png) throw Error('capture');
      if (this.latest?.png === frame.png) {
        // A slow dialog may still be loading. Retry once locally without
        // spending another model request on the identical image.
        if (!this.retry) {
          this.retry = true;
          this.settledAt = Date.now() + 1300;
          return;
        }
        this.latest = { ...this.latest, revision };
      } else {
        if (++this.frames > 25) {
          this.pause();
          return;
        }
        this.status('analyzing');
        const id = Date.now() + '-' + token + '-' + this.frames;
        this.request = id;
        const { api, cli, model, goal, locale } = this.opt;
        const step = await api.VisualGuideStep(
          id,
          cli,
          model,
          frame.png,
          goal,
          this.latest ? JSON.stringify(this.latest.step) : '',
          locale,
        );
        if (!valid() || id !== this.request) return;
        const status = (await this.opt.panel('guide.status')) as Status;
        if (!valid() || !status.front || status.revision !== revision) return;
        const number = !this.latest ? 1 : this.latest.number + (step.state === 'next' ? 1 : 0);
        const next = { step, number, png: frame.png, revision };
        if (step.state === 'done' || step.state === 'blocked') {
          this.stop();
          this.opt.onFrame(next);
          this.status(step.state);
          return;
        }
        this.latest = next;
      }
      const res = (await this.mark(this.latest)) as { stale?: boolean };
      if (!valid() || res.stale) return;
      this.handled = revision;
      this.opt.onFrame(this.latest);
      this.status('active');
    } catch {
      if (valid()) this.fail(this.request ? 'agent' : 'capture');
    } finally {
      if (token === this.epoch) {
        this.busy = false;
        this.request = '';
      }
    }
  }
}
