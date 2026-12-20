const paths = {
  concat: "M3 5h8v14H3z M14 5h7v14h-7z M6 9v6l3-3z M17 9v6l2-3z",
  convert: "M3 8h17l-5-5 M21 16H4l5 5",
  batch: "M4 6h1m4 0h11 M4 12h1m4 0h11 M4 18h1m4 0h11",
  file: "M4 3h10l5 5v13H4z M14 3v6h5 M10 11v6l4-3z",
  folder: "M2 6a2 2 0 012-2h6l3 3h7a2 2 0 012 2v9a2 2 0 01-2 2H4a2 2 0 01-2-2z M2 10h20",
  up: "M6 15l6-6 6 6",
  down: "M6 9l6 6 6-6",
  close: "M6 6l12 12M18 6L6 18",
  play: "M6 4v16l13-8z",
  plus: "M4 12h16M12 4v16",
  check: "M4 12l5 5L20 6",
  retry: "M3 4v6h6 M3 10a9 9 0 119 11 9 9 0 01-8-5",
  alert: "M12 3L2 21h20z M12 10v4m0 3v.2",
  grip: "M9 5h.1M15 5h.1M9 12h.1M15 12h.1M9 19h.1M15 19h.1",
}

export function Icon({ name }: { name: keyof typeof paths }) {
  return <svg className="icon" aria-hidden="true" viewBox="0 0 24 24" fill="none" stroke="currentColor"
    strokeWidth={name === "grip" ? 3 : 1.8} strokeLinecap="round" strokeLinejoin="round">
    <path d={paths[name]} />
  </svg>
}

export function Logo() {
  return <svg width="35" height="35" viewBox="0 0 36 36" aria-hidden="true">
    <rect width="36" height="36" rx="10" fill="#0c857c"/>
    <path fill="none" stroke="#90f3df" strokeWidth="4" strokeLinecap="round" d="M9 10v10a8 8 0 0 0 14 5"/>
    <path fill="white" d="M17 8q-2-1-2 1v12q0 2 2 1l10-6q2-1 0-2z"/>
  </svg>
}

export function VideoArtwork({ convert }: { convert: boolean }) {
  return <svg aria-hidden="true" viewBox="0 0 170 110" className="artwork">
    <ellipse cx="85" cy="99" rx="63" ry="5" fill="currentColor" opacity=".09"/>
    <g fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round">
      <path d="M9 54h9m-4-5v10M139 18h10m-5-5v10M153 75h7m-3-4v8"/>
      <circle cx="35" cy="17" r="3"/><circle cx="138" cy="88" r="2"/>
    </g>
    <g transform="rotate(-10 80 54)">
      <rect x="28" y="23" width="93" height="65" rx="8" fill="#145b5b"/>
      <rect x="28" y="23" width="93" height="65" rx="8" fill="none" stroke="#37bfb1" strokeWidth="1.5"/>
      <path d="M35 30h80m-80 51h80" stroke="#8be9d8" strokeWidth="5" strokeDasharray="6 5"/>
    </g>
    <g transform="rotate(6 94 62)">
      <rect x="47" y="30" width="93" height="63" rx="9" fill="#1eae9d" stroke="var(--surface)" strokeWidth="3"/>
      <path d="M55 32h77q6 0 6 7v4H49v-4q0-7 6-7" fill="#66ddca"/>
      <path d="M57 37h73" stroke="#12675e" strokeWidth="4" strokeDasharray="6 5"/>
      {convert ? <path d={paths.convert} transform="translate(75 48) scale(1.55)" stroke="white" strokeWidth="2.5" strokeLinejoin="round" fill="none"/>
        : <path d="M85 54q0-4 4-2l19 12q3 2 0 4L89 80q-4 2-4-2z" fill="#fff"/>}
    </g>
  </svg>
}
