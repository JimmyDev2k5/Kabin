import type { ReactNode } from 'react';

export function MotionDisclosure({ id, open, className, children }: {
  id: string;
  open: boolean;
  className: string;
  children: ReactNode;
}) {
  return (
    <div id={id} className="motion-disclosure" data-open={open}
      aria-hidden={!open || undefined} {...(!open ? { inert: '' } : {})}>
      <div className="motion-disclosure-clip"><div className={className}>{children}</div></div>
    </div>
  );
}
