import { describe, expect, it } from 'vitest';
import type { ChatReply, StreamDelta } from '../../types/kabin';
import { appendLiveReply } from './AgentReply';

describe('appendLiveReply', () => {
  it('continues after the saved message without rendering duplicate or unrelated updates', () => {
    const reply: ChatReply = { agentId: 'agy-1', cliId: 'agy', status: 'Coding', text: 'First', lastMessageId: 10 };
    const event = (auditId: number, text: string, runId = 'run-1', sessionUpdate = 'agent_message_chunk'): StreamDelta => ({
      agentId: reply.agentId, runId, auditId, seq: auditId, kind: 'acp_update',
      payloadJson: JSON.stringify({ sessionUpdate, content: { text } }),
    });
    expect(appendLiveReply(reply, 'run-1', [
      event(10, 'First'),
      event(14, ' third'),
      event(12, ' second'),
      event(12, ' second'),
      event(15, ' from a different turn', 'run-old'),
      { ...event(15, ' from a different agent'), agentId: 'another-1' },
      event(16, ' raw thought', 'run-1', 'agent_thought_chunk'),
    ])).toBe('First second third');
  });
});
