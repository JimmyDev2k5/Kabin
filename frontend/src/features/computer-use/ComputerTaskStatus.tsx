import { useEffect, useRef, useState } from 'react';
import { Pause, Play, Square } from 'lucide-react';
import type { computeruse } from '../../../wailsjs/go/models';
import { ComputerMark } from './ComputerMark';

interface Props {
  computer: computeruse.Snapshot;
  ownComputerTask: boolean;
  hidden?: boolean;
  vi?: boolean;
  pending: boolean;
  onAction: (key: string) => void;
  onStop: () => void;
}

export function ComputerTaskStatus({ computer, ownComputerTask, hidden, vi, pending, onAction, onStop }: Props) {
  const [arming, setArming] = useState(0);
  const approvalTimer = useRef<number | null>(null);
  // The helper is still waiting for approval while the user releases the
  // button. Once armed, every input goes through normal takeover handling.
  const cancelArming = () => {
    if (approvalTimer.current !== null) window.clearInterval(approvalTimer.current);
    approvalTimer.current = null;
    setArming(0);
  };
  useEffect(() => {
    window.addEventListener('blur', cancelArming);
    return () => {
      window.removeEventListener('blur', cancelArming);
      cancelArming();
    };
  }, [computer.approval, computer.runId, ownComputerTask, hidden]);
  const startArming = () => {
    if (!ownComputerTask || !computer.approval || hidden || approvalTimer.current !== null) return;
    let remaining = 2;
    setArming(remaining);
    approvalTimer.current = window.setInterval(() => {
      if (--remaining) return setArming(remaining);
      cancelArming();
      onAction('allow');
    }, 1000);
  };

  return (
    <div className="browser-task-status cu-status">
      <ComputerMark /><span role="status"><strong>Computer Use</strong>{arming
        ? (vi ? `Bắt đầu sau ${arming} giây. Để yên chuột và bàn phím.` : `Starting in ${arming}s. Leave the mouse and keyboard idle.`)
        : computer.message}</span>
      {ownComputerTask && computer.preview && <pre>{computer.preview}</pre>}
      {computer.approval && !ownComputerTask && <span>{vi ? 'Mở cuộc trò chuyện gốc để xem và xác nhận.' :
        'Return to the original chat to review this action.'}</span>}
      {(computer.approval ? !ownComputerTask || !computer.preview ? [] : [['deny', vi ? 'Từ chối' : 'Deny'], ['allow', vi ? 'Cho phép một lần' : 'Allow once']] :
        [[computer.phase === 'paused' ? 'resume' : 'pause', computer.phase === 'paused' ?
          (vi ? 'Tiếp tục' : 'Resume') : (vi ? 'Tạm dừng' : 'Pause')]]).map(([key, label]) =>
        <button key={key} type="button" className="composer-control" disabled={pending || !!arming}
          onClick={() => key === 'allow' ? startArming() : onAction(key)}>
          {key === 'pause' && <Pause aria-hidden="true" />}{key === 'resume' && <Play aria-hidden="true" />}{label}</button>)}
      <button type="button" className="composer-control cu-stop" onClick={() => { cancelArming(); onStop(); }}>
        <Square aria-hidden="true" />{vi ? 'Dừng' : 'Stop'}</button>
    </div>
  );
}
