import { useCallback, useEffect, useState } from 'react';
import type { AgentColor, AgentProfile, OfficeAgentProfile } from '../../types/kabin';

export const agentColors: Record<AgentColor, string> = {
  mint: '#a7e2d1',
  sky: '#a5c9fa',
  violet: '#ead0fb',
  amber: '#facd94',
};

export interface AgentProfilesBridge {
  ListAgentProfiles?: (roomId: string) => Promise<OfficeAgentProfile[]>;
  SaveAgentProfile?: (roomId: string, profile: AgentProfile, assigned: boolean) => Promise<OfficeAgentProfile>;
  SetOfficeAgent?: (roomId: string, profileId: string, assigned: boolean) => Promise<void>;
}

export function useAgentProfiles(getBridge: () => AgentProfilesBridge, roomId: string) {
  const [revision, setRevision] = useState(0);
  const [result, setResult] = useState<{ room: string; items?: OfficeAgentProfile[]; failed?: boolean }>();
  const current = result?.room === roomId ? result : undefined;

  useEffect(() => {
    let cancelled = false;
    const load = async () => {
      const list = getBridge().ListAgentProfiles;
      if (!list) {
        setResult({ room: roomId, failed: true });
        return;
      }
      try {
        const items = await list(roomId);
        if (!cancelled) setResult({ room: roomId, items: items ?? [] });
      } catch {
        if (!cancelled) setResult({ room: roomId, failed: true });
      }
    };
    void load();
    return () => { cancelled = true; };
  }, [getBridge, roomId, revision]);

  const update = useCallback((item: OfficeAgentProfile) => {
    setResult((previous) => {
      if (previous?.room !== roomId || !previous.items) return previous;
      const items = [...previous.items.filter(({ profile }) => profile.id !== item.profile.id), item];
      items.sort((a, b) => a.profile.name.localeCompare(b.profile.name) || a.profile.id.localeCompare(b.profile.id));
      return { room: roomId, items };
    });
  }, [roomId]);

  const save = async (profile: AgentProfile, assigned: boolean) => {
    const saveProfile = getBridge().SaveAgentProfile;
    if (!saveProfile) throw new Error('Agent profiles unavailable');
    const item = await saveProfile(roomId, profile, assigned);
    update(item);
    return item;
  };

  const assign = async (item: OfficeAgentProfile) => {
    const setOfficeAgent = getBridge().SetOfficeAgent;
    if (!setOfficeAgent) throw new Error('Office roster unavailable');
    const assigned = !item.assigned;
    await setOfficeAgent(roomId, item.profile.id, assigned);
    update({ profile: item.profile, assigned });
  };

  return { items: current?.items, failed: current?.failed, reload: () => {
    setResult(undefined);
    setRevision((n) => n + 1);
  }, save, assign };
}

export type AgentProfilesState = ReturnType<typeof useAgentProfiles>;
