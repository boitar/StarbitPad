// Geometry and material definitions from the verified v3 prototype.
const prototypeID: Record<string, string> = {dpadUp:"dup",dpadDown:"ddown",dpadLeft:"dleft",dpadRight:"dright"};
const standardID: Record<string, string> = {dup:"dpadUp",ddown:"dpadDown",dleft:"dpadLeft",dright:"dpadRight"};
const prototypeDevice = (ecosystem: string) => ecosystem === "switch1" ? "ns1" : ecosystem === "switch2" ? "ns2" : ecosystem;

type PrototypePin = "lt" | "rt" | "lb" | "rb" | "ls" | "rs" | "l3" | "r3" | "back" | "start" |
  "dup" | "ddown" | "dleft" | "dright" | "north" | "south" | "west" | "east";

function padOrders(ps: boolean): { left: readonly PrototypePin[]; right: readonly PrototypePin[] } {
  return {
    left: ps ? ["lt", "lb", "back", "dup", "dleft", "dright", "ddown", "ls", "l3"] : ["lt", "lb", "ls", "back", "l3", "dup", "dleft", "dright", "ddown"],
    right: ps ? ["rt", "rb", "start", "north", "east", "west", "south", "rs", "r3"] : ["rt", "rb", "north", "start", "east", "west", "south", "rs", "r3"],
  };
}

export function v3PinOrder(ecosystem: string) {
  const {left,right} = padOrders(ecosystem === "ps5");
  return {left:left.map(id => standardID[id] ?? id), right:right.map(id => standardID[id] ?? id)};
}

export function v3Glyph(ecosystem: string, id: string, bayx: boolean): string {
  const device = prototypeDevice(ecosystem);
  id = prototypeID[id] ?? id;
  const ps = device === "ps5";
  const ns = device === "ns1" || device === "ns2";
  const switchLabels = ns && bayx;
  const table: Record<string,string> = {
    lt: ps ? "L2" : ns ? "ZL" : "LT",
    lb: ps ? "L1" : ns ? "L" : "LB",
    ls: "LS",
    l3: "L3",
    dup: "↑",
    dleft: "←",
    dright: "→",
    ddown: "↓",
    back: ps ? "Create" : ns ? "−" : "Back",
    rt: ps ? "R2" : ns ? "ZR" : "RT",
    rb: ps ? "R1" : ns ? "R" : "RB",
    north: ps ? "△" : switchLabels ? "X" : "Y",
    east: ps ? "○" : switchLabels ? "A" : "B",
    south: ps ? "✕" : switchLabels ? "B" : "A",
    west: ps ? "□" : switchLabels ? "Y" : "X",
    rs: "RS",
    r3: "R3",
    start: ps ? "Opt" : ns ? "+" : "Start",
    m1: ps ? "RB背键" : (device === "ns2" || device === "ns1") ? "GR" : "P1",
    m2: ps ? "LB背键" : (device === "ns2" || device === "ns1") ? "GL" : "P2",
    m3: "P3",
    m4: "P4"
  };
  return table[id] || id;
}

export function renderV3Pad(ecosystem: string, isLight: boolean, selected: string|null, hovered: string|null, bayx: boolean): string {
  const device = prototypeDevice(ecosystem);
  const ps = device === "ps5";
  const ns1 = device === "ns1";
  const ns2 = device === "ns2";
  const state = {device,editingKey:selected && (prototypeID[selected] ?? selected),hoveredKey:hovered && (prototypeID[hovered] ?? hovered)};
  const {left:leftIds,right:rightIds} = padOrders(ps);
  const capGlyph = (id: string) => v3Glyph(ecosystem,id,bayx);
  // Physical button center coordinates in 420x310 viewBox
  const pt = {
    lt: { x: 118, y: 25 },
    lb: { x: 114, y: 46 },
    rt: { x: 302, y: 25 },
    rb: { x: 306, y: 46 },
    ls: ps ? { x: 160, y: 184 } : { x: 126, y: 124 },
    l3: ps ? { x: 160, y: 192 } : { x: 126, y: 132 },
    dup: ps ? { x: 122, y: 106 } : { x: 158, y: 168 },
    dleft: ps ? { x: 104, y: 124 } : { x: 140, y: 186 },
    dright: ps ? { x: 140, y: 124 } : { x: 176, y: 186 },
    ddown: ps ? { x: 122, y: 142 } : { x: 158, y: 204 },
    north: { x: 294, y: 104 },
    west: { x: 272, y: 126 },
    east: { x: 316, y: 126 },
    south: { x: 294, y: 148 },
    rs: { x: 260, y: 184 },
    r3: { x: 260, y: 192 },
    back: ps ? { x: 154, y: 84 } : { x: 182, y: 118 },
    start: ps ? { x: 266, y: 84 } : { x: 238, y: 118 }
  };

  // Non-crossing edge anchor points for clean parallel engineering callout lines
  const anchor = {
    ...pt,
    ls: ps ? { x: 154, y: 172 } : { x: 122, y: 106 },
    l3: ps ? { x: 160, y: 192 } : { x: 126, y: 134 },
    rs: { x: 266, y: 172 },
    r3: { x: 260, y: 192 },
    dleft: ps ? { x: 96, y: 124 } : { x: 132, y: 186 },
    dright: ps ? { x: 146, y: 128 } : { x: 182, y: 190 },
    ddown: ps ? { x: 122, y: 148 } : { x: 158, y: 210 },
    east: { x: 324, y: 126 },
    west: { x: 264, y: 130 },
    south: { x: 294, y: 154 }
  };

  // Rich Multi-Stop Studio Materials & Filters
  const defs = `
    <defs>
      <filter id="floorBlur" x="-30%" y="-30%" width="160%" height="160%">
        <feGaussianBlur stdDeviation="16" />
      </filter>
      <filter id="gripShadow" x="-25%" y="-25%" width="150%" height="150%">
        <feGaussianBlur stdDeviation="7" />
      </filter>
      <filter id="partDrop" x="-20%" y="-20%" width="140%" height="140%">
        <feDropShadow dx="0" dy="2.5" stdDeviation="2.5" flood-color="#000000" flood-opacity="0.55" />
      </filter>
      <filter id="amberGlow" x="-40%" y="-40%" width="180%" height="180%">
        <feGaussianBlur stdDeviation="3" result="b" />
        <feMerge><feMergeNode in="b"/><feMergeNode in="SourceGraphic"/></feMerge>
      </filter>

      <!-- Shell Gradients per Hardware Family -->
      <linearGradient id="xboxBodyGrad" x1="0.5" y1="0" x2="0.5" y2="1">
        <stop offset="0%" stop-color="${isLight ? "#f4f3ef" : "#383b44"}" />
        <stop offset="22%" stop-color="${isLight ? "#e6e4de" : "#272a31"}" />
        <stop offset="72%" stop-color="${isLight ? "#d2cfc7" : "#191b20"}" />
        <stop offset="100%" stop-color="${isLight ? "#bfbbb2" : "#111216"}" />
      </linearGradient>
      <radialGradient id="gripHighlightL" cx="28%" cy="36%" r="55%">
        <stop offset="0%" stop-color="#ffffff" stop-opacity="${isLight ? 0.65 : 0.11}" />
        <stop offset="100%" stop-color="#ffffff" stop-opacity="0" />
      </radialGradient>
      <radialGradient id="gripHighlightR" cx="72%" cy="36%" r="55%">
        <stop offset="0%" stop-color="#ffffff" stop-opacity="${isLight ? 0.65 : 0.11}" />
        <stop offset="100%" stop-color="#ffffff" stop-opacity="0" />
      </radialGradient>

      <!-- PS5 Ivory Pearl White & Obsidian Core -->
      <linearGradient id="ps5PearlGrad" x1="0.5" y1="0" x2="0.5" y2="1">
        <stop offset="0%" stop-color="#fbfcfe" />
        <stop offset="35%" stop-color="#e5e7ee" />
        <stop offset="80%" stop-color="#c8ccd8" />
        <stop offset="100%" stop-color="#aeb3c2" />
      </linearGradient>
      <linearGradient id="ps5CoreGrad" x1="0.5" y1="0" x2="0.5" y2="1">
        <stop offset="0%" stop-color="#282a32" />
        <stop offset="100%" stop-color="#111216" />
      </linearGradient>
      <linearGradient id="ps5PadGrad" x1="0.5" y1="0" x2="0.5" y2="1">
        <stop offset="0%" stop-color="#f5f6fa" />
        <stop offset="100%" stop-color="#d5d8e2" />
      </linearGradient>

      <!-- Switch 2 Pro Two-Tone Silver Crown + Charcoal Body -->
      <linearGradient id="ns2CrownGrad" x1="0.5" y1="0" x2="0.5" y2="1">
        <stop offset="0%" stop-color="#e3e4e8" />
        <stop offset="60%" stop-color="#bcbec6" />
        <stop offset="100%" stop-color="#989aa3" />
      </linearGradient>
      <linearGradient id="ns2CharcoalGrad" x1="0.5" y1="0" x2="0.5" y2="1">
        <stop offset="0%" stop-color="#2c2e35" />
        <stop offset="65%" stop-color="#1c1e23" />
        <stop offset="100%" stop-color="#111216" />
      </linearGradient>

      <!-- Switch 1 Translucent Smoked Pro Body -->
      <linearGradient id="ns1SmokeGrad" x1="0.5" y1="0" x2="0.5" y2="1">
        <stop offset="0%" stop-color="#353840" />
        <stop offset="55%" stop-color="#22242a" />
        <stop offset="100%" stop-color="#141519" />
      </linearGradient>

      <!-- Metallic Trigger, Anti-Friction Ring & Concave Stick Dome -->
      <linearGradient id="metalShoulder" x1="0" y1="0" x2="0" y2="1">
        <stop offset="0%" stop-color="#4e525e" />
        <stop offset="45%" stop-color="#2d3038" />
        <stop offset="100%" stop-color="#181a1f" />
      </linearGradient>
      <linearGradient id="goldAccentRing" x1="0" y1="0" x2="1" y2="1">
        <stop offset="0%" stop-color="#fae09e" />
        <stop offset="50%" stop-color="#d99736" />
        <stop offset="100%" stop-color="#7c5012" />
      </linearGradient>
      <linearGradient id="silverRing" x1="0" y1="0" x2="1" y2="1">
        <stop offset="0%" stop-color="#eef0f5" />
        <stop offset="50%" stop-color="#8c92a0" />
        <stop offset="100%" stop-color="#3c404a" />
      </linearGradient>
      <radialGradient id="stickWell" cx="50%" cy="50%" r="50%">
        <stop offset="0%" stop-color="#07080a" />
        <stop offset="82%" stop-color="#13151a" />
        <stop offset="100%" stop-color="#2a2d36" />
      </radialGradient>
      <radialGradient id="stickConcaveCap" cx="62%" cy="65%" r="60%">
        <stop offset="0%" stop-color="#3a3e48" />
        <stop offset="68%" stop-color="#1e2026" />
        <stop offset="100%" stop-color="#2f323c" />
      </radialGradient>
      <radialGradient id="crystalKeyDome" cx="38%" cy="28%" r="68%">
        <stop offset="0%" stop-color="#4c505e" />
        <stop offset="58%" stop-color="#262931" />
        <stop offset="100%" stop-color="#16181d" />
      </radialGradient>
      <radialGradient id="psCrystalDome" cx="36%" cy="26%" r="70%">
        <stop offset="0%" stop-color="#ffffff" />
        <stop offset="62%" stop-color="#dfe2ec" />
        <stop offset="100%" stop-color="#b8bdd0" />
      </radialGradient>
      <linearGradient id="oledGlass" x1="0" y1="0" x2="1" y2="1">
        <stop offset="0%" stop-color="#181c24" />
        <stop offset="50%" stop-color="#090b0f" />
        <stop offset="100%" stop-color="#131720" />
      </linearGradient>
      <linearGradient id="activeBeamL" x1="0" y1="0" x2="1" y2="0">
        <stop offset="0%" stop-color="#f7c873" stop-opacity="0.95" />
        <stop offset="100%" stop-color="#e8ac4e" stop-opacity="0.45" />
      </linearGradient>
      <linearGradient id="activeBeamR" x1="1" y1="0" x2="0" y2="0">
        <stop offset="0%" stop-color="#f7c873" stop-opacity="0.95" />
        <stop offset="100%" stop-color="#e8ac4e" stop-opacity="0.45" />
      </linearGradient>
    </defs>
  `;

  // Leader Lines (100% Zero-Crossing Parallel Laser Callouts)
  const rowY = [22, 55, 88, 121, 154, 187, 220, 253, 286];
  let leaders = `<g fill="none">`;
  leftIds.forEach((id, i) => {
    const hi = state.editingKey === id || state.hoveredKey === id;
    const elbowX = 34;
    leaders += `
      <polyline points="2,${rowY[i]} ${elbowX},${rowY[i]} ${anchor[id].x},${anchor[id].y}"
        stroke="${hi ? "url(#activeBeamL)" : "var(--leader-idle)"}"
        stroke-width="${hi ? 1.8 : 1}"
        ${hi ? 'filter="url(#amberGlow)"' : ""} />
      <circle cx="${anchor[id].x}" cy="${anchor[id].y}" r="${hi ? 3 : 1.6}" fill="${hi ? "#f7c873" : "var(--leader-idle)"}" />
    `;
  });
  rightIds.forEach((id, i) => {
    const hi = state.editingKey === id || state.hoveredKey === id;
    const elbowX = 386;
    leaders += `
      <polyline points="418,${rowY[i]} ${elbowX},${rowY[i]} ${anchor[id].x},${anchor[id].y}"
        stroke="${hi ? "url(#activeBeamR)" : "var(--leader-idle)"}"
        stroke-width="${hi ? 1.8 : 1}"
        ${hi ? 'filter="url(#amberGlow)"' : ""} />
      <circle cx="${anchor[id].x}" cy="${anchor[id].y}" r="${hi ? 3 : 1.6}" fill="${hi ? "#f7c873" : "var(--leader-idle)"}" />
    `;
  });
  leaders += `</g>`;

  // Realistic Dual Contact Shadows on Studio Desk
  const studioShadows = `
    <g opacity="var(--contact-shadow-opacity)">
      <ellipse cx="210" cy="264" rx="136" ry="22" fill="#000000" filter="url(#floorBlur)" />
      <ellipse cx="104" cy="268" rx="34" ry="11" fill="#000000" filter="url(#gripShadow)" />
      <ellipse cx="316" cy="268" rx="34" ry="11" fill="#000000" filter="url(#gripShadow)" />
    </g>
  `;

  // Sculpted Triggers & Bumpers (Behind Top Rim of Chassis)
  const spotCls = (id: string) => `pad-spot ${state.editingKey === id ? "selected" : ""} ${state.hoveredKey === id ? "hovered" : ""}`;
  const shoulders = `
    <g class="${spotCls("lt")}" data-id="lt">
      <path d="M88 35 C88 19, 100 13, 122 13 L142 15 C147 16, 149 23, 148 35 Z" fill="url(#metalShoulder)" stroke="rgba(255,255,255,0.22)" stroke-width="1.1" />
      <path d="M93 21 C102 16, 122 15, 142 17" stroke="rgba(255,255,255,0.38)" stroke-width="1" fill="none" stroke-linecap="round" />
      <rect class="spot-ring" x="86" y="11" width="64" height="24" rx="8" fill="none" stroke="#f7c873" stroke-width="1.6" />
      <text x="118" y="26" fill="#e8eaef" font-family="var(--font-mono)" font-size="9.5" font-weight="700" text-anchor="middle">${capGlyph("lt")}</text>
    </g>
    <g class="${spotCls("rt")}" data-id="rt">
      <path d="M332 35 C332 19, 320 13, 298 13 L278 15 C273 16, 271 23, 272 35 Z" fill="url(#metalShoulder)" stroke="rgba(255,255,255,0.22)" stroke-width="1.1" />
      <path d="M327 21 C318 16, 298 15, 278 17" stroke="rgba(255,255,255,0.38)" stroke-width="1" fill="none" stroke-linecap="round" />
      <rect class="spot-ring" x="270" y="11" width="64" height="24" rx="8" fill="none" stroke="#f7c873" stroke-width="1.6" />
      <text x="302" y="26" fill="#e8eaef" font-family="var(--font-mono)" font-size="9.5" font-weight="700" text-anchor="middle">${capGlyph("rt")}</text>
    </g>
    <g class="${spotCls("lb")}" data-id="lb">
      <path d="M76 58 C80 41, 98 37, 146 37 L150 56 Z" fill="url(#metalShoulder)" stroke="rgba(255,255,255,0.26)" stroke-width="1.1" />
      <rect class="spot-ring" x="75" y="36" width="76" height="20" rx="7" fill="none" stroke="#f7c873" stroke-width="1.6" />
      <text x="114" y="48.5" fill="#f3f4f6" font-family="var(--font-mono)" font-size="9.5" font-weight="700" text-anchor="middle">${capGlyph("lb")}</text>
    </g>
    <g class="${spotCls("rb")}" data-id="rb">
      <path d="M344 58 C340 41, 322 37, 274 37 L270 56 Z" fill="url(#metalShoulder)" stroke="rgba(255,255,255,0.26)" stroke-width="1.1" />
      <rect class="spot-ring" x="269" y="36" width="76" height="20" rx="7" fill="none" stroke="#f7c873" stroke-width="1.6" />
      <text x="306" y="48.5" fill="#f3f4f6" font-family="var(--font-mono)" font-size="9.5" font-weight="700" text-anchor="middle">${capGlyph("rb")}</text>
    </g>
  `;

  // Hardware-Specific 3D Sculpted Chassis
  let chassis = "";
  if (ps) {
    // Sony PS5 DualSense: Sculpted Two-Tone Pearl White Wings + Matte Black Core + Lightbar Slits + Frosted Touchpad
    chassis = `
      <!-- Obsidian Lower Core -->
      <path d="M114 176 L306 176 C318 192, 326 248, 308 264 C294 270, 278 242, 260 218 L160 218 C142 242, 126 270, 112 264 C94 248, 102 192, 114 176 Z"
            fill="url(#ps5CoreGrad)" stroke="#0b0c0f" stroke-width="1.2" />
      <!-- Pearl White Outer Sculpted Wings -->
      <path d="M108 60 C148 52, 272 52, 312 60 C352 69, 376 122, 370 198 C366 242, 348 268, 328 266 C314 264, 306 238, 294 214 C284 196, 274 172, 262 162 L158 162 C146 172, 136 196, 126 214 C114 238, 106 264, 92 266 C72 268, 54 242, 50 198 C44 122, 68 69, 108 60 Z"
            fill="url(#ps5PearlGrad)" stroke="rgba(255,255,255,0.65)" stroke-width="1.2" filter="url(#partDrop)" />
      <!-- Ambient Blue/Amber Lightbar Glow Seams -->
      <path d="M150 61 L160 108" stroke="#5ea2ff" stroke-width="2.2" stroke-linecap="round" opacity="0.85" />
      <path d="M270 61 L260 108" stroke="#5ea2ff" stroke-width="2.2" stroke-linecap="round" opacity="0.85" />
      <!-- Trapezoid Matte Touchpad -->
      <path d="M153 58 L267 58 L257 109 C256 112, 253 114, 249 114 L171 114 C167 114, 164 112, 163 109 Z"
            fill="url(#ps5PadGrad)" stroke="rgba(40,44,54,0.28)" stroke-width="1.2" />
      <!-- Speaker Micro-grille & PS Mute Bar -->
      <g fill="#555a66" opacity="0.65">
        <circle cx="204" cy="132" r="1" /><circle cx="210" cy="132" r="1" /><circle cx="216" cy="132" r="1" />
        <circle cx="207" cy="136" r="1" /><circle cx="213" cy="136" r="1" />
      </g>
      <rect x="203" y="150" width="14" height="3.5" rx="1.7" fill="#e8ac4e" opacity="0.85" />
    `;
  } else if (ns2) {
    // Nintendo Switch 2 Pro: Signature Seamless Light-Silver Top Crown + Deep Matte Charcoal Grips + Amber 'C' Button + Green Player LED
    chassis = `
      <path d="M104 58 C146 50, 274 50, 316 58 C354 66, 376 122, 368 198 C363 242, 342 264, 320 260 C300 256, 288 218, 266 208 L154 208 C132 218, 120 256, 100 260 C78 264, 57 242, 52 198 C44 122, 66 66, 104 58 Z"
            fill="url(#ns2CharcoalGrad)" stroke="rgba(255,255,255,0.16)" stroke-width="1.3" filter="url(#partDrop)" />
      <path d="M104 58 C146 50, 274 50, 316 58 C354 66, 376 122, 368 198 L52 198 C44 122, 66 66, 104 58 Z" fill="url(#gripHighlightL)" />
      <path d="M104 58 C146 50, 274 50, 316 58 C354 66, 376 122, 368 198 L52 198 C44 122, 66 66, 104 58 Z" fill="url(#gripHighlightR)" />
      <!-- NS2 Seamless Light Silver Top Crown Bridge -->
      <path d="M98 60 C144 50, 276 50, 322 60 C338 64, 350 74, 356 86 C304 73, 116 73, 64 86 C70 74, 82 64, 98 60 Z"
            fill="url(#ns2CrownGrad)" stroke="#ffffff" stroke-opacity="0.45" stroke-width="1" />
      <!-- Capture, Home Ring & Signature NS2 'C' Key -->
      <rect x="184" y="142" width="12" height="12" rx="2.5" fill="#252830" stroke="rgba(255,255,255,0.22)" stroke-width="1" />
      <circle cx="190" cy="148" r="3" fill="#14161a" />
      <circle cx="230" cy="148" r="6.5" fill="#252830" stroke="rgba(255,255,255,0.28)" stroke-width="1.2" />
      <rect x="203" y="160" width="14" height="12" rx="3.5" fill="url(#goldAccentRing)" stroke="#ffe5a8" stroke-width="0.9" filter="url(#partDrop)" />
      <text x="210" y="166.5" fill="#191206" font-family="var(--font-mono)" font-size="8" font-weight="800" text-anchor="middle" dominant-baseline="central">C</text>
      <!-- Bottom Player 1 Active Green LED -->
      <circle cx="198" cy="201" r="1.8" fill="#46c98b" /><circle cx="206" cy="201" r="1.5" fill="#323640" />
      <circle cx="214" cy="201" r="1.5" fill="#323640" /><circle cx="222" cy="201" r="1.5" fill="#323640" />
    `;
  } else if (ns1) {
    // Nintendo Switch 1 Pro: Translucent Smoked Polycarbonate + Textured Charcoal Grips
    chassis = `
      <path d="M104 60 C146 52, 274 52, 316 60 C354 68, 374 124, 366 196 C361 238, 340 258, 318 255 C298 252, 286 216, 264 206 L156 206 C134 216, 122 252, 102 255 C80 258, 59 238, 54 196 C46 124, 66 68, 104 60 Z"
            fill="url(#ns1SmokeGrad)" stroke="rgba(255,255,255,0.2)" stroke-width="1.3" filter="url(#partDrop)" />
      <!-- Subtle Internal Translucent Ribbing -->
      <circle cx="126" cy="124" r="32" fill="none" stroke="rgba(255,255,255,0.04)" stroke-width="3" />
      <circle cx="294" cy="126" r="34" fill="none" stroke="rgba(255,255,255,0.04)" stroke-width="3" />
      <!-- Textured Matte Grip Sleeves -->
      <path d="M68 122 C84 140, 104 176, 120 236 C108 254, 84 258, 66 234 C52 212, 48 160, 68 122 Z" fill="#17191e" opacity="0.78" />
      <path d="M352 122 C336 140, 316 176, 300 236 C312 254, 336 258, 354 234 C368 212, 372 160, 352 122 Z" fill="#17191e" opacity="0.78" />
      <rect x="186" y="142" width="11" height="11" rx="2" fill="#282b33" stroke="rgba(255,255,255,0.2)" stroke-width="1" />
      <circle cx="228" cy="147.5" r="6" fill="#282b33" stroke="rgba(255,255,255,0.24)" stroke-width="1.1" />
      <circle cx="202" cy="199" r="1.8" fill="#46c98b" /><circle cx="210" cy="199" r="1.5" fill="#323640" /><circle cx="218" cy="199" r="1.5" fill="#323640" />
    `;
  } else {
    // Classic Xbox Wireless / Elite Series Sculpted Matte Graphite Body:
    // Signature chamfered V-ridge around the glowing Nexus Guide emblem + Share button
    chassis = `
      <path d="M106 56 C148 48, 272 48, 314 56 C352 64, 375 120, 368 196 C363 240, 342 263, 320 260 C299 257, 288 218, 266 207 L154 207 C132 218, 121 257, 100 260 C78 263, 57 240, 52 196 C45 120, 68 64, 106 56 Z"
            fill="url(#xboxBodyGrad)" stroke="${isLight ? "rgba(25,23,19,0.22)" : "rgba(255,255,255,0.18)"}" stroke-width="1.3" filter="url(#partDrop)" />
      <!-- Studio Dual Rim Specular Volumetric Highlights -->
      <path d="M106 56 C148 48, 272 48, 314 56 C352 64, 375 120, 368 196 L52 196 C45 120, 68 64, 106 56 Z" fill="url(#gripHighlightL)" />
      <path d="M106 56 C148 48, 272 48, 314 56 C352 64, 375 120, 368 196 L52 196 C45 120, 68 64, 106 56 Z" fill="url(#gripHighlightR)" />
      <!-- Signature Xbox Series Sculpted Upper V-Chamfer Arch -->
      <path d="M144 52 C164 78, 184 96, 210 96 C236 96, 256 78, 276 52"
            fill="none" stroke="${isLight ? "rgba(0,0,0,0.09)" : "rgba(255,255,255,0.09)"}" stroke-width="1.2" />
      <!-- Top Edge Specular Highlight -->
      <path d="M110 56.5 C152 49, 268 49, 310 56.5" stroke="#ffffff" stroke-opacity="${isLight ? 0.9 : 0.35}" stroke-width="1.2" fill="none" stroke-linecap="round" />
      <!-- Ergonomic Grip Seam Contours -->
      <path d="M76 116 C94 142, 110 182, 118 242" stroke="${isLight ? "rgba(0,0,0,0.08)" : "rgba(255,255,255,0.06)"}" stroke-width="1.2" fill="none" />
      <path d="M344 116 C326 142, 310 182, 302 242" stroke="${isLight ? "rgba(0,0,0,0.08)" : "rgba(255,255,255,0.06)"}" stroke-width="1.2" fill="none" />

      <!-- Iconic Xbox Glowing Nexus Sphere Emblem -->
      <circle cx="210" cy="75" r="12.5" fill="#14161b" stroke="rgba(255,255,255,0.22)" stroke-width="1.1" filter="url(#partDrop)" />
      <circle cx="210" cy="75" r="9.5" fill="none" stroke="#f5f3ee" stroke-opacity="0.88" stroke-width="1.4" filter="url(#amberGlow)" />
      <path d="M205 70.5 C208 73, 212 73, 215 70.5 M204.5 79.5 C208 75.5, 212 75.5, 215.5 79.5" stroke="#f5f3ee" stroke-opacity="0.85" stroke-width="1.3" fill="none" stroke-linecap="round" />

      <!-- Center Share Pill Button -->
      <rect x="203" y="138" width="14" height="8" rx="4" fill="#1d2027" stroke="rgba(255,255,255,0.22)" stroke-width="1" />
      <path d="M210 140.5 v3.5 M208.5 142 l1.5 -1.5 l1.5 1.5" stroke="rgba(255,255,255,0.65)" stroke-width="0.9" fill="none" stroke-linecap="round" />
    `;
  }

  // 5-Layer 3D Thumbstick Assembly Builder (Socket + Anodized Metallic Ring + Concave Thumb Dome + Knurled Texture)
  const render3dStick = (stickId: string, pressId: string, cx: number, cy: number) => {
    const ringGrad = state.device === "xbox" ? "url(#goldAccentRing)" : "url(#silverRing)";
    return `
      <g class="${spotCls(stickId)}" data-id="${stickId}">
        <!-- Recessed Socket Well -->
        <circle cx="${cx}" cy="${cy}" r="27" fill="url(#stickWell)" stroke="rgba(255,255,255,0.1)" stroke-width="1" />
        <!-- Anodized Anti-Friction Metallic Ring -->
        <circle cx="${cx}" cy="${cy}" r="24.5" fill="none" stroke="${ringGrad}" stroke-width="2.2" opacity="0.9" />
        <!-- Sculpted Concave Rubber Thumb Cap -->
        <circle cx="${cx}" cy="${cy}" r="20.5" fill="url(#stickConcaveCap)" stroke="rgba(255,255,255,0.2)" stroke-width="1.1" filter="url(#partDrop)" />
        <!-- Tactile Knurled Grip Ring -->
        <circle cx="${cx}" cy="${cy}" r="17" fill="none" stroke="rgba(255,255,255,0.15)" stroke-width="1.4" stroke-dasharray="2 2.4" />
        <!-- Active Halo -->
        <circle class="spot-ring" cx="${cx}" cy="${cy}" r="26.5" fill="none" stroke="#f7c873" stroke-width="1.8" />
        <text x="${cx}" y="${cy - 8}" fill="rgba(255,255,255,0.6)" font-family="var(--font-mono)" font-size="7.5" font-weight="700" text-anchor="middle">${stickId.toUpperCase()}</text>
      </g>
      <g class="${spotCls(pressId)}" data-id="${pressId}">
        <circle cx="${cx}" cy="${cy + 5}" r="9.5" fill="rgba(12,13,17,0.72)" stroke="rgba(255,255,255,0.22)" stroke-width="1" />
        <circle class="spot-ring" cx="${cx}" cy="${cy + 5}" r="10.5" fill="none" stroke="#f7c873" stroke-width="1.6" />
        <text x="${cx}" y="${cy + 5.5}" fill="#f2f3f5" font-family="var(--font-mono)" font-size="7.8" font-weight="700" text-anchor="middle" dominant-baseline="central">${pressId.toUpperCase()}</text>
      </g>
    `;
  };

  // 3D Crystal Dome Face Buttons (with crescent specular reflection + PS5 clear acrylic symbols)
  const render3dFaceBtn = (id: string, cx: number, cy: number) => {
    const domeFill = ps ? "url(#psCrystalDome)" : "url(#crystalKeyDome)";
    const textFill = ps ? "#22252e" : "#f4f5f7";
    let glyphEl = "";
    if (!ps) {
      // Subtle classic Xbox ABXY color tint or crisp porcelain
      const tint = state.device === "xbox"
        ? (id === "south" ? "#6ee7a8" : id === "east" ? "#fca5a5" : id === "west" ? "#93c5fd" : "#fde08d")
        : textFill;
      glyphEl = `<text x="${cx}" y="${cy + 0.5}" fill="${tint}" font-family="var(--font-mono)" font-size="11" font-weight="800" text-anchor="middle" dominant-baseline="central">${capGlyph(id)}</text>`;
    } else if (id === "north") {
      glyphEl = `<polygon points="${cx},${cy - 5.2} ${cx - 5.2},${cy + 4.2} ${cx + 5.2},${cy + 4.2}" fill="none" stroke="#1f2430" stroke-width="1.7" stroke-linejoin="round" />`;
    } else if (id === "east") {
      glyphEl = `<circle cx="${cx}" cy="${cy}" r="5" fill="none" stroke="#c93b4b" stroke-width="1.7" />`;
    } else if (id === "south") {
      glyphEl = `<path d="M${cx - 4.4} ${cy - 4.4} L${cx + 4.4} ${cy + 4.4} M${cx + 4.4} ${cy - 4.4} L${cx - 4.4} ${cy + 4.4}" stroke="#3b76d4" stroke-width="1.8" stroke-linecap="round" />`;
    } else {
      glyphEl = `<rect x="${cx - 4.4}" y="${cy - 4.4}" width="8.8" height="8.8" rx="1.2" fill="none" stroke="#b052a8" stroke-width="1.7" />`;
    }

    return `
      <g class="${spotCls(id)}" data-id="${id}">
        <circle cx="${cx}" cy="${cy}" r="14.2" fill="#101216" opacity="0.65" />
        <circle cx="${cx}" cy="${cy}" r="12.6" fill="${domeFill}" stroke="rgba(255,255,255,0.3)" stroke-width="1.1" filter="url(#partDrop)" />
        <!-- Glass Crescent Specular Highlight -->
        <path d="M${cx - 7.5} ${cy - 4.5} A 9.5 9.5 0 0 1 ${cx + 7.5} ${cy - 4.5}" fill="none" stroke="#ffffff" stroke-opacity="${ps ? 0.85 : 0.35}" stroke-width="1.4" stroke-linecap="round" />
        <circle class="spot-ring" cx="${cx}" cy="${cy}" r="14.5" fill="none" stroke="#f7c873" stroke-width="1.8" />
        ${glyphEl}
      </g>
    `;
  };

  // Sculpted Metallic Dish D-Pad
  const dcx = pt.dup.x;
  const dcy = pt.dleft.y;
  const dpadDish = `
    <circle cx="${dcx}" cy="${dcy}" r="28" fill="url(#stickWell)" stroke="rgba(255,255,255,0.08)" stroke-width="1" />
  `;
  const renderDpadArm = (id: string, x: number, y: number, arrow: string) => `
    <g class="${spotCls(id)}" data-id="${id}">
      <rect x="${x - 8}" y="${y - 8}" width="16" height="16" rx="4.2" fill="${ps ? "url(#psCrystalDome)" : "url(#crystalKeyDome)"}" stroke="rgba(255,255,255,0.26)" stroke-width="1" filter="url(#partDrop)" />
      <rect class="spot-ring" x="${x - 9.5}" y="${y - 9.5}" width="19" height="19" rx="5.5" fill="none" stroke="#f7c873" stroke-width="1.6" />
      <text x="${x}" y="${y + 0.5}" fill="${ps ? "#1f2430" : "#e8eaef"}" font-family="var(--font-mono)" font-size="9.5" font-weight="700" text-anchor="middle" dominant-baseline="central">${arrow}</text>
    </g>
  `;

  const markup = `
    ${defs}
    ${studioShadows}
    ${shoulders}
    ${chassis}
    ${dpadDish}
    ${render3dStick("ls", "l3", pt.ls.x, pt.ls.y)}
    ${render3dStick("rs", "r3", pt.rs.x, pt.rs.y)}
    ${renderDpadArm("dup", pt.dup.x, pt.dup.y, "↑")}
    ${renderDpadArm("dleft", pt.dleft.x, pt.dleft.y, "←")}
    ${renderDpadArm("dright", pt.dright.x, pt.dright.y, "→")}
    ${renderDpadArm("ddown", pt.ddown.x, pt.ddown.y, "↓")}
    ${render3dFaceBtn("north", pt.north.x, pt.north.y)}
    ${render3dFaceBtn("west", pt.west.x, pt.west.y)}
    ${render3dFaceBtn("east", pt.east.x, pt.east.y)}
    ${render3dFaceBtn("south", pt.south.x, pt.south.y)}

    <!-- Sculpted System Pill Buttons (Back / Start) -->
    <g class="${spotCls("back")}" data-id="back">
      <rect x="${pt.back.x - 10.5}" y="${pt.back.y - 6.5}" width="21" height="13" rx="6.5" fill="url(#crystalKeyDome)" stroke="rgba(255,255,255,0.28)" stroke-width="1" filter="url(#partDrop)" />
      <rect class="spot-ring" x="${pt.back.x - 12}" y="${pt.back.y - 8}" width="24" height="16" rx="8" fill="none" stroke="#f7c873" stroke-width="1.6" />
      <text x="${pt.back.x}" y="${pt.back.y + 0.5}" fill="#f0f2f6" font-family="var(--font-mono)" font-size="8.5" font-weight="700" text-anchor="middle" dominant-baseline="central">${ns1 || ns2 ? "−" : "••"}</text>
    </g>
    <g class="${spotCls("start")}" data-id="start">
      <rect x="${pt.start.x - 10.5}" y="${pt.start.y - 6.5}" width="21" height="13" rx="6.5" fill="url(#crystalKeyDome)" stroke="rgba(255,255,255,0.28)" stroke-width="1" filter="url(#partDrop)" />
      <rect class="spot-ring" x="${pt.start.x - 12}" y="${pt.start.y - 8}" width="24" height="16" rx="8" fill="none" stroke="#f7c873" stroke-width="1.6" />
      <text x="${pt.start.x}" y="${pt.start.y + 0.5}" fill="#f0f2f6" font-family="var(--font-mono)" font-size="8.5" font-weight="700" text-anchor="middle" dominant-baseline="central">${ns1 || ns2 ? "+" : "≡"}</text>
    </g>

    ${leaders}
  `;

  return markup.replace(/data-id="(dup|ddown|dleft|dright)"/g, (_, id: string) => 'data-id="' + standardID[id] + '"');
}
