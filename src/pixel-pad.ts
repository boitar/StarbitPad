import xboxSprite from "../assets/controllers/xbox-pixel.png";
import ps5Sprite from "../assets/controllers/ps5-pixel.png";
import switch2Sprite from "../assets/controllers/switch2-pixel.png";
import switch1Sprite from "../assets/controllers/switch1-pixel.png";
import { v3Glyph } from "./v3-pad";

type Pin = { id: string; x: number; y: number; label: string; direction: number };

const sprites: Record<string, string> = {
  xbox: xboxSprite,
  ps5: ps5Sprite,
  switch2: switch2Sprite,
  switch1: switch1Sprite,
};

const xboxPins: Pin[] = [
  { id: "lb", x: 26, y: 16, label: "LB", direction: -1 },
  { id: "ls", x: 29, y: 35, label: "LS", direction: -1 },
  { id: "dpad", x: 39, y: 52, label: "D-PAD", direction: -1 },
  { id: "rb", x: 74, y: 16, label: "RB", direction: 1 },
  { id: "north", x: 69, y: 28, label: "Y", direction: 1 },
  { id: "west", x: 63, y: 36, label: "X", direction: -1 },
  { id: "east", x: 75, y: 36, label: "B", direction: 1 },
  { id: "south", x: 69, y: 44, label: "A", direction: 1 },
  { id: "rs", x: 60, y: 52, label: "RS", direction: 1 },
  { id: "back", x: 44, y: 35, label: "VIEW", direction: -1 },
  { id: "start", x: 56, y: 35, label: "MENU", direction: 1 },
];

const ps5Pins: Pin[] = [
  { id: "lb", x: 24, y: 20, label: "L1", direction: -1 },
  { id: "dpad", x: 25, y: 38, label: "D-PAD", direction: -1 },
  { id: "ls", x: 37, y: 52, label: "L3", direction: -1 },
  { id: "rb", x: 76, y: 20, label: "R1", direction: 1 },
  { id: "north", x: 75, y: 31, label: "△", direction: 1 },
  { id: "west", x: 69, y: 39, label: "□", direction: -1 },
  { id: "east", x: 80, y: 39, label: "○", direction: 1 },
  { id: "south", x: 75, y: 47, label: "✕", direction: 1 },
  { id: "rs", x: 63, y: 52, label: "R3", direction: 1 },
  { id: "back", x: 31, y: 26, label: "CREATE", direction: -1 },
  { id: "start", x: 69, y: 26, label: "OPTIONS", direction: 1 },
];

const switchPins: Pin[] = [
  { id: "lb", x: 29, y: 15, label: "L", direction: -1 },
  { id: "ls", x: 28, y: 35, label: "LS", direction: -1 },
  { id: "dpad", x: 38, y: 53, label: "D-PAD", direction: -1 },
  { id: "rb", x: 71, y: 15, label: "R", direction: 1 },
  { id: "north", x: 71, y: 29, label: "X", direction: 1 },
  { id: "west", x: 65, y: 37, label: "Y", direction: -1 },
  { id: "east", x: 77, y: 37, label: "A", direction: 1 },
  { id: "south", x: 71, y: 45, label: "B", direction: 1 },
  { id: "rs", x: 60, y: 53, label: "RS", direction: 1 },
  { id: "back", x: 40, y: 29, label: "−", direction: -1 },
  { id: "start", x: 60, y: 29, label: "+", direction: 1 },
];

function marker(pin: Pin, ecosystem: string, bayx: boolean, selected: string | null, hovered: string | null): string {
  const x = pin.x * 4.8;
  const y = pin.y * 3.4;
  const dx = pin.direction * 14;
  const endX = x + dx;
  const endY = y - 12;
  const activeClass = `${selected === pin.id || (pin.id === "ls" && selected === "l3") ? "selected" : ""} ${hovered === pin.id ? "hovered" : ""}`;
  if (pin.id === "dpad") {
    return `<g class="pad-spot pixel-pad-spot ${activeClass}" data-id="dpadUp" aria-label="十字键" shape-rendering="crispEdges"><path class="pixel-leader" d="M${x} ${y}h${dx}v-12"/><rect class="pixel-dot" x="${x - 2}" y="${y - 2}" width="4" height="4"/><text x="${endX}" y="${endY - 3}" text-anchor="middle">D-PAD</text>${[
      ["dpadUp", "↑", x, y - 7], ["dpadLeft", "←", x - 7, y], ["dpadRight", "→", x + 7, y], ["dpadDown", "↓", x, y + 7],
    ].map(([id, arrow, arrowX, arrowY]) => `<g class="pixel-dpad-key pad-spot ${hovered === id || selected === id ? "hovered" : ""}" data-id="${id}"><rect x="${Number(arrowX) - 4}" y="${Number(arrowY) - 4}" width="8" height="8"/><text x="${arrowX}" y="${Number(arrowY) + 2}" text-anchor="middle">${arrow}</text></g>`).join("")}</g>`;
  }
  if (pin.id === "ls" || pin.id === "rs") {
    const pressId = pin.id === "ls" ? "l3" : "r3";
    return `<g class="pad-spot pixel-pad-spot ${activeClass}" data-id="${pin.id}" aria-label="${pin.label}" shape-rendering="crispEdges"><path class="pixel-leader" d="M${x} ${y}h${dx}v-12"/><circle class="pixel-stick-ring" cx="${x}" cy="${y}" r="9"/><rect class="pixel-dot" x="${x - 2}" y="${y - 2}" width="4" height="4"/><text x="${endX}" y="${endY - 3}" text-anchor="middle">${pin.label}</text><g class="pixel-stick-click pad-spot ${selected === pressId || hovered === pressId ? "hovered" : ""}" data-id="${pressId}"><rect x="${x - 5}" y="${y - 5}" width="10" height="10"/><text x="${x}" y="${y + 2}" text-anchor="middle">${pressId === "l3" ? "L" : "R"}</text></g></g>`;
  }
  const title = pin.id === "back" || pin.id === "start" ? pin.label : v3Glyph(ecosystem, pin.id, bayx);
  const triggerPin = pin.id === "lb" || pin.id === "rb";
  return `<g class="pad-spot pixel-pad-spot ${activeClass}" data-id="${pin.id}" aria-label="${title}" shape-rendering="crispEdges"><path class="pixel-leader" d="M${x} ${y}h${dx}v-12"/><rect class="pixel-dot" x="${x - 2}" y="${y - 2}" width="4" height="4"/><rect class="pixel-pin-hit" x="${x - 8}" y="${y - 8}" width="16" height="16"/><text class="pixel-pin-caption" x="${endX}" y="${endY - 3}" text-anchor="middle">${title}</text>${triggerPin ? `<g class="pixel-trigger-hit" data-id="${pin.id === "lb" ? "lt" : "rt"}"><rect x="${x - 4}" y="${y - 10}" width="8" height="6"/><text x="${x}" y="${y - 5}" text-anchor="middle">${pin.id === "lb" ? "T" : "T"}</text></g>` : ""}</g>`;
}

export function renderPixelPad(ecosystem: string, selected: string | null, hovered: string | null, bayx: boolean): string {
  const sprite = sprites[ecosystem] ?? sprites.xbox!;
  const pins = ecosystem === "ps5" ? ps5Pins : ecosystem.startsWith("switch") ? switchPins : xboxPins;
  return `<image class="pixel-controller-art" href="${sprite}" x="0" y="0" width="480" height="340" preserveAspectRatio="none" image-rendering="pixelated"/><g class="pixel-controller-pins">${pins.map(pin => marker(pin, ecosystem, bayx, selected, hovered)).join("")}</g>`;
}
