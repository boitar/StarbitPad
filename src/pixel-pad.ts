import xboxSprite from "../assets/controllers/xbox-pixel.png";
import ps5Sprite from "../assets/controllers/ps5-pixel.png";
import switch2Sprite from "../assets/controllers/switch2-pixel.png";
import switch1Sprite from "../assets/controllers/switch1-pixel.png";

export type PixelAnchor = {
  id: string;
  alias?: string;
  x: number;
  y: number;
  side: -1 | 1;
};

const sprites: Record<string, string> = {
  xbox: xboxSprite,
  ps5: ps5Sprite,
  switch2: switch2Sprite,
  switch1: switch1Sprite,
};

// Coordinates calibrated to the 480x340 pixel controller sprites (480x340 SVG viewBox)
const xboxAnchors: PixelAnchor[] = [
  { id: "lt", x: 146, y: 40, side: -1 },
  { id: "lb", x: 132, y: 60, side: -1 },
  { id: "l3", alias: "ls", x: 140, y: 118, side: -1 },
  { id: "back", x: 211, y: 118, side: -1 },
  { id: "dpadUp", x: 187, y: 158, side: -1 },
  { id: "dpadLeft", x: 169, y: 176, side: -1 },
  { id: "dpadRight", x: 205, y: 176, side: -1 },
  { id: "dpadDown", x: 187, y: 194, side: -1 },
  { id: "rt", x: 334, y: 40, side: 1 },
  { id: "rb", x: 348, y: 60, side: 1 },
  { id: "north", x: 338, y: 94, side: 1 },
  { id: "start", x: 268, y: 118, side: 1 },
  { id: "west", x: 313, y: 119, side: 1 },
  { id: "east", x: 363, y: 119, side: 1 },
  { id: "south", x: 338, y: 145, side: 1 },
  { id: "r3", alias: "rs", x: 291, y: 174, side: 1 },
];

const ps5Anchors: PixelAnchor[] = [
  { id: "lt", x: 122, y: 50, side: -1 },
  { id: "lb", x: 116, y: 62, side: -1 },
  { id: "back", x: 148, y: 74, side: -1 },
  { id: "dpadUp", x: 119, y: 96, side: -1 },
  { id: "dpadLeft", x: 100, y: 115, side: -1 },
  { id: "dpadRight", x: 138, y: 115, side: -1 },
  { id: "dpadDown", x: 119, y: 134, side: -1 },
  { id: "l3", alias: "ls", x: 176, y: 168, side: -1 },
  { id: "rt", x: 358, y: 50, side: 1 },
  { id: "rb", x: 364, y: 62, side: 1 },
  { id: "start", x: 331, y: 74, side: 1 },
  { id: "north", x: 360, y: 90, side: 1 },
  { id: "west", x: 334, y: 116, side: 1 },
  { id: "east", x: 386, y: 116, side: 1 },
  { id: "south", x: 360, y: 141, side: 1 },
  { id: "r3", alias: "rs", x: 304, y: 168, side: 1 },
];

const switchAnchors: PixelAnchor[] = [
  { id: "lt", x: 144, y: 40, side: -1 },
  { id: "lb", x: 136, y: 56, side: -1 },
  { id: "l3", alias: "ls", x: 135, y: 118, side: -1 },
  { id: "back", x: 190, y: 90, side: -1 },
  { id: "dpadUp", x: 184, y: 154, side: -1 },
  { id: "dpadLeft", x: 166, y: 172, side: -1 },
  { id: "dpadRight", x: 202, y: 172, side: -1 },
  { id: "dpadDown", x: 184, y: 190, side: -1 },
  { id: "rt", x: 336, y: 40, side: 1 },
  { id: "rb", x: 344, y: 56, side: 1 },
  { id: "north", x: 344, y: 94, side: 1 },
  { id: "start", x: 288, y: 90, side: 1 },
  { id: "west", x: 314, y: 120, side: 1 },
  { id: "east", x: 373, y: 120, side: 1 },
  { id: "south", x: 344, y: 148, side: 1 },
  { id: "r3", alias: "rs", x: 290, y: 172, side: 1 },
];

export function spriteForEcosystem(ecosystem: string): string {
  return sprites[ecosystem] ?? sprites.xbox!;
}

function anchorsFor(ecosystem: string): PixelAnchor[] {
  if (ecosystem === "ps5") return ps5Anchors;
  if (ecosystem.startsWith("switch")) return switchAnchors;
  return xboxAnchors;
}

export function renderPixelPad(ecosystem: string): string {
  const sprite = spriteForEcosystem(ecosystem);
  const anchors = anchorsFor(ecosystem);
  const dots = anchors
    .map(anchor => {
      const edgeX = anchor.side < 0 ? 6 : 474;
      const elbowX = anchor.x + anchor.side * 14;
      const aliasAttr = anchor.alias ? ` data-alias="${anchor.alias}"` : "";
      return `<g class="pad-spot pixel-anchor" data-id="${anchor.id}"${aliasAttr} shape-rendering="crispEdges">
        <path class="pixel-leader" d="M${anchor.x} ${anchor.y}H${elbowX}L${edgeX} ${anchor.y}"/>
        <rect class="pixel-anchor-ring" x="${anchor.x - 6}" y="${anchor.y - 6}" width="12" height="12"/>
        <rect class="pixel-anchor-dot" x="${anchor.x - 2}" y="${anchor.y - 2}" width="4" height="4"/>
        <rect class="pixel-anchor-hit" x="${anchor.x - 11}" y="${anchor.y - 11}" width="22" height="22"/>
      </g>`;
    })
    .join("");

  return `<image class="pixel-controller-art" href="${sprite}" x="0" y="0" width="480" height="340" preserveAspectRatio="xMidYMid meet" image-rendering="pixelated"/><g class="pixel-anchor-layer">${dots}</g>`;
}
