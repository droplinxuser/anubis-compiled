// Signs of an automated browser, sent along with the solved challenge.  The
// server only adds them up (lib/solver_signals.go): nobody is refused for
// them, and nothing that identifies a visitor is sent or kept.
//
// Format: 1.<letters>.<hash of the user agent>.<minutes from UTC>
// The letters and their meaning are listed in lib/solver_signals.go.

// FNV-1a, 32 bits: lets the server see whether the script's user agent is the
// one in the request header without sending it twice.
const fnv1a = (text: string): string => {
  let h = 0x811c9dc5;
  for (let i = 0; i < text.length; i++) {
    h = Math.imul(h ^ text.charCodeAt(i), 0x01000193);
  }
  return (h >>> 0).toString(16);
};

// What navigator.platform starts with on the system the user agent names.
// Systems with no clear rule (Linux desktops, consoles) are not judged.
const platforms: [RegExp, RegExp][] = [
  [/Windows NT/, /^Win/],
  [/iPhone|iPad|iPod/, /^(iPhone|iPad|iPod|Mac)/],
  [/Macintosh/, /^(Mac|iPad|iPhone)/],
  [/Android/, /^(Linux|Android|arm|aarch64|null$)/i],
];

// Why navigator.platform contradicts the user agent.
//   s  a PC's or server's Linux without a touch screen: what most automated
//      browsers run on, whatever system they name
//   d  a touch screen, a phone's or tablet's platform (an iPad's is MacIntel),
//      but the name of Windows or a Mac: a phone or tablet in desktop mode
//   p  anything else, for example an ARM computer or a Mac that names Windows
const mismatch = (ua: string, platform: string): string => {
  const touch = navigator.maxTouchPoints > 0;
  const pcLinux = /^Linux (x86_64|i[3-6]86)/.test(platform);
  if (pcLinux && !touch) return "s";
  const phone = touch && !pcLinux && !/^Win/.test(platform);
  return phone && /Windows NT|Macintosh/.test(ua) ? "d" : "p";
};

export const collectSignals = (): string => {
  let found = "";
  try {
    const ua = navigator.userAgent;
    if (navigator.webdriver) found += "w";
    if (!navigator.languages || navigator.languages.length === 0) found += "l";
    if (/Mobile/.test(ua) && navigator.maxTouchPoints === 0) found += "m";
    const rule = platforms.find(([name]) => name.test(ua));
    if (rule && navigator.platform && !rule[1].test(navigator.platform)) found += mismatch(ua, navigator.platform);
    if (window.outerWidth === 0 && window.outerHeight === 0) found += "z";
    if (document.documentElement.getBoundingClientRect().width === 0) found += "y";
    return `1.${found}.${fnv1a(ua)}.${-new Date().getTimezoneOffset()}`;
  } catch (err) {
    // Never in the way of the challenge.
    return "1.x..";
  }
};
