import { useCallback, useEffect, useState } from 'react';
import type { ChatPage, PromptAttachment, PromptPreference } from '../../types/kabin';

export type Draft = {
  text: string;
  runId?: string;
  submitted?: string;
  attachments?: PromptAttachment[];
  submittedAttachments?: PromptAttachment[];
};
const draftStorage = 'kabin.chat.drafts';
const preferenceStorage = 'kabin.chat.promptPreferences';

export function useDrafts() {
  const [drafts, setDrafts] = useState<Record<string, Draft>>(() => {
    try { return JSON.parse(localStorage.getItem(draftStorage) ?? '{}') ?? {}; }
    catch { return {}; }
  });
  useEffect(() => {
    try { localStorage.setItem(draftStorage, JSON.stringify(drafts)); }
    catch { /* The current window still retains its drafts. */ }
  }, [drafts]);
  return [drafts, setDrafts] as const;
}

export function usePromptPreferences() {
  const [preferences, setPreferences] = useState<Record<string, PromptPreference>>(() => {
    try { return JSON.parse(localStorage.getItem(preferenceStorage) ?? '{}') ?? {}; }
    catch { return {}; }
  });
  useEffect(() => {
    try { localStorage.setItem(preferenceStorage, JSON.stringify(preferences)); }
    catch { /* The choices still apply to this launch. */ }
  }, [preferences]);
  return [preferences, setPreferences] as const;
}

export type FetchChat = (id: string, before: number) => Promise<ChatPage>;

export function useChatHistory(id: string | null, runId: string | null, running: boolean, fetch: FetchChat) {
  const [recent, setRecent] = useState<{ id: string; page: ChatPage }>();
  const [older, setOlder] = useState<{ id: string; page: ChatPage }>();
  const [failure, setFailure] = useState('');
  const [revision, setRevision] = useState(0);
  const page = recent?.id === id ? recent.page : undefined;
  const archive = older?.id === id ? older.page : undefined;
  const nextBefore = archive?.nextBefore ?? page?.nextBefore ?? 0;

  useEffect(() => {
    setOlder(undefined);
  }, [id]);

  useEffect(() => {
    setFailure('');
    if (!id) return;
    let stopped = false;
    let timer: number | undefined;
    const load = async () => {
      try {
        const result = await fetch(id, 0);
        if (!stopped) {
          setRecent({ id, page: result });
          setFailure('');
        }
      } catch (error) {
        if (!stopped) setFailure(String(error));
      } finally {
        if (!stopped && running) timer = window.setTimeout(() => void load(), 500);
      }
    };
    void load();
    return () => {
      stopped = true;
      window.clearTimeout(timer);
    };
  }, [id, runId, revision, running, fetch]);

  const loadOlder = async () => {
    if (!id || !nextBefore) return;
    try {
      const result = await fetch(id, nextBefore);
      setOlder({ id, page: { nextBefore: result.nextBefore, turns: [...(archive?.turns ?? []), ...result.turns] } });
    } catch (error) {
      setFailure(String(error));
    }
  };
  const reload = useCallback(() => setRevision((n) => n + 1), []);
  return { recent: page, archive, failure, nextBefore, loadOlder, reload };
}
