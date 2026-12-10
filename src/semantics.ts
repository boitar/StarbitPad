import catalog from "../internal/config/catalog.json";
import quickMenuCatalog from "../internal/config/quick-menu.json";
import type { Action, Settings } from "./mygo";

export { catalog };
export { quickMenuCatalog };

export function bindingFor(settings: Pick<Settings, "layers">, layer: string, button: string): Action {
  const action = (catalog.sticks as Record<string, Action>)[button] ?? settings.layers[layer]?.[button];
  if (action) return action;
  if (button === "rb" && layer === "rb") {
    const fallback = settings.layers.base?.rb;
    if (fallback?.key && fallback.mode !== "tap") return fallback;
  }
  return { key: "", mode: "hold" };
}

export function actionLabel(key: string): string {
  return key ? (catalog.semantics as Record<string, string>)[key] ?? key : "未设置";
}

export function bindingLabel(action: Action, layer: string, button: string): string {
  if (!action.key) return "未设置";
  const label = (catalog.buttonLabels as Record<string, Record<string, string>>)[button]?.[action.key]
    ?? (catalog.layerLabels as Record<string, Record<string, string>>)[layer]?.[action.key]
    ?? actionLabel(action.key);
  return label + ((catalog.buttonSuffixes as Record<string, Record<string, string>>)[layer]?.[button] ?? "");
}

export function presetLayers(id: string): Settings["layers"] {
  const layers: Settings["layers"] = structuredClone(catalog.layers);
  if (catalog.presets[id as keyof typeof catalog.presets]?.swapFaces) {
    for (const layer of Object.values(layers)) {
      const south = layer.south, east = layer.east, west = layer.west, north = layer.north;
      if (east) layer.south = east; else delete layer.south;
      if (south) layer.east = south; else delete layer.east;
      if (north) layer.west = north; else delete layer.west;
      if (west) layer.north = west; else delete layer.north;
    }
  }
  return layers;
}

export function controlValues(settings: Pick<Settings, "cameraMode" | "cameraLevel" | "cursorLevel">) {
  return {
    cameraSensitivity: catalog.cameraSpeeds[settings.cameraLevel - 1]!,
    cursorSpeed: catalog.cursorSpeeds[settings.cursorLevel - 1]!,
    responseCurve: catalog.cameraModes[settings.cameraMode as keyof typeof catalog.cameraModes].curve,
  };
}

export const defaultSettings: Settings = {
  schemaVersion: 9, profile: "标准映射", selectedDevice: "", selectedEcosystem: "", layers: presetLayers("standard"),
  cameraMode: "classic", cameraLevel: 5, cursorLevel: 5, cameraSensitivity: 3800, cursorSpeed: 2000, responseCurve: 1.45,
  autoCursorDetect: true, autoReleaseAltOnClick: true, verticalScale: .8, leftDeadzone: .22, rightDeadzone: .14,
  triggerThreshold: 45 / 255, invertY: false, vibration: false, globalTest: false, mappingEnabled: true, soundEnabled: true,
  toggleOverlayKey: "F9", overlayEnabled: false, overlayPosition: "top-right", overlayOpacity: .76, overlayCompact: true,
  quickMenu: { enabled:true, style:"direct", holdMs:160, opacity:.76, sectors:quickMenuCatalog.defaults.map(id => { const action=quickMenuCatalog.actions.find(item => item.id===id)!; const home=id==="home"; return {id,kind:action.kind,key:action.key??"",rx:home?.7345:0,ry:home?.0556:0,calibrated:home}; }), home:{rx:.7345,ry:.0556,calibrated:true} },
};
