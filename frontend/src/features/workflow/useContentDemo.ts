import { useCallback, useEffect, useRef, useState } from 'react';

export const defaultContentTopic = 'Giới thiệu Kabin';
export type DemoStep = 'running' | 'done' | 'failed' | 'stopped';
type DemoStatus = 'running' | 'approved' | 'needs_review' | 'failed' | 'cancelled' | 'interrupted';
export type DemoError = 'provider' | 'invalid_reply' | 'timeout' | 'sign_in' | 'billing' | 'quota' |
  'rate_limit' | 'storage' | 'cancelled' | 'interrupted';

export interface DemoRound {
  number: number;
  write?: DemoStep;
  audit?: DemoStep;
  draft?: { title: string; body: string };
  review?: { verdict: 'pass' | 'revise'; findings: string[] | null };
}

export interface DemoRun {
  id: string;
  topic: string;
  status: DemoStatus;
  prepare: DemoStep;
  criteria?: string[];
  rounds: DemoRound[];
  error?: DemoError;
}

export interface ContentDemoBridge {
  GetContentDemo?: () => Promise<DemoRun | null>;
  StartContentDemo?: (topic: string) => Promise<DemoRun>;
  CancelContentDemo?: (id: string) => Promise<void>;
}

export function useContentDemo(getBridge: () => ContentDemoBridge) {
  const [run, setRun] = useState<DemoRun | null>();
  const [topic, setTopic] = useState(defaultContentTopic);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<'read' | 'start' | 'stop'>();
  const request = useRef(false);
  const loading = run === undefined;
  const active = run?.status === 'running';
  const refresh = useCallback(async () => {
    try {
      const get = getBridge().GetContentDemo;
      if (!get) throw new Error('Content demo unavailable');
      const latest = await get();
      setRun(latest);
      setError((current) => current === 'read' ? undefined : current);
      return latest;
    } catch {
      setError('read');
      return undefined;
    }
  }, [getBridge]);

  useEffect(() => {
    let mounted = true;
    let timer: number;
    const load = async () => {
      const latest = await refresh();
      if (mounted && (latest === undefined || latest?.status === 'running')) {
        timer = window.setTimeout(load, latest === undefined ? 2000 : 700);
      }
    };
    if (loading || active) timer = window.setTimeout(load, active ? 700 : 0);
    return () => { mounted = false; window.clearTimeout(timer); };
  }, [active, loading, refresh]);

  const start = async () => {
    if (request.current || active || run === undefined || !topic.trim()) return;
    request.current = true;
    setBusy(true);
    setError(undefined);
    try {
      const startDemo = getBridge().StartContentDemo;
      if (!startDemo) throw new Error('Content demo unavailable');
      setRun(await startDemo(topic.trim()));
    } catch {
      setError('start');
    } finally {
      request.current = false;
      setBusy(false);
    }
  };

  const stop = async () => {
    if (request.current || !active) return;
    request.current = true;
    setBusy(true);
    setError(undefined);
    try {
      const cancel = getBridge().CancelContentDemo;
      if (!cancel) throw new Error('Content demo unavailable');
      await cancel(run.id);
    } catch {
      setError('stop');
    } finally {
      request.current = false;
      setBusy(false);
    }
  };

  return { run, topic, setTopic, busy, error, start, stop };
}

export type ContentDemoState = ReturnType<typeof useContentDemo>;
