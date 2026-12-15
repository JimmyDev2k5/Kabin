import { useId } from 'react';

// Unique paint servers let the sidebar, welcome screen and replies share the same mark.
export function KabinBot() {
  const id = useId();
  const paint = (name: string) => `url(#${id}-${name})`;
  return (
    <svg className="kabin-bot" viewBox="0 0 144 126" aria-hidden="true">
      <defs>
        <radialGradient id={id + '-shell'} cx=".42" cy=".23" r=".8">
          <stop stopColor="white" /><stop offset=".5" stopColor="#fafaff" />
          <stop offset=".8" stopColor="#d5dcff" /><stop offset=".96" stopColor="#a89af1" />
          <stop offset="1" stopColor="#e8cdff" />
        </radialGradient>
        <linearGradient id={id + '-band'} x2=".28" y2="1">
          <stop stopColor="#aca6ff" /><stop offset=".48" stopColor="#7054ef" /><stop offset="1" stopColor="#4624ad" />
        </linearGradient>
        <linearGradient id={id + '-glass'} x2=".25" y2="1">
          <stop stopColor="#5854a4" /><stop offset=".48" stopColor="#15163b" /><stop offset=".88" stopColor="#232151" /><stop offset="1" stopColor="#6357ac" />
        </linearGradient>
        <linearGradient id={id + '-led'} x2="0" y2="1">
          <stop stopColor="#e1ffff" /><stop offset="1" stopColor="#50e4ff" />
        </linearGradient>
      </defs>
      <g transform="rotate(-6 72 68)">
        <path d="M71 32Q70 18 84 12" fill="none" stroke={paint('band')} strokeWidth="5" />
        <circle cx="86" cy="11" r="8" fill={paint('band')} /><ellipse cx="84" cy="8" rx="3" ry="2" fill="white" opacity=".75" />
        <rect x="6" y="55" width="132" height="39" rx="16" fill={paint('band')} />
        <path d="M11 70q0-7 7-9m110 1q5 4 5 10" stroke="#cbc9ff" strokeWidth="3" strokeLinecap="round" fill="none" />
        <rect x="16" y="24" width="112" height="90" rx="42" fill={paint('shell')} stroke="#fff" strokeWidth="1.5" />
        <rect x="27" y="44" width="90" height="56" rx="27" fill={paint('glass')} stroke="#afaaf0" strokeWidth="2" />
        <path d="M38 60q7-12 23-10h22" stroke="#fff" opacity=".24" strokeLinecap="round" strokeWidth="4" fill="none" />
        <g className="bot-eyes" fill={paint('led')}>
          <rect x="49" y="60" width="10" height="21" rx="5" />
          <rect x="85" y="60" width="10" height="21" rx="5" />
        </g>
        <path d="M66 79q6 7 12 0" fill="none" stroke="#90faff" strokeWidth="3.5" strokeLinecap="round" />
        <path d="M42 80h4m52 0h4" stroke="#ff99d7" strokeLinecap="round" strokeWidth="4" />
      </g>
    </svg>
  );
}
