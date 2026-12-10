import "./style.css";
import { Controller, events, type Device, type Settings, type Snapshot } from "./mygo";
import { isMyGo } from "mygo-runtime";
import { v3Glyph, v3PinOrder } from "./v3-pad";
import { renderPixelPad } from "./pixel-pad";
import { playClick, playMappingSaved, playScaleTick } from "./ui-sounds";
import { catalog, quickMenuCatalog, defaultSettings, bindingFor, bindingLabel, actionLabel, presetLayers, controlValues } from "./semantics";

type LayerId = "base" | "rb" | "menu";
type ScreenId = "keys" | "view" | "hud";
type ButtonId =
  | "guide" | "touchpad" | "misc1" | "c"
  | "paddleLeft1" | "paddleRight1" | "paddleLeft2" | "paddleRight2"
  | "south" | "east" | "west" | "north"
  | "lb" | "rb" | "back" | "backLong" | "start"
  | "l3" | "r3" | "lt" | "rt"
  | "dpadUp" | "dpadDown" | "dpadLeft" | "dpadRight";
type PinId = ButtonId | "ls" | "rs";
type ThemeId = "dark" | "light";

function applicationRoot(): HTMLElement {
  const element = document.querySelector<HTMLElement>("#app");
  if (!element) throw new Error("页面缺少 #app 根节点");
  return element;
}
const root = applicationRoot();

const params = new URLSearchParams(location.search);
const isHudRoute = params.get("mode") === "hud";
const isMenuRoute = params.get("mode") === "menu";

const buttonIds: ButtonId[] = [
  "guide", "touchpad", "misc1", "c",
  "paddleLeft1", "paddleRight1", "paddleLeft2", "paddleRight2",
  "south", "east", "west", "north",
  "lb", "rb", "back", "backLong", "start",
  "l3", "r3", "lt", "rt",
  "dpadUp", "dpadDown", "dpadLeft", "dpadRight",
];

const buttonNames: Record<ButtonId, string> = {
  guide: "主页", touchpad: "触摸板", misc1: "分享 / 截图", c: "C 键",
  paddleLeft1: "左背键 1", paddleRight1: "右背键 1", paddleLeft2: "左背键 2", paddleRight2: "右背键 2",
  south: "南键", east: "东键", west: "西键", north: "北键",
  lb: "LB", rb: "RB", lt: "LT", rt: "RT",
  back: "Back", backLong: "Back 长按", start: "Start", l3: "L3", r3: "R3",
  dpadUp: "十字键 ↑", dpadDown: "十字键 ↓", dpadLeft: "十字键 ←", dpadRight: "十字键 →",
};

const ecosystemNames: Record<string, string> = {
  xbox: "Xbox / XInput",
  ps5: "PS5 DualSense",
  switch2: "Switch 2 Pro",
  switch1: "Switch Pro",
};

const modes: Array<{ id: string; name: string }> = [
  { id: "hold", name: "按住" },
  { id: "tap", name: "短按" },
  { id: "long", name: "长按" },
  { id: "short", name: "松开触发" },
];

const quickActions = [
  ["SPACE", "跳跃"], ["ESC", "返回"], ["TAB", "工具环"], ["ENTER", "聊天打字"], ["BACKSPACE", "退格"],
  ["LSHIFT", "左 Shift"], ["RSHIFT", "右 Shift"], ["LALT", "左 Alt"], ["RALT", "右 Alt"],
  ["LCTRL", "左 Ctrl"], ["RCTRL", "右 Ctrl"],
  ..."ABCDEFGHIJKLMNOPQRSTUVWXYZ".split("").map(key => [key, key] as const),
  ..."0123456789".split("").map(key => [key, key] as const),
  ...Array.from({ length: 12 }, (_, index) => [`F${index + 1}`, `F${index + 1}`] as const),
  ["UP", "方向键 ↑"], ["DOWN", "方向键 ↓"], ["LEFT", "方向键 ←"], ["RIGHT", "方向键 →"],
  ["HOME", "Home"], ["END", "End"], ["PAGEUP", "Page Up"], ["PAGEDOWN", "Page Down"],
  ["INSERT", "Insert"], ["DELETE", "Delete"],
  ["MOUSE_LEFT", "鼠标左键"], ["MOUSE_RIGHT", "鼠标右键"], ["MOUSE_MIDDLE", "鼠标中键"],
  ["MOUSE_X1", "鼠标侧键 1"], ["MOUSE_X2", "鼠标侧键 2"],
  ["WHEEL_UP", "滚轮上"], ["WHEEL_DOWN", "滚轮下"],
  ["toggle_alt_cursor", "光标"], ["hold_alt_cursor", "按住光标"],
  ["CURSOR_SLOW_TOGGLE", "切光标速度"], ["", "清除映射"],
] as const;

// 16x16 crisp pixel SVG icons (uniform pixel stroke/blocks, zero emoji)
const ICONS = {
  chevronDown: `<svg class="chevron-ico" width="12" height="12" viewBox="0 0 16 16" aria-hidden="true"><path fill="currentColor" d="M3 5h2v2H3V5zm2 2h2v2H5V7zm2 2h2v2H7V9zm2-2h2v2H9V7zm2-2h2v2h-2V5z"/></svg>`,
  soundOn: `<svg width="16" height="16" viewBox="0 0 16 16" aria-hidden="true"><path fill="currentColor" d="M2 6h3v4H2V6zm3-2h2v8H5V4zm2-2h2v12H7V2zm4 3h2v6h-2V5zm2-2h2v10h-2V3z"/></svg>`,
  soundOff: `<svg width="16" height="16" viewBox="0 0 16 16" aria-hidden="true"><path fill="currentColor" d="M2 6h3v4H2V6zm3-2h2v8H5V4zm2-2h2v12H7V2zm4 3h2v2h-2V5zm2 2h2v2h-2V7zm-2 2h2v2h-2V9zm2-4h2v2h-2V5z"/></svg>`,
  gear: `<svg width="16" height="16" viewBox="0 0 16 16" aria-hidden="true"><path fill="currentColor" d="M6 1h4v2H6V1zm0 12h4v2H6v-2zM1 6h2v4H1V6zm12 0h2v4h-2V6zM3 3h2v2H3V3zm8 0h2v2h-2V3zM3 11h2v2H3v-2zm8 0h2v2h-2v-2zM5 5h6v6H5V5zm2 2v2h2V7H7z"/></svg>`,
  close: `<svg width="14" height="14" viewBox="0 0 16 16" aria-hidden="true"><path fill="currentColor" d="M3 3h2v2H3V3zm8 0h2v2h-2V3zM5 5h2v2H5V5zm4 0h2v2H9V5zM7 7h2v2H7V7zM5 9h2v2H5V9zm4 0h2v2H9V9zM3 11h2v2H3v-2zm8 0h2v2h-2v-2z"/></svg>`,
  star: `<svg width="16" height="16" viewBox="0 0 16 16" aria-hidden="true"><path fill="currentColor" d="M7 1h2v4H7V1zm0 10h2v4H7v-4zM1 7h4v2H1V7zm10 0h4v2h-4V7zM5 5h6v6H5V5z"/></svg>`,
};

// 16x16 pixel action icons for Quick Menu slots
const QUICK_PIXEL_ICONS: Record<string, string> = {
  event: "M2 3h12v10H2V3zm2 2v6h8V5H4zm2 2h4v2H6V7z",
  boat: "M7 2h2v6H7V2zm2 2h4v3H9V4zM2 10h12v2H2v-2zm2 2h8v2H4v-2z",
  bay: "M2 10h3v2H2v-2zm3-2h3v2H5V8zm3 2h3v2H8v-2zm3-2h3v2h-3V8zM7 2h2v3H7V2z",
  bag: "M5 2h6v2H5V2zM3 4h10v10H3V4zm2 2v6h6V6H5zm2 2h2v2H7V8z",
  build: "M3 3h4v4H3V3zm6 0h4v4H9V3zM3 9h4v4H3V9zm6 0h4v4H9V9z",
  trail: "M3 3h3v3H3V3zm4 3h3v3H7V6zm3 4h3v3h-3v-3z",
  camera: "M5 3h6v2H5V3zM2 5h12v8H2V5zm4 2v4h4V7H6z",
  home: "M7 2h2v2H7V2zM5 4h6v2H5V4zM3 6h10v2H3V6zm1 2h8v6H4V8zm3 2v4h2v-4H7z",
  map: "M2 3h4v10H2V3zm4 1h4v10H6V4zm4-1h4v10h-4V3z",
  memo: "M3 2h10v12H3V2zm2 3h6v1H5V5zm0 3h6v1H5V8zm0 3h4v1H5v-1z",
  guide: "M2 3h5v10H2V3zm7 0h5v10H9V3zm-2 2h2v6H7V5z",
  plant: "M7 2h2v6H7V2zM4 4h3v3H4V4zm5 1h3v3H9V5zM5 9h6v5H5V9z",
  pattern: "M2 3h12v4H2V3zm5 4h2v7H7V7z",
  stow: "M3 3h10v3H3V3zm1 3h8v7H4V6zm2 2h4v2H6V8z",
  food: "M3 7h10v3H3V7zm1 3h8v3H4v-3zM5 4h2v2H5V4zm4 0h2v2H9V4z",
  cursor: "M3 2h2v10H3V2zm2 2h2v6H5V4zm2 2h2v4H7V6zm2 2h2v2H9V8zm-2 3h2v3H7v-3z",
};

const emptyGamepad = { cursorVisible: false, id: "", name: "", ecosystem: "", axes: [0, 0, 0, 0], triggers: [0, 0], buttons: {} };

let state: Snapshot = {
  settings: structuredClone(defaultSettings),
  devices: [],
  gamepad: emptyGamepad,
  connected: false,
  overlayEnabled: false,
  paused: false,
  activeLayer: "base",
  cursorMode: false,
  toolRing: false,
  quickMenu: { visible: false, selected: -1 },
  notice: "",
  calibrationRemaining: 0,
  sdlAvailable: false,
  sdlVersion: "",
  bleStatus: "",
  bleDevices: [],
  lastError: "",
};

let runtimeConnected = false;
let theme: ThemeId = localStorage.getItem("petit-planet-theme") === "light" ? "light" : "dark";
let activeScreen: ScreenId = "keys";
let previewEcosystem = "xbox";
let previewBayx = localStorage.getItem("petit-planet-switch-labels") !== "abxy";
let previewOverride = false;
let previewQuickMenu = false;
let showExtraButtons = false;
let mappingLayer: LayerId = "base";
let editingButton: ButtonId | null = null;
let hoveredButton: PinId | null = null;
let openSlotIndex: number | null = null;
let recording = false;
let recordingOverlayHotkey = false;
let pressedMouseRecordedAt = 0;
let toastTimer = 0;
let padRenderStamp = "";
let deviceMenuStamp = "";
let bleRenderStamp = "";
let hudRenderStamp = "";
let quickSlotsStamp = "";
let rangeDraft: Partial<Settings> | null = null;
let pendingRange: Partial<Settings> | null = null;
let savingRange = false;
let rangePreviewTimer = 0;
let rangePreviewAt = 0;
let rangePreview = Promise.resolve(true);

function escapeHtml(value: unknown): string {
  return String(value ?? "").replace(/[&<>"']/g, ch => ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;" })[ch]!);
}

function get<T extends Element>(selector: string): T | null {
  return root.querySelector<T>(selector);
}

function notify(message: string) {
  let toast = get<HTMLElement>("#runtimeToast");
  if (!toast) {
    toast = document.createElement("div");
    toast.id = "runtimeToast";
    toast.className = "runtime-toast";
    toast.setAttribute("role", "status");
    root.append(toast);
  }
  toast.textContent = message;
  window.clearTimeout(toastTimer);
  toastTimer = window.setTimeout(() => toast?.remove(), 3000);
}

async function runBridge(actionName: string, action: () => Promise<unknown>): Promise<boolean> {
  if (!runtimeConnected) return false;
  try {
    await action();
    return true;
  } catch (error) {
    const detail = error instanceof Error ? error.message : "操作失败";
    notify(`${actionName}失败：${detail}`);
    return false;
  }
}

function mapName(ecosystem: string): string {
  return ecosystemNames[ecosystem] ?? (ecosystem ? "标准手柄" : "Xbox / XInput");
}

function availableDevices(): Device[] {
  const devices = [...state.devices];
  if (state.connected && state.gamepad.id && !devices.some(d => d.id === state.gamepad.id)) {
    devices.unshift({ id: state.gamepad.id, name: state.gamepad.name, ecosystem: state.gamepad.ecosystem });
  }
  return devices;
}

function currentEcosystem(): string {
  return state.connected && !previewOverride ? state.gamepad.ecosystem || "xbox" : previewEcosystem;
}

function glyph(id: PinId, ecosystem: string): string {
  if (id === "ls" || id === "rs") return id.toUpperCase();
  const extra: Partial<Record<ButtonId, string>> = {
    guide: "HOME", touchpad: "触摸板", misc1: "截图", c: "C",
    paddleLeft1: ecosystem === "switch2" ? "GL" : "L1 背",
    paddleRight1: ecosystem === "switch2" ? "GR" : "R1 背",
    paddleLeft2: "L2 背", paddleRight2: "R2 背", backLong: "长按",
  };
  return extra[id as ButtonId] ?? v3Glyph(ecosystem, id, previewBayx);
}

function faceGlyph(id: string, ecosystem: string): string {
  return v3Glyph(ecosystem, id, ecosystem.startsWith("switch") && previewBayx);
}

function actionFor(layer: LayerId, button: PinId) {
  return bindingFor(state.settings, layer, button);
}

function quickActionName(id: string): string {
  return quickMenuCatalog.actions.find(action => action.id === id)?.name ?? "未设置";
}

function quickMenuStyle(menu = state.settings.quickMenu): "direct" | "radial" {
  return menu?.style === "radial" ? "radial" : "direct";
}

function quickMenuOpacity(menu = state.settings.quickMenu): number {
  const raw = Number(menu?.opacity);
  if (!Number.isFinite(raw) || raw === 0) return 0.76;
  return Math.max(0.35, Math.min(1, raw));
}

function pixelIconSvg(id: string): string {
  const path = QUICK_PIXEL_ICONS[id] ?? QUICK_PIXEL_ICONS.home!;
  return `<svg class="quick-icon" viewBox="0 0 16 16" shape-rendering="crispEdges" aria-hidden="true"><path fill="currentColor" d="${path}"/></svg>`;
}

// 8-bit pixel starlit sea & little island backdrop (320x192 crisp pixel density, zero 3D spheres)
function renderPixelSceneSvg(): string {
  return `<svg class="pixel-scene-svg" viewBox="0 0 320 192" preserveAspectRatio="xMidYMid slice" shape-rendering="crispEdges" aria-hidden="true">
    <!-- Stepped starlit night sky bands -->
    <rect width="320" height="192" fill="#0D121F"/>
    <rect y="0" width="320" height="34" fill="#0E1423"/>
    <rect y="34" width="320" height="34" fill="#11192B"/>
    <rect y="68" width="320" height="30" fill="#152036"/>
    <rect y="98" width="320" height="22" fill="#1A2740"/>
    <!-- Horizon shimmer -->
    <rect y="120" width="320" height="2" fill="#2A3958"/>
    <!-- Stepped sea bands -->
    <rect y="122" width="320" height="24" fill="#121C30"/>
    <rect y="146" width="320" height="24" fill="#101829"/>
    <rect y="170" width="320" height="22" fill="#0D1422"/>
    <!-- Pixel stars & 4-point sparkles -->
    <rect x="26" y="18" width="2" height="2" fill="#F6CB7A"/>
    <rect x="64" y="30" width="2" height="2" fill="#B9C6E2"/>
    <rect x="98" y="14" width="2" height="2" fill="#F6CB7A"/>
    <rect x="148" y="28" width="2" height="2" fill="#EEF1F7"/>
    <rect x="146" y="30" width="6" height="2" fill="#EEF1F7" opacity="0.5"/>
    <rect x="148" y="32" width="2" height="2" fill="#EEF1F7"/>
    <rect x="194" y="20" width="2" height="2" fill="#B9C6E2"/>
    <rect x="234" y="38" width="2" height="2" fill="#F6CB7A"/>
    <rect x="284" y="22" width="2" height="2" fill="#EEF1F7"/>
    <rect x="42" y="54" width="2" height="2" fill="#7D8CAE"/>
    <rect x="118" y="48" width="2" height="2" fill="#7D8CAE"/>
    <rect x="176" y="64" width="2" height="2" fill="#7D8CAE"/>
    <rect x="224" y="72" width="2" height="2" fill="#7D8CAE"/>
    <rect x="296" y="56" width="2" height="2" fill="#7D8CAE"/>
    <!-- Tiny ringed pixel planet (echoing the controller motif) -->
    <rect x="52" y="34" width="12" height="2" fill="#E8AC4E" opacity="0.7"/>
    <rect x="48" y="36" width="20" height="2" fill="#F6CB7A"/>
    <rect x="54" y="30" width="8" height="10" fill="#C98D3B"/>
    <rect x="56" y="28" width="4" height="14" fill="#E8AC4E"/>
    <rect x="46" y="38" width="24" height="2" fill="#F6CB7A" opacity="0.85"/>
    <!-- Refined pixel crescent moon -->
    <rect x="248" y="24" width="12" height="2" fill="#F6CB7A"/>
    <rect x="244" y="26" width="18" height="2" fill="#F6CB7A"/>
    <rect x="242" y="28" width="10" height="2" fill="#F6CB7A"/>
    <rect x="240" y="30" width="8" height="10" fill="#F6CB7A"/>
    <rect x="242" y="40" width="10" height="2" fill="#F6CB7A"/>
    <rect x="244" y="42" width="18" height="2" fill="#F6CB7A"/>
    <rect x="248" y="44" width="12" height="2" fill="#F6CB7A"/>
    <!-- Distant right-side stepped islet -->
    <rect x="218" y="114" width="42" height="6" fill="#1C2942"/>
    <rect x="226" y="110" width="24" height="4" fill="#21304D"/>
    <!-- Left-side cozy pixel island & lantern cottage -->
    <rect x="26" y="112" width="82" height="8" fill="#1D2A44"/>
    <rect x="36" y="106" width="60" height="6" fill="#223250"/>
    <rect x="46" y="100" width="36" height="6" fill="#283A5C"/>
    <!-- Pixel trees -->
    <rect x="42" y="96" width="6" height="6" fill="#21394A"/>
    <rect x="44" y="92" width="2" height="4" fill="#29485C"/>
    <rect x="76" y="98" width="6" height="6" fill="#21394A"/>
    <rect x="78" y="94" width="2" height="4" fill="#29485C"/>
    <!-- Pixel cottage with warm golden window & roof -->
    <rect x="54" y="90" width="16" height="10" fill="#2E4164"/>
    <rect x="52" y="88" width="20" height="2" fill="#E8AC4E"/>
    <rect x="54" y="86" width="16" height="2" fill="#C98D3B"/>
    <rect x="58" y="93" width="4" height="4" fill="#F6CB7A"/>
    <rect x="64" y="94" width="3" height="6" fill="#1A253B"/>
    <!-- Small pixel pier -->
    <rect x="108" y="118" width="14" height="2" fill="#3B4D70"/>
    <rect x="112" y="120" width="2" height="4" fill="#2A3958"/>
    <rect x="118" y="120" width="2" height="4" fill="#2A3958"/>
    <!-- Stepped amber moon reflections & quiet sea ripples -->
    <rect x="242" y="126" width="18" height="2" fill="#E8AC4E" opacity="0.5"/>
    <rect x="246" y="132" width="12" height="2" fill="#E8AC4E" opacity="0.38"/>
    <rect x="240" y="138" width="20" height="2" fill="#283857"/>
    <rect x="247" y="138" width="8" height="2" fill="#E8AC4E" opacity="0.28"/>
    <rect x="249" y="146" width="6" height="2" fill="#E8AC4E" opacity="0.2"/>
    <rect x="56" y="128" width="12" height="2" fill="#E8AC4E" opacity="0.22"/>
    <rect x="58" y="134" width="8" height="2" fill="#E8AC4E" opacity="0.14"/>
    <rect x="128" y="136" width="26" height="2" fill="#1D2B46"/>
    <rect x="82" y="152" width="34" height="2" fill="#18243B"/>
    <rect x="178" y="158" width="28" height="2" fill="#18243B"/>
    <rect x="44" y="174" width="30" height="2" fill="#152034"/>
    <rect x="210" y="176" width="24" height="2" fill="#152034"/>
  </svg>`;
}

function mountApp() {
  document.documentElement.dataset.theme = theme;
  document.title = "StarbitPad · 星布谷地手柄助手";

  if (isHudRoute) {
    document.body.classList.add("hud-page");
    root.innerHTML = `<main class="hud-route-root" aria-label="游戏内操作提示"><div class="hud-bar pos-tr" id="hudOverlayBar"></div><div class="hud-offline" id="hudOffline"></div></main>`;
    return;
  }

  if (isMenuRoute) {
    document.body.classList.add("quick-menu-page");
    root.innerHTML = `<main class="quick-menu-overlay"><section id="quickMenuCard" class="quick-menu-card" aria-live="polite"></section><div id="quickMenuNotice" class="quick-menu-notice"></div></main>`;
    return;
  }

  root.innerHTML = `
    <div class="app-shell">
      <header class="topbar">
        <div class="topbar-left">
          <div class="popover-wrap">
            <button type="button" class="px-btn device-pill" id="btnDeviceMenu" aria-expanded="false" aria-haspopup="menu">
              <span class="px-led idle" id="deviceDot"></span>
              <span class="device-name" id="currentDeviceLabel">未连接设备</span>
              ${ICONS.chevronDown}
            </button>
            <div class="popover left" id="devicePopover" role="menu"></div>
          </div>
        </div>

        <nav class="topbar-center" aria-label="主界面导航">
          <div class="seg-tabs" role="tablist">
            <button type="button" class="px-tab active" role="tab" aria-selected="true" data-screen="keys">按键</button>
            <button type="button" class="px-tab" role="tab" aria-selected="false" data-screen="view">视角</button>
            <button type="button" class="px-tab" role="tab" aria-selected="false" data-screen="hud">悬浮窗</button>
          </div>
        </nav>

        <div class="topbar-right">
          <button type="button" class="px-btn sound-btn" id="btnSoundToggle" data-action="sound-toggle" aria-pressed="true"></button>
          <button type="button" class="px-btn mapping-toggle" id="btnMappingToggle" data-action="mapping-toggle"></button>
          <div class="popover-wrap">
            <button type="button" class="px-btn icon-only" id="btnGearMenu" aria-label="设置与更多" aria-expanded="false" aria-haspopup="menu">
              ${ICONS.gear}
            </button>
            <div class="popover right" id="gearPopover" role="menu">
              <div class="pop-label">外观与运行</div>
              <button type="button" class="pop-item" id="btnToggleTheme">
                <span>界面主题</span>
                <span class="pop-meta" id="themeValText">星夜石墨</span>
              </button>
              <button type="button" class="pop-item" id="btnToggleAutoGame">
                <span>仅游戏前台生效</span>
                <span class="pop-meta" id="autoGameText">已开启</span>
              </button>
              <div class="pop-sep"></div>
              <div class="pop-label">配置管理</div>
              <button type="button" class="pop-item" id="btnImportCfg"><span>导入配置 JSON</span></button>
              <button type="button" class="pop-item" id="btnExportCfg"><span>导出配置 JSON</span></button>
              <button type="button" class="pop-item danger" id="btnResetAll"><span>恢复默认设置</span></button>
              <div class="pop-sep"></div>
              <div class="pop-empty" id="runtimeHealth">等待 MyGo 运行时</div>
            </div>
          </div>
          <input type="file" id="fileImportInput" accept=".json,application/json" hidden />
        </div>
      </header>

      <aside class="offline-strip" id="offlinePreview" role="status" hidden>
        离线预览模式 · 当前未连接桌面运行时，可自由浏览界面与外观，连接程序后自动同步手柄并保存配置
      </aside>

      <main class="app-main">
        <!-- Screen 1: 按键 -->
        <section class="screen active" id="screen-keys" aria-label="按键映射">
          <div class="keys-bar">
            <div class="keys-bar-left">
              <div class="px-seg" id="layerGroup" role="group" aria-label="按键层">
                <button type="button" class="active" data-layer="base">基础按键</button>
                <button type="button" data-layer="menu">菜单光标</button>
                <button type="button" data-layer="rb">快捷菜单</button>
              </div>
            </div>
            <div class="keys-bar-right">
              <div class="popover-wrap">
                <button type="button" class="px-btn sm" id="btnPresetMenu" aria-expanded="false" aria-haspopup="menu">
                  <span>预设 · <b id="presetBtnText">标准映射</b></span>
                  ${ICONS.chevronDown}
                </button>
                <div class="popover right" id="presetPopover" role="menu">
                  ${Object.entries(catalog.presets).map(([key, preset]) =>
                    `<button type="button" class="pop-item" data-preset="${key}"><span>${escapeHtml(preset.name)}</span></button>`
                  ).join("")}
                </div>
              </div>
              <button type="button" class="px-btn sm" id="btnToggleBackPaddles" aria-expanded="false">附加按键</button>
            </div>
          </div>

          <div class="keys-stage-wrap">
            <div class="keys-stage">
              <div class="pin-rail left" id="leftPins"></div>
              <div class="pad-canvas-box">
                <svg class="pad-svg" id="padSvg" viewBox="0 0 480 340" role="img"></svg>
                <span class="pad-caption" id="padCaption">点击任意按键徽章或手柄锚点进行编辑</span>
              </div>
              <div class="pin-rail right" id="rightPins"></div>
            </div>
            <div class="extra-strip" id="paddlesStrip"></div>
          </div>
        </section>

        <!-- Screen 2: 视角 -->
        <section class="screen" id="screen-view" aria-label="视角与光标">
          ${renderViewScreenMarkup()}
        </section>

        <!-- Screen 3: 悬浮窗 -->
        <section class="screen" id="screen-hud" aria-label="悬浮窗与快捷菜单">
          ${renderHudScreenMarkup()}
        </section>
      </main>

      <!-- Slide-out Button Editor Drawer -->
      <div class="drawer-scrim" id="drawerScrim"></div>
      <aside class="key-drawer" id="keyDrawer" aria-label="编辑按键映射">
        <div class="drawer-head">
          <span class="pin-cap" id="drawerCap">A</span>
          <div class="drawer-head-copy">
            <h3 id="drawerKeyName">按键映射</h3>
            <p id="bindingHint"></p>
          </div>
          <button type="button" class="px-btn icon-only sm" id="btnCloseDrawer" aria-label="关闭">${ICONS.close}</button>
        </div>
        <div class="drawer-body">
          <div>
            <div class="drawer-section-label">触发方式</div>
            <div class="px-seg" id="triggerSeg" role="group" aria-label="触发方式">
              ${modes.map(mode => `<button type="button" data-trig="${mode.id}">${mode.name}</button>`).join("")}
            </div>
          </div>
          <div>
            <div class="drawer-section-label">快速录制</div>
            <button type="button" class="px-btn record-btn" id="btnRecordKey"><span id="recordBtnText">按键盘 / 鼠标 / 滚轮录制</span></button>
          </div>
          <div>
            <div class="drawer-section-label">常用功能与键位</div>
            <div class="action-grid" id="actionGrid"></div>
          </div>
        </div>
        <div class="drawer-foot">
          <button type="button" class="px-btn sm" id="btnResetKey">恢复此键默认</button>
          <button type="button" class="px-btn sm primary" id="btnDoneDrawer">完成</button>
        </div>
      </aside>

      <!-- Switch 2 BLE Pairing Modal -->
      <div class="modal-backdrop" id="bleModalBackdrop">
        <section class="ble-modal" role="dialog" aria-modal="true" aria-label="Switch 2 Pro 蓝牙连接">
          <div class="ble-head">
            <h2>Switch 2 Pro 蓝牙连接</h2>
            <button type="button" class="px-btn icon-only sm" id="btnCloseBle" aria-label="关闭">${ICONS.close}</button>
          </div>
          <p class="ble-caption">扫描结果与连接状态仅反映 Windows 蓝牙运行时返回的真实设备。</p>
          <div class="ble-status" id="bleStatusLine"></div>
          <div class="ble-actions">
            <button type="button" class="px-btn sm primary" data-action="ble-scan">开始扫描</button>
            <button type="button" class="px-btn sm" data-action="ble-stop">停止扫描</button>
            <button type="button" class="px-btn sm" data-action="ble-disconnect">断开连接</button>
          </div>
          <div class="ble-device-list" id="bleDeviceList"></div>
        </section>
      </div>
    </div>
  `;
}

function renderSlider(title: string, id: string, labelId: string, min: number, max: number, step = 1, stepped = false): string {
  return `
    <div class="px-slider-field">
      <div class="px-slider-head">
        <label for="${id}">${title}</label>
        <span class="px-slider-val num" id="${labelId}"></span>
      </div>
      <input type="range" class="px-range ${stepped ? "stepped" : ""}" id="${id}" min="${min}" max="${max}" step="${step}" aria-label="${title}" />
      ${stepped ? `<div class="px-slider-ends num"><span>${min}</span><span>${max}</span></div>` : ""}
    </div>
  `;
}

function renderToggle(title: string, subtitle: string, id: string): string {
  return `
    <div class="px-toggle-row">
      <div class="px-toggle-copy">
        <b>${title}</b>
        ${subtitle ? `<small>${subtitle}</small>` : ""}
      </div>
      <button type="button" class="px-switch" id="${id}" role="switch" aria-checked="false" aria-label="${title}"></button>
    </div>
  `;
}

function renderViewScreenMarkup(): string {
  return `
    <div class="view-shell">
      <div class="page-head">
        <h2>视角与光标手感</h2>
        <p>镜头旋转与菜单指针独立调速，按主机直觉微调即可</p>
      </div>
      <div class="view-grid">
        <section class="px-card">
          <div class="card-title">
            <div>
              <h3>视角手感</h3>
              <small>决定轻推右摇杆时的起步速度曲线</small>
            </div>
          </div>
          <div class="feel-grid" role="group" aria-label="视角手感">
            ${(["classic", "linear", "precise"] as const).map(id => {
              const mode = catalog.cameraModes[id];
              return `<button type="button" class="feel-btn" data-camera-mode="${id}" aria-pressed="false"><b>${mode.name}</b><small>${mode.note}</small></button>`;
            }).join("")}
          </div>
          ${renderSlider("镜头灵敏度", "rngSens", "lblSens", 1, 10, 1, true)}
          ${renderSlider("菜单光标速度", "rngCursor", "lblCursor", 1, 10, 1, true)}
        </section>

        <section class="px-card">
          ${renderToggle("自动感知光标", "菜单出现指针时右摇杆自动切换光标速度，工具环不受影响", "swAutoCursor")}
          ${renderToggle("反转上下视角", "向上推右摇杆时镜头向下俯视", "swInvertY")}
          <details class="px-collapse" id="viewAdvanced">
            <summary>高级选项</summary>
            <div class="collapse-body">
              ${renderSlider("垂直视角比例", "rngYRatio", "lblYRatio", 0.5, 1.2, 0.05)}
              ${renderSlider("左摇杆防漂移", "rngLeftDeadzone", "lblLeftDeadzone", 0, 80, 1)}
              ${renderSlider("右摇杆防漂移", "rngDeadzone", "lblDeadzone", 0, 80, 1)}
              ${renderSlider("扳机触发阈值", "rngTrig", "lblTrig", 0, 100, 1)}
              ${renderToggle("点击后自动松开 Alt", "光标模式下左键确认后自动释放 Alt", "swReleaseAlt")}
              ${renderToggle("震动反馈", "按键触发时启用轻微手柄震动", "swRumble")}
            </div>
          </details>
        </section>
      </div>
    </div>
  `;
}

function renderHudScreenMarkup(): string {
  const dockOptions: Array<[string, string]> = [
    ["pos-tl", "左上"], ["pos-tr", "右上"], ["pos-bl", "左下"], ["pos-bc", "下中"], ["pos-br", "右下"],
  ];
  return `
    <div class="hud-stage-col">
      <div class="hud-stage-header">
        <div>
          <h3>游戏内实景预览</h3>
          <p>与实际游戏内像素覆盖层保持统一外观，仅显示手柄键帽与中文功能</p>
        </div>
        <div class="px-seg" role="group" aria-label="预览对象">
          <button type="button" class="active" data-preview-mode="hud">悬浮提示条</button>
          <button type="button" data-preview-mode="quick">星海快捷菜单</button>
        </div>
      </div>

      <div class="pixel-scene-stage">
        ${renderPixelSceneSvg()}
        <div class="hud-preview-bar-layer" id="hudPreviewBarLayer">
          <div class="hud-bar pos-tr" id="hudOverlayBar"></div>
        </div>
        <div class="hud-preview-quick-layer" id="hudPreviewQuickLayer" hidden>
          <section class="quick-menu-card compact-preview" id="hudQuickPreviewCard"></section>
        </div>
      </div>
    </div>

    <div class="hud-controls-col" id="hudControlsCol">
      <section class="px-card">
        <div class="card-title">
          <div>
            <h3>星海快捷菜单</h3>
            <small>按住 RB 呼出 · 短按仍发送表情</small>
          </div>
          <button type="button" class="px-switch" id="quickMenuEnabled" role="switch" aria-checked="true" aria-label="启用星海快捷菜单"></button>
        </div>

        <div class="px-seg" role="group" aria-label="快捷菜单样式" style="display:grid;grid-template-columns:1fr 1fr;">
          <button type="button" data-quick-style="direct" aria-pressed="true">纯按键直达</button>
          <button type="button" data-quick-style="radial" aria-pressed="false">8 向轮盘</button>
        </div>

        ${renderSlider("快捷菜单不透明度", "rngQuickAlpha", "lblQuickAlpha", 35, 100, 1)}

        <div class="home-cal-row">
          <div class="home-cal-info">
            <b>返回我家</b>
            <small id="homePointStatus">已校准（73%, 6%）</small>
          </div>
          <div class="home-cal-actions">
            <button type="button" class="px-btn sm" id="btnCalibrateHome">重新校准</button>
            <button type="button" class="px-btn sm" id="btnClearHome">清除</button>
          </div>
        </div>
        <div class="cal-notice" id="homeCalibrationNotice"></div>

        <details class="px-collapse" id="quickSlotsCollapse">
          <summary>自定义 8 个快捷槽位</summary>
          <div class="quick-slots-grid" id="quickSlotsGrid"></div>
        </details>
      </section>

      <section class="px-card">
        <div class="card-title">
          <div>
            <h3>悬浮提示条</h3>
            <small>游戏角落半透明显示当前按键功能</small>
          </div>
          <button type="button" class="px-switch" id="swHudOn" role="switch" aria-checked="false" aria-label="显示游戏内悬浮提示条"></button>
        </div>

        <div class="control-inline">
          <span>显示密度</span>
          <div class="px-seg" id="hudModeSeg" role="group" aria-label="提示条密度">
            <button type="button" class="active" data-hmode="compact">精简单行</button>
            <button type="button" data-hmode="full">完整网格</button>
          </div>
        </div>

        <div class="control-inline">
          <span>显隐热键</span>
          <button type="button" class="px-btn sm num" id="btnHudHotkey">F9</button>
        </div>

        ${renderSlider("背景不透明度", "rngHudAlpha", "lblHudAlpha", 40, 95, 1)}

        <div class="px-slider-field">
          <div class="px-slider-head">
            <label>屏幕停靠位置</label>
          </div>
          <div class="dock-picker" id="hudPosPicker" role="group" aria-label="屏幕停靠位置">
            ${dockOptions.map(([pos, label]) => `<button type="button" class="dock-btn" data-pos="${pos}">${label}</button>`).join("")}
          </div>
        </div>
      </section>
    </div>
  `;
}

function renderPinBadge(id: PinId, ecosystem: string): string {
  const action = actionFor(mappingLayer, id);
  const label = bindingLabel(action, mappingLayer, id);
  const cap = glyph(id, ecosystem);
  const unbound = id !== "ls" && id !== "rs" && !action.key;
  const pressed = isButtonPressed(id);
  const cls = [
    "pin-badge",
    editingButton === id ? "selected" : "",
    hoveredButton === id ? "hovered" : "",
    pressed ? "pressed" : "",
    unbound ? "unbound" : "",
  ].filter(Boolean).join(" ");
  const ariaName = id === "ls" ? "左摇杆" : id === "rs" ? "右摇杆" : buttonNames[id];
  return `<button type="button" class="${cls}" data-id="${id}" aria-label="${escapeHtml(ariaName)} · ${escapeHtml(label)}"><span class="pin-cap">${escapeHtml(cap)}</span><span class="pin-act">${escapeHtml(label)}</span></button>`;
}

function isButtonPressed(id: PinId): boolean {
  if (!runtimeConnected || !state.connected || id === "ls" || id === "rs") return false;
  if (id === "lt") return (state.gamepad.triggers[0] ?? 0) >= state.settings.triggerThreshold;
  if (id === "rt") return (state.gamepad.triggers[1] ?? 0) >= state.settings.triggerThreshold;
  return Boolean(state.gamepad.buttons[id]);
}

function pressedButtonsSet(): Set<string> {
  const set = new Set<string>();
  if (!runtimeConnected || !state.connected) return set;
  for (const id of buttonIds) {
    if (isButtonPressed(id)) set.add(id);
  }
  return set;
}

function renderPadStage(force = false) {
  const ecosystem = currentEcosystem();
  const stamp = `${ecosystem}|${previewBayx}|${mappingLayer}|${theme}|${showExtraButtons}|${JSON.stringify(state.settings.layers)}`;
  if (!force && stamp === padRenderStamp) {
    syncPinStates();
    return;
  }
  padRenderStamp = stamp;

  const left = get<HTMLElement>("#leftPins");
  const right = get<HTMLElement>("#rightPins");
  const svg = get<SVGElement>("#padSvg");
  const { left: leftOrder, right: rightOrder } = v3PinOrder(ecosystem);
  if (left) left.innerHTML = leftOrder.map(id => renderPinBadge(id as PinId, ecosystem)).join("");
  if (right) right.innerHTML = rightOrder.map(id => renderPinBadge(id as PinId, ecosystem)).join("");

  const extra = get<HTMLElement>("#paddlesStrip");
  if (extra) {
    const buttons: ButtonId[] = ["guide", "misc1", "backLong", "paddleLeft1", "paddleRight1"];
    if (ecosystem === "ps5") buttons.push("touchpad", "paddleLeft2", "paddleRight2");
    if (ecosystem === "xbox") buttons.push("paddleLeft2", "paddleRight2");
    if (ecosystem === "switch2") buttons.push("c");
    extra.classList.toggle("visible", showExtraButtons);
    extra.innerHTML = showExtraButtons ? buttons.map(id => renderPinBadge(id, ecosystem)).join("") : "";
  }

  if (svg) {
    svg.innerHTML = renderPixelPad(ecosystem);
    svg.setAttribute("aria-label", `${mapName(ecosystem)} 像素控制器映射图`);
  }
  syncPinStates();
}

function syncPinStates() {
  const pressed = pressedButtonsSet();
  root.querySelectorAll<HTMLElement | SVGElement>(".pin-badge[data-id], .pixel-anchor[data-id]").forEach(el => {
    const id = el.dataset.id ?? "";
    const alias = el.dataset.alias ?? "";
    const match = (target: string | null) => Boolean(target && (target === id || (alias && target === alias)));
    el.classList.toggle("selected", match(editingButton));
    el.classList.toggle("hovered", match(hoveredButton));
    el.classList.toggle("pressed", pressed.has(id) || (alias !== "" && pressed.has(alias)));
  });
}

function renderDeviceMenu() {
  const menu = get<HTMLElement>("#devicePopover");
  const available = availableDevices();
  const nextStamp = JSON.stringify({
    devices: available,
    selected: state.settings.selectedDevice,
    connected: state.connected,
    previewEcosystem,
    previewBayx,
    runtimeConnected,
  });
  if (menu && nextStamp !== deviceMenuStamp) {
    const deviceButtons = available
      .map(device => `<button type="button" class="pop-item ${device.id === state.settings.selectedDevice ? "selected" : ""}" data-device="${escapeHtml(device.id)}"><span>${escapeHtml(device.name)}</span><span class="pop-meta">${escapeHtml(mapName(device.ecosystem))}</span></button>`)
      .join("");
    const previews = Object.entries(ecosystemNames)
      .map(([eco, name]) => `<button type="button" class="pop-item ${currentEcosystem() === eco ? "selected" : ""}" data-preview-ecosystem="${eco}"><span>${escapeHtml(name)}</span><span class="pop-meta">键帽预览</span></button>`)
      .join("");
    const bayxRow = currentEcosystem().startsWith("switch")
      ? `<div class="pop-sub-row"><span>Switch 键帽顺序</span><div class="pop-mini-seg"><button type="button" class="${previewBayx ? "active" : ""}" data-bayx="bayx">BAYX</button><button type="button" class="${previewBayx ? "" : "active"}" data-bayx="abxy">ABXY</button></div></div>`
      : "";
    menu.innerHTML = `
      <div class="pop-label">已连接手柄</div>
      ${deviceButtons || `<div class="pop-empty">${runtimeConnected ? "未检测到已连接手柄" : "当前未连接桌面运行时"}</div>`}
      <div class="pop-sep"></div>
      <div class="pop-label">切换手柄外观</div>
      ${previews}
      ${bayxRow}
      <div class="pop-sep"></div>
      <button type="button" class="pop-item" id="btnOpenBleModal"><span>Switch 2 Pro 蓝牙直连</span><span class="pop-meta">BLE</span></button>
    `;
    deviceMenuStamp = nextStamp;
  }

  const label = get<HTMLElement>("#currentDeviceLabel");
  if (label) {
    label.textContent = state.connected ? state.gamepad.name : mapName(currentEcosystem());
  }
  const dot = get<HTMLElement>("#deviceDot");
  if (dot) {
    dot.classList.toggle("idle", !runtimeConnected || !state.connected);
  }
}

function updateTopbarAndStatus() {
  const mappingActive = state.settings.mappingEnabled && !state.paused;
  const mappingBtn = get<HTMLButtonElement>("#btnMappingToggle");
  if (mappingBtn) {
    mappingBtn.classList.toggle("active", mappingActive);
    mappingBtn.classList.toggle("paused", !mappingActive);
    mappingBtn.setAttribute("aria-pressed", String(mappingActive));
    mappingBtn.innerHTML = `<span class="px-led ${mappingActive ? "" : "idle"}"></span><span>${mappingActive ? "映射开启" : "映射暂停"}</span>`;
  }

  const soundBtn = get<HTMLButtonElement>("#btnSoundToggle");
  if (soundBtn) {
    const enabled = state.settings.soundEnabled;
    soundBtn.classList.toggle("muted", !enabled);
    soundBtn.setAttribute("aria-pressed", String(enabled));
    soundBtn.setAttribute("aria-label", enabled ? "关闭 8-bit 音效" : "开启 8-bit 音效");
    soundBtn.innerHTML = `${enabled ? ICONS.soundOn : ICONS.soundOff}<span>${enabled ? "音效" : "静音"}</span>`;
  }

  const themeText = get<HTMLElement>("#themeValText");
  if (themeText) themeText.textContent = theme === "dark" ? "星夜石墨" : "晨光暖纸";

  const autoGameText = get<HTMLElement>("#autoGameText");
  if (autoGameText) autoGameText.textContent = state.settings.globalTest ? "全局模式" : "已开启";

  const runtimeHealth = get<HTMLElement>("#runtimeHealth");
  if (runtimeHealth) {
    runtimeHealth.textContent = state.lastError || (state.sdlAvailable ? `SDL ${state.sdlVersion} 已就绪` : runtimeConnected ? "等待手柄接入" : "离线界面预览");
  }

  const offlineBanner = get<HTMLElement>("#offlinePreview");
  if (offlineBanner) offlineBanner.hidden = runtimeConnected;

  const hwOnly = ["#btnCalibrateHome", "#btnImportCfg", "#btnExportCfg", "#btnResetAll", "[data-action='ble-scan']", "[data-action='ble-stop']", "[data-action='ble-disconnect']"];
  root.querySelectorAll<HTMLButtonElement>(hwOnly.join(",")).forEach(btn => {
    btn.disabled = !runtimeConnected;
  });
}

function updateRangeFill(input: HTMLInputElement) {
  const min = Number(input.min);
  const max = Number(input.max);
  const value = Number(input.value);
  const ratio = max > min ? (value - min) / (max - min) : 0;
  input.style.setProperty("--fill", `${Math.max(0, Math.min(1, ratio)) * 100}%`);
}

function renderRanges() {
  const labels: Array<[string, string]> = [
    ["#lblSens", `${state.settings.cameraLevel} 档`],
    ["#lblCursor", `${state.settings.cursorLevel} 档`],
    ["#lblYRatio", `${state.settings.verticalScale.toFixed(2)}×`],
    ["#lblLeftDeadzone", `${Math.round(state.settings.leftDeadzone * 100)}%`],
    ["#lblDeadzone", `${Math.round(state.settings.rightDeadzone * 100)}%`],
    ["#lblTrig", `${Math.round(state.settings.triggerThreshold * 100)}%`],
    ["#lblQuickAlpha", `${Math.round(quickMenuOpacity() * 100)}%`],
    ["#lblHudAlpha", `${Math.round(state.settings.overlayOpacity * 100)}%`],
  ];
  for (const [sel, text] of labels) {
    const node = get<HTMLElement>(sel);
    if (node) node.textContent = text;
  }

  const inputs: Array<[string, number]> = [
    ["#rngSens", state.settings.cameraLevel],
    ["#rngCursor", state.settings.cursorLevel],
    ["#rngYRatio", state.settings.verticalScale],
    ["#rngLeftDeadzone", state.settings.leftDeadzone * 100],
    ["#rngDeadzone", state.settings.rightDeadzone * 100],
    ["#rngTrig", state.settings.triggerThreshold * 100],
    ["#rngQuickAlpha", Math.round(quickMenuOpacity() * 100)],
    ["#rngHudAlpha", state.settings.overlayOpacity * 100],
  ];
  for (const [sel, val] of inputs) {
    const input = get<HTMLInputElement>(sel);
    if (!input) continue;
    if (!(document.activeElement === input && rangeDraft)) input.value = String(val);
    updateRangeFill(input);
  }
}

function renderQuickSlots() {
  const grid = get<HTMLElement>("#quickSlotsGrid");
  if (!grid) return;
  const sectors = state.settings.quickMenu.sectors;
  const stamp = JSON.stringify({
    sectors: sectors.map(s => s.id),
    openSlotIndex,
    ecosystem: currentEcosystem(),
    style: state.settings.quickMenu.style,
    bayx: previewBayx,
  });
  if (stamp === quickSlotsStamp) return;
  quickSlotsStamp = stamp;
  const directions = ["↑ 上", "↗ 右上", "→ 右", "↘ 右下", "↓ 下", "↙ 左下", "← 左", "↖ 左上"];
  grid.innerHTML = sectors
    .map((sector, index) => {
      const open = openSlotIndex === index;
      const currentName = quickActionName(sector.id);
      const opts = quickMenuCatalog.actions
        .map(action => `<button type="button" class="px-select-opt ${action.id === sector.id ? "selected" : ""}" data-slot-index="${index}" data-slot-value="${action.id}">${escapeHtml(action.name)}</button>`)
        .join("");
      return `
        <div class="slot-picker ${open ? "open" : ""}" data-slot-picker="${index}">
          <span class="slot-picker-label">${directions[index] ?? `槽位 ${index + 1}`}</span>
          <button type="button" class="px-select-btn" data-slot-trigger="${index}" aria-expanded="${open}">
            <span>${escapeHtml(currentName)}</span>
            ${ICONS.chevronDown}
          </button>
          <div class="px-select-menu" role="listbox">${opts}</div>
        </div>
      `;
    })
    .join("");
}

function updateSettingsControls() {
  const s = state.settings;
  get<HTMLElement>("#swAutoCursor")?.setAttribute("aria-checked", String(s.autoCursorDetect));
  get<HTMLElement>("#swInvertY")?.setAttribute("aria-checked", String(s.invertY));
  get<HTMLElement>("#swReleaseAlt")?.setAttribute("aria-checked", String(s.autoReleaseAltOnClick));
  get<HTMLElement>("#swRumble")?.setAttribute("aria-checked", String(s.vibration));
  get<HTMLElement>("#swHudOn")?.setAttribute("aria-checked", String(state.overlayEnabled));
  get<HTMLElement>("#quickMenuEnabled")?.setAttribute("aria-checked", String(s.quickMenu.enabled));

  root.querySelectorAll<HTMLElement>("[data-camera-mode]").forEach(btn => {
    btn.setAttribute("aria-pressed", String(btn.dataset.cameraMode === s.cameraMode));
  });
  const currentQuickStyle = quickMenuStyle(s.quickMenu);
  root.querySelectorAll<HTMLElement>("[data-quick-style]").forEach(btn => {
    btn.setAttribute("aria-pressed", String(btn.dataset.quickStyle === currentQuickStyle));
  });
  root.querySelectorAll<HTMLElement>("#hudModeSeg [data-hmode]").forEach(btn => {
    btn.classList.toggle("active", (btn.dataset.hmode === "compact") === s.overlayCompact);
  });

  const posMap: Record<string, string> = {
    "top-left": "pos-tl", "top-right": "pos-tr",
    "bottom-left": "pos-bl", "bottom-center": "pos-bc", "bottom-right": "pos-br",
  };
  const currentPos = posMap[s.overlayPosition] ?? "pos-tr";
  root.querySelectorAll<HTMLElement>("#hudPosPicker [data-pos]").forEach(btn => {
    btn.classList.toggle("active", btn.dataset.pos === currentPos);
  });

  const profileText = get<HTMLElement>("#presetBtnText");
  if (profileText) profileText.textContent = s.profile || "标准映射";
  root.querySelectorAll<HTMLElement>("#presetPopover [data-preset]").forEach(btn => {
    const preset = catalog.presets[btn.dataset.preset as keyof typeof catalog.presets];
    btn.classList.toggle("selected", preset?.name === s.profile);
  });

  const hotkeyBtn = get<HTMLElement>("#btnHudHotkey");
  if (hotkeyBtn && !recordingOverlayHotkey) hotkeyBtn.textContent = s.toggleOverlayKey;

  const homeStatus = get<HTMLElement>("#homePointStatus");
  if (homeStatus) {
    homeStatus.textContent = s.quickMenu.home.calibrated
      ? `已校准（${Math.round(s.quickMenu.home.rx * 100)}%, ${Math.round(s.quickMenu.home.ry * 100)}%）`
      : "尚未校准";
  }
  const clearHome = get<HTMLButtonElement>("#btnClearHome");
  if (clearHome) clearHome.disabled = !runtimeConnected || !s.quickMenu.home.calibrated;
  const calHome = get<HTMLButtonElement>("#btnCalibrateHome");
  if (calHome) {
    calHome.disabled = !runtimeConnected;
    calHome.textContent = state.calibrationRemaining > 0
      ? `倒计时 ${state.calibrationRemaining}s`
      : s.quickMenu.home.calibrated ? "重新校准" : "校准位置";
  }
  const notice = get<HTMLElement>("#homeCalibrationNotice");
  if (notice) notice.textContent = state.notice;

  renderQuickSlots();
  renderQuickMenuCard(get<HTMLElement>("#hudQuickPreviewCard"), true);
}

function configuredPadSlots(sectors: Settings["quickMenu"]["sectors"], ecosystem: string) {
  return [
    ["dpadUp", 0], ["dpadLeft", 5], ["dpadRight", 1], ["dpadDown", 2],
    ["north", 3], ["west", 6], ["east", 4], ["south", 7],
  ].map(([button, index]) => ({
    id: sectors[index as number]?.id ?? "home",
    cap: ({ dpadUp: "↑", dpadLeft: "←", dpadRight: "→", dpadDown: "↓" } as Record<string, string>)[button as string] ?? faceGlyph(button as string, ecosystem),
  }));
}

function renderQuickMenuCard(card: HTMLElement | null, compactPreview = false) {
  if (!card) return;
  const menu = state.settings.quickMenu;
  const style = quickMenuStyle(menu);
  const alpha = quickMenuOpacity(menu);
  card.style.setProperty("--quick-alpha", isMenuRoute && isMyGo() ? "1" : alpha.toFixed(2));
  const ecosystem = state.connected && !previewOverride ? state.gamepad.ecosystem || "xbox" : currentEcosystem();
  const sectors = menu.sectors;
  const selectedIndex = isMenuRoute ? state.quickMenu.selected : 0;
  const stamp = JSON.stringify({
    style,
    homeCalibrated: menu.home.calibrated,
    sectors: sectors.map(s => s.id),
    ecosystem,
    bayx: previewBayx,
    selectedIndex,
    compactPreview,
  });
  if (card.dataset.renderStamp === stamp) return;
  card.dataset.renderStamp = stamp;

  const slotHtml = (id: string, cap = "", selected = false) => `
    <div class="quick-slot ${selected ? "selected" : ""}">
      ${pixelIconSvg(id)}
      <b>${escapeHtml(quickActionName(id))}</b>
      ${id === "home" && !menu.home.calibrated ? "<small>待校准</small>" : cap ? `<span class="quick-cap">${escapeHtml(cap)}</span>` : ""}
    </div>
  `;

  if (style === "radial") {
    // Map 8 radial sectors into crisp 3x3 pixel grid around the center star
    // Sector indices: 0=N, 1=NE, 2=E, 3=SE, 4=S, 5=SW, 6=W, 7=NW
    const gridOrder = [7, 0, 1, 6, -1, 2, 5, 4, 3];
    const centerTitle = selectedIndex >= 0 && selectedIndex < sectors.length
      ? quickActionName(sectors[selectedIndex]!.id)
      : "右摇杆拨选";
    card.className = `quick-menu-card radial ${compactPreview ? "compact-preview" : ""}`;
    card.innerHTML = `
      <header>
        <b>星海快捷菜单</b>
        <span>松开 ${escapeHtml(faceGlyph("rb", ecosystem))} 确认</span>
      </header>
      <div class="radial-grid">
        ${gridOrder.map(idx => {
          if (idx === -1) {
            return `<div class="radial-center">${ICONS.star}<b>${escapeHtml(centerTitle)}</b><small>8 向轮盘</small></div>`;
          }
          const sector = sectors[idx];
          return slotHtml(sector?.id ?? "home", "", selectedIndex === idx);
        }).join("")}
      </div>
      <div class="quick-direct-row">
        ${([["west", "plant"], ["north", "stow"], ["south", "pattern"], ["east", "guide"], ["r3", "cursor"]] as const).map(([btn, id]) =>
          `<span class="quick-direct-chip"><span class="quick-cap">${escapeHtml(faceGlyph(btn, ecosystem))}</span><span>${escapeHtml(quickActionName(id))}</span></span>`
        ).join("")}
      </div>
    `;
  } else {
    const pad = configuredPadSlots(sectors, ecosystem);
    // 2 crisp 3x3 cross clusters (D-pad left, Face buttons right)
    const cluster = (items: typeof pad, centerLabel: string) => `
      <div class="pad-cluster">
        <div></div>${slotHtml(items[0]!.id, items[0]!.cap)}<div></div>
        ${slotHtml(items[1]!.id, items[1]!.cap)}<div class="pad-mid">${centerLabel}</div>${slotHtml(items[2]!.id, items[2]!.cap)}
        <div></div>${slotHtml(items[3]!.id, items[3]!.cap)}<div></div>
      </div>
    `;
    card.className = `quick-menu-card pad ${compactPreview ? "compact-preview" : ""}`;
    card.innerHTML = `
      <header>
        <b>星海快捷菜单</b>
        <span>按住 ${escapeHtml(faceGlyph("rb", ecosystem))} + 按键直达</span>
      </header>
      <div class="pad-clusters">
        ${cluster(pad.slice(0, 4), "D-PAD")}
        ${cluster(pad.slice(4, 8), "KEYS")}
      </div>
      <footer>
        <span>${escapeHtml(faceGlyph("lb", ecosystem))} 收起工具</span>
        <span>${escapeHtml(faceGlyph("r3", ecosystem))} 切换光标模式</span>
      </footer>
    `;
  }

  if (isMenuRoute) {
    const notice = get<HTMLElement>("#quickMenuNotice");
    if (notice) notice.textContent = state.notice;
  }
}

function renderHudBar() {
  if (isMenuRoute) {
    renderQuickMenuCard(get<HTMLElement>("#quickMenuCard"), false);
    return;
  }
  const bar = get<HTMLElement>("#hudOverlayBar");
  if (!bar) return;

  const posMap: Record<string, string> = {
    "top-left": "pos-tl", "top-right": "pos-tr",
    "bottom-left": "pos-bl", "bottom-center": "pos-bc", "bottom-right": "pos-br",
  };
  const posCls = posMap[state.settings.overlayPosition] ?? "pos-tr";
  const cursorMode = runtimeConnected && state.cursorMode;
  const expanded = !state.settings.overlayCompact;
  const layer: LayerId = cursorMode ? "menu" : "base";
  const eco = state.connected && !previewOverride ? state.gamepad.ecosystem || "xbox" : currentEcosystem();

  bar.className = `hud-bar ${posCls} ${expanded ? "expanded" : ""} ${isHudRoute && runtimeConnected && !state.overlayEnabled ? "off" : ""}`;
  bar.style.setProperty("--hud-alpha", isHudRoute && isMyGo() ? "1" : state.settings.overlayOpacity.toFixed(2));

  // Clean single-row core prompts (no redundant two-row D-pad clutter!)
  const compactItems: PinId[] = state.toolRing
    ? ["lb", "rt", "south", "east"]
    : cursorMode
      ? ["south", "east", "lb", "r3"]
      : ["south", "west", "rb", "l3"];
  const fullItems: PinId[] = cursorMode
    ? ["south", "east", "rt", "r3", "dpadUp", "dpadDown", "dpadLeft", "dpadRight"]
    : ["south", "east", "west", "north", "lt", "rt", "lb", "rb", "l3", "r3"];
  const items = expanded ? fullItems : compactItems;

  const units = items
    .map(id => {
      const action = actionFor(layer, id);
      if (!action.key) return null;
      return { id, key: glyph(id, eco), label: bindingLabel(action, layer, id) };
    })
    .filter((u): u is { id: PinId; key: string; label: string } => u !== null);

  const modeTag = state.toolRing ? "工具环" : cursorMode ? "菜单光标" : "基础操作";
  const deviceTitle = runtimeConnected && state.connected ? state.gamepad.name : mapName(eco);
  const stamp = `${layer}|${expanded}|${modeTag}|${deviceTitle}|${units.map(u => `${u.id}:${u.key}:${u.label}`).join("|")}`;
  if (stamp !== hudRenderStamp) {
    bar.innerHTML = `
      <div class="hud-meta-row">
        <span class="px-led ${runtimeConnected && state.connected ? "" : "amber"}"></span>
        <b>${escapeHtml(deviceTitle)}</b>
        <span class="hud-mode-tag">${escapeHtml(modeTag)}</span>
      </div>
      <div class="hud-units">
        ${units.map(unit => `<span class="hud-unit" data-button="${unit.id}"><span class="hud-key">${escapeHtml(unit.key)}</span><span>${escapeHtml(unit.label)}</span></span>`).join("")}
      </div>
    `;
    hudRenderStamp = stamp;
  }

  bar.querySelectorAll<HTMLElement>(".hud-unit[data-button]").forEach(unit => {
    const id = unit.dataset.button as PinId | undefined;
    unit.classList.toggle("active", Boolean(id && isButtonPressed(id)));
  });

  if (isHudRoute) {
    const notice = get<HTMLElement>("#hudOffline");
    if (notice) {
      notice.textContent = state.calibrationRemaining > 0
        ? `请切回游戏，将鼠标停在「返回我家」按钮上（${state.calibrationRemaining}…）`
        : state.notice || "";
    }
  }
}

function renderDrawer() {
  if (!editingButton) return;
  const action = actionFor(mappingLayer, editingButton);
  const eco = currentEcosystem();
  const cap = get<HTMLElement>("#drawerCap");
  const name = get<HTMLElement>("#drawerKeyName");
  const hint = get<HTMLElement>("#bindingHint");
  if (cap) cap.textContent = glyph(editingButton, eco);
  if (name) name.textContent = `${buttonNames[editingButton]} · ${bindingLabel(action, mappingLayer, editingButton)}`;
  if (hint) {
    const modeName = modes.find(m => m.id === action.mode)?.name ?? action.mode;
    hint.textContent = action.key ? `当前绑定：${action.key}（${modeName}）` : "当前未绑定动作";
  }

  get<HTMLElement>("#btnRecordKey")?.classList.toggle("recording", recording);
  const recText = get<HTMLElement>("#recordBtnText");
  if (recText) recText.textContent = recording ? "请按下键盘、鼠标按键或滚轮…" : "按键盘 / 鼠标 / 滚轮录制";

  root.querySelectorAll<HTMLElement>("#triggerSeg [data-trig]").forEach(btn => {
    btn.classList.toggle("active", btn.dataset.trig === action.mode);
  });

  const grid = get<HTMLElement>("#actionGrid");
  if (grid && !grid.childElementCount) {
    grid.innerHTML = quickActions
      .map(([key, title]) => `<button type="button" class="act-cell" data-action-key="${key}"><span>${escapeHtml(actionLabel(key) === key ? title : actionLabel(key))}</span><span class="num">${escapeHtml(key || "清空")}</span></button>`)
      .join("");
  }
  grid?.querySelectorAll<HTMLElement>("[data-action-key]").forEach(btn => {
    btn.classList.toggle("active", btn.dataset.actionKey === action.key);
  });
}

function renderBle() {
  const status = get<HTMLElement>("#bleStatusLine");
  const list = get<HTMLElement>("#bleDeviceList");
  if (status) {
    status.textContent = state.bleStatus || (runtimeConnected ? "点击开始扫描以发现附近设备" : "当前处于离线预览模式");
  }
  if (!list) return;
  const stamp = JSON.stringify({ devices: state.bleDevices, runtimeConnected });
  if (stamp === bleRenderStamp) return;
  bleRenderStamp = stamp;
  list.innerHTML = state.bleDevices.length
    ? state.bleDevices.map(dev => `<div class="ble-device-row"><span><b>${escapeHtml(dev.name)}</b><small class="num">${escapeHtml(dev.address)} · ${dev.rssi} dBm</small></span><button type="button" class="px-btn sm primary" data-ble-address="${escapeHtml(dev.address)}">连接</button></div>`).join("")
    : `<div class="pop-empty">${runtimeConnected ? "尚未扫描到设备" : "连接桌面运行时后可用"}</div>`;
}

function syncSnapshot(next: Snapshot) {
  state = next;
  if (rangeDraft) {
    state.settings = {
      ...state.settings,
      ...rangeDraft,
      quickMenu: rangeDraft.quickMenu ? { ...state.settings.quickMenu, ...rangeDraft.quickMenu } : state.settings.quickMenu,
    };
  }
  renderDeviceMenu();
  updateTopbarAndStatus();
  updateSettingsControls();
  renderPadStage();
  renderRanges();
  renderHudBar();
  renderBle();
  renderDrawer();
}

async function refreshSnapshot() {
  await runBridge("刷新状态", async () => syncSnapshot(await Controller.snapshot()));
}

async function saveSettings(changes: Partial<Settings>, changedKey: keyof Settings) {
  const next: Settings = { ...state.settings, ...changes };
  if (!runtimeConnected) {
    state = { ...state, settings: next, overlayEnabled: next.overlayEnabled };
    syncSnapshot(state);
    return;
  }
  const ok = await runBridge("保存设置", async () => {
    if (changedKey === "mappingEnabled") return Controller.setMappingEnabled(Boolean(changes.mappingEnabled));
    if (changedKey === "overlayEnabled") return Controller.setOverlayEnabled(Boolean(changes.overlayEnabled));
    if (["overlayPosition", "overlayOpacity", "overlayCompact"].includes(changedKey)) {
      return Controller.setOverlayOptions(String(next.overlayPosition), next.overlayOpacity, next.overlayCompact);
    }
    return Controller.setSettings(next);
  });
  if (ok) {
    state.settings = next;
    syncSnapshot({ ...state, settings: next, overlayEnabled: next.overlayEnabled });
  }
}

async function saveAction(button: ButtonId, key: string, mode: string) {
  const layer = mappingLayer;
  if (key === "CURSOR_HOLD_SLOW" || key === "hold_alt_cursor") mode = "hold";
  if (key === "toggle_alt_cursor") mode = "tap";
  if (runtimeConnected) {
    const ok = await runBridge("保存按键映射", () => Controller.setLayerAction(layer, button, key, mode));
    if (!ok) return;
  }
  playMappingSaved(state.settings.soundEnabled);
  state.settings.layers[layer] ??= {};
  state.settings.layers[layer][button] = { key, mode };
  recording = false;
  padRenderStamp = "";
  renderPadStage(true);
  renderDrawer();
  renderHudBar();
  notify(`${buttonNames[button]} 已设为 ${actionLabel(key)}`);
}

function openDrawer(button: ButtonId) {
  editingButton = button;
  recording = false;
  renderDrawer();
  get<HTMLElement>("#keyDrawer")?.classList.add("open");
  get<HTMLElement>("#drawerScrim")?.classList.add("open");
  syncPinStates();
}

function closeDrawer() {
  editingButton = null;
  recording = false;
  get<HTMLElement>("#keyDrawer")?.classList.remove("open");
  get<HTMLElement>("#drawerScrim")?.classList.remove("open");
  syncPinStates();
}

function closePopovers() {
  root.querySelectorAll<HTMLElement>(".popover.open").forEach(pop => pop.classList.remove("open"));
  root.querySelectorAll<HTMLElement>("[aria-expanded='true']").forEach(el => {
    if (el.id !== "btnToggleBackPaddles") el.setAttribute("aria-expanded", "false");
  });
  if (openSlotIndex !== null) {
    openSlotIndex = null;
    renderQuickSlots();
  }
}

function togglePopover(buttonSelector: string, popoverSelector: string) {
  const pop = get<HTMLElement>(popoverSelector);
  const wasOpen = pop?.classList.contains("open") ?? false;
  closePopovers();
  if (!wasOpen && pop) {
    pop.classList.add("open");
    get<HTMLElement>(buttonSelector)?.setAttribute("aria-expanded", "true");
  }
}

function setScreen(screen: ScreenId) {
  activeScreen = screen;
  closeDrawer();
  closePopovers();
  root.querySelectorAll<HTMLElement>(".px-tab[data-screen]").forEach(tab => {
    const active = tab.dataset.screen === screen;
    tab.classList.toggle("active", active);
    tab.setAttribute("aria-selected", String(active));
  });
  root.querySelectorAll<HTMLElement>(".screen").forEach(sec => {
    sec.classList.toggle("active", sec.id === `screen-${screen}`);
  });
}

function setHudPreviewMode(mode: "hud" | "quick") {
  previewQuickMenu = mode === "quick";
  root.querySelectorAll<HTMLElement>("[data-preview-mode]").forEach(btn => {
    btn.classList.toggle("active", btn.dataset.previewMode === mode);
  });
  const barLayer = get<HTMLElement>("#hudPreviewBarLayer");
  const quickLayer = get<HTMLElement>("#hudPreviewQuickLayer");
  if (barLayer) barLayer.hidden = previewQuickMenu;
  if (quickLayer) quickLayer.hidden = !previewQuickMenu;
  renderQuickMenuCard(get<HTMLElement>("#hudQuickPreviewCard"), true);
}

async function changeRange(input: HTMLInputElement, persist: boolean) {
  if (input.id === "rngQuickAlpha") {
    const value = Math.max(0.35, Math.min(1, Number(input.value) * 0.01));
    const quickMenu = { ...state.settings.quickMenu, opacity: value };
    rangeDraft = { ...rangeDraft, quickMenu };
    state.settings = { ...state.settings, quickMenu };
    updateRangeFill(input);
    renderRanges();
    renderQuickMenuCard(get<HTMLElement>("#hudQuickPreviewCard"), true);
    if (!persist) {
      if (runtimeConnected) {
        window.clearTimeout(rangePreviewTimer);
        const delay = Math.max(0, 50 - (Date.now() - rangePreviewAt));
        rangePreviewTimer = window.setTimeout(() => {
          rangePreviewAt = Date.now();
          const preview = state.settings;
          rangePreview = rangePreview.then(() => runBridge("实时预览快捷菜单", () => Controller.previewSettings(preview)));
        }, delay);
      }
      return;
    }
    window.clearTimeout(rangePreviewTimer);
    if (!runtimeConnected) {
      rangeDraft = null;
      return;
    }
    pendingRange = { ...rangeDraft };
    if (savingRange) return;
    savingRange = true;
    try {
      while (pendingRange) {
        await rangePreview;
        const pending = pendingRange;
        pendingRange = null;
        await saveSettings(pending, "quickMenu");
      }
    } finally {
      savingRange = false;
      rangeDraft = null;
    }
    await refreshSnapshot();
    return;
  }
  const keyMap: Record<string, keyof Settings> = {
    rngSens: "cameraLevel", rngYRatio: "verticalScale", rngCursor: "cursorLevel",
    rngDeadzone: "rightDeadzone", rngLeftDeadzone: "leftDeadzone",
    rngTrig: "triggerThreshold", rngHudAlpha: "overlayOpacity",
  };
  const key = keyMap[input.id];
  if (!key) return;
  const factor = key === "rightDeadzone" || key === "leftDeadzone" || key === "triggerThreshold" || key === "overlayOpacity" ? 0.01 : 1;
  const value = Number(input.value) * factor;
  if ((input.id === "rngSens" || input.id === "rngCursor") && state.settings[key] !== value) {
    playScaleTick(state.settings.soundEnabled, value);
  }
  state.settings = { ...state.settings, [key]: value };
  const changes = { [key]: value, ...controlValues(state.settings) };
  rangeDraft = { ...rangeDraft, ...changes };
  state.settings = { ...state.settings, ...changes };
  updateRangeFill(input);
  renderRanges();
  renderHudBar();

  if (!persist) {
    if (runtimeConnected) {
      window.clearTimeout(rangePreviewTimer);
      const delay = Math.max(0, 50 - (Date.now() - rangePreviewAt));
      rangePreviewTimer = window.setTimeout(() => {
        rangePreviewAt = Date.now();
        const preview = state.settings;
        rangePreview = rangePreview.then(() => runBridge("实时预览视角", () => Controller.previewSettings(preview)));
      }, delay);
    }
    return;
  }
  window.clearTimeout(rangePreviewTimer);
  if (!runtimeConnected) {
    rangeDraft = null;
    return;
  }
  pendingRange = { ...rangeDraft };
  if (savingRange) return;
  savingRange = true;
  try {
    while (pendingRange) {
      await rangePreview;
      const pending = pendingRange;
      pendingRange = null;
      await saveSettings(pending, key);
    }
  } finally {
    savingRange = false;
    rangeDraft = null;
  }
  await refreshSnapshot();
}

function canonicalKey(event: KeyboardEvent): string {
  const named: Record<string, string> = {
    " ": "SPACE", Escape: "ESC", Tab: "TAB", Enter: "ENTER",
    Shift: event.location === 2 ? "RSHIFT" : "LSHIFT",
    Alt: event.location === 2 ? "RALT" : "LALT",
    Control: event.location === 2 ? "RCTRL" : "LCTRL",
    ArrowUp: "UP", ArrowDown: "DOWN", ArrowLeft: "LEFT", ArrowRight: "RIGHT",
    Backspace: "BACKSPACE", Delete: "DELETE", Home: "HOME", End: "END", PageUp: "PAGEUP", PageDown: "PAGEDOWN",
  };
  return named[event.key] ?? event.key.toUpperCase();
}

function bindEvents() {
  if (isHudRoute || isMenuRoute) return;

  root.addEventListener("click", async event => {
    if (performance.now() - pressedMouseRecordedAt < 280) {
      pressedMouseRecordedAt = 0;
      return;
    }
    const target = (event.target as HTMLElement).closest<HTMLElement>(
      "[data-screen],[data-layer],[data-preset],[data-device],[data-preview-ecosystem],[data-bayx],[data-id],[data-camera-mode],[data-quick-style],[data-preview-mode],[data-slot-trigger],[data-slot-value],[data-hmode],[data-pos],[data-trig],[data-action-key],[data-action],[data-ble-address],#btnDeviceMenu,#btnGearMenu,#btnPresetMenu,#btnToggleBackPaddles,#btnToggleTheme,#btnToggleAutoGame,#btnOpenBleModal,#btnCloseBle,#btnImportCfg,#btnExportCfg,#btnResetAll,#btnCloseDrawer,#btnDoneDrawer,#drawerScrim,#btnRecordKey,#btnResetKey,#swAutoCursor,#swInvertY,#swReleaseAlt,#swRumble,#swHudOn,#quickMenuEnabled,#btnCalibrateHome,#btnClearHome,#btnHudHotkey"
    );
    if (!target) return;

    const silentActions = new Set(["mapping-toggle", "sound-toggle"]);
    if (!silentActions.has(target.dataset.action ?? "") && target.dataset.actionKey === undefined && target.dataset.trig === undefined && target.id !== "btnRecordKey" && target.id !== "btnResetKey") {
      playClick(state.settings.soundEnabled);
    }

    if (target.dataset.screen) { setScreen(target.dataset.screen as ScreenId); return; }
    if (target.id === "btnDeviceMenu") { togglePopover("#btnDeviceMenu", "#devicePopover"); return; }
    if (target.id === "btnGearMenu") { togglePopover("#btnGearMenu", "#gearPopover"); return; }
    if (target.id === "btnPresetMenu") { togglePopover("#btnPresetMenu", "#presetPopover"); return; }

    if (target.dataset.action === "sound-toggle") {
      const nextEnabled = !state.settings.soundEnabled;
      await saveSettings({ soundEnabled: nextEnabled }, "soundEnabled");
      if (nextEnabled) playClick(true);
      return;
    }

    if (target.dataset.action === "mapping-toggle") {
      if (runtimeConnected && state.paused) {
        const ok = await runBridge("恢复映射", () => Controller.togglePaused());
        if (ok) await refreshSnapshot();
      } else {
        const nextEnabled = !state.settings.mappingEnabled;
        await saveSettings({ mappingEnabled: nextEnabled }, "mappingEnabled");
        if (!runtimeConnected) playClick(state.settings.soundEnabled);
      }
      return;
    }

    if (target.id === "btnToggleTheme") {
      theme = theme === "dark" ? "light" : "dark";
      document.documentElement.dataset.theme = theme;
      localStorage.setItem("petit-planet-theme", theme);
      updateTopbarAndStatus();
      renderPadStage(true);
      renderHudBar();
      closePopovers();
      return;
    }

    if (target.id === "btnToggleAutoGame") {
      await saveSettings({ globalTest: !state.settings.globalTest }, "globalTest");
      return;
    }

    if (target.id === "btnToggleBackPaddles") {
      showExtraButtons = !showExtraButtons;
      target.setAttribute("aria-expanded", String(showExtraButtons));
      renderPadStage(true);
      return;
    }

    if (target.dataset.previewEcosystem && ecosystemNames[target.dataset.previewEcosystem]) {
      previewEcosystem = target.dataset.previewEcosystem;
      previewOverride = true;
      deviceMenuStamp = "";
      padRenderStamp = "";
      renderDeviceMenu();
      renderPadStage(true);
      renderHudBar();
      renderQuickMenuCard(get<HTMLElement>("#hudQuickPreviewCard"), true);
      closePopovers();
      return;
    }

    if (target.dataset.bayx) {
      previewBayx = target.dataset.bayx === "bayx";
      localStorage.setItem("petit-planet-switch-labels", previewBayx ? "bayx" : "abxy");
      deviceMenuStamp = "";
      padRenderStamp = "";
      renderDeviceMenu();
      renderPadStage(true);
      renderHudBar();
      return;
    }

    if (target.dataset.device) {
      if (runtimeConnected) {
        const ok = await runBridge("切换设备", () => Controller.setSelectedDevice(target.dataset.device!));
        if (ok) {
          previewOverride = false;
          closePopovers();
          await refreshSnapshot();
        }
      }
      return;
    }

    if (target.dataset.layer) {
      if (target.dataset.layer === "rb") {
        setScreen("hud");
        setHudPreviewMode("quick");
        return;
      }
      mappingLayer = target.dataset.layer as LayerId;
      root.querySelectorAll<HTMLElement>("#layerGroup [data-layer]").forEach(btn => {
        btn.classList.toggle("active", btn.dataset.layer === mappingLayer);
      });
      padRenderStamp = "";
      renderPadStage(true);
      renderDrawer();
      return;
    }

    if (target.dataset.preset) {
      const id = target.dataset.preset;
      closePopovers();
      if (runtimeConnected) {
        await runBridge("应用预设", async () => {
          await Controller.applyPreset(id);
          syncSnapshot(await Controller.snapshot());
        });
      } else {
        const preset = catalog.presets[id as keyof typeof catalog.presets];
        if (preset) {
          state.settings = { ...state.settings, profile: preset.name, layers: presetLayers(id) };
          previewEcosystem = preset.ecosystem;
          previewOverride = true;
          padRenderStamp = "";
          deviceMenuStamp = "";
          syncSnapshot(state);
        }
      }
      return;
    }

    if (target.dataset.id === "ls" || target.dataset.id === "rs") {
      setScreen("view");
      return;
    }
    if (target.dataset.id && buttonIds.includes(target.dataset.id as ButtonId)) {
      openDrawer(target.dataset.id as ButtonId);
      return;
    }

    if (target.id === "btnCloseDrawer" || target.id === "btnDoneDrawer" || target.id === "drawerScrim") {
      closeDrawer();
      return;
    }
    if (target.id === "btnRecordKey" && editingButton) {
      recording = !recording;
      renderDrawer();
      return;
    }
    if (target.dataset.actionKey !== undefined && editingButton) {
      await saveAction(editingButton, target.dataset.actionKey, actionFor(mappingLayer, editingButton).mode);
      return;
    }
    if (target.dataset.trig && editingButton) {
      await saveAction(editingButton, actionFor(mappingLayer, editingButton).key, target.dataset.trig);
      return;
    }
    if (target.id === "btnResetKey" && editingButton) {
      const presetKey = Object.entries(catalog.presets).find(([, v]) => v.name === state.settings.profile)?.[0] ?? "standard";
      const fallback = bindingFor({ layers: presetLayers(presetKey) }, mappingLayer, editingButton);
      await saveAction(editingButton, fallback.key, fallback.mode);
      return;
    }

    if (target.dataset.cameraMode) {
      const cameraMode = target.dataset.cameraMode;
      await saveSettings({ cameraMode, ...controlValues({ ...state.settings, cameraMode }) }, "cameraMode");
      return;
    }
    if (target.id === "swAutoCursor") { await saveSettings({ autoCursorDetect: !state.settings.autoCursorDetect }, "autoCursorDetect"); return; }
    if (target.id === "swInvertY") { await saveSettings({ invertY: !state.settings.invertY }, "invertY"); return; }
    if (target.id === "swReleaseAlt") { await saveSettings({ autoReleaseAltOnClick: !state.settings.autoReleaseAltOnClick }, "autoReleaseAltOnClick"); return; }
    if (target.id === "swRumble") { await saveSettings({ vibration: !state.settings.vibration }, "vibration"); return; }

    if (target.dataset.previewMode) {
      setHudPreviewMode(target.dataset.previewMode as "hud" | "quick");
      return;
    }
    if (target.id === "quickMenuEnabled") {
      await saveSettings({ quickMenu: { ...state.settings.quickMenu, enabled: !state.settings.quickMenu.enabled } }, "quickMenu");
      return;
    }
    if (target.dataset.quickStyle) {
      await saveSettings({ quickMenu: { ...state.settings.quickMenu, style: target.dataset.quickStyle } }, "quickMenu");
      renderQuickMenuCard(get<HTMLElement>("#hudQuickPreviewCard"), true);
      return;
    }
    if (target.dataset.slotTrigger !== undefined) {
      const idx = Number(target.dataset.slotTrigger);
      openSlotIndex = openSlotIndex === idx ? null : idx;
      renderQuickSlots();
      return;
    }
    if (target.dataset.slotValue !== undefined) {
      const idx = Number(target.dataset.slotIndex);
      const val = target.dataset.slotValue;
      const action = quickMenuCatalog.actions.find(item => item.id === val);
      openSlotIndex = null;
      if (action && state.settings.quickMenu.sectors[idx]) {
        const sectors = state.settings.quickMenu.sectors.map(s => ({ ...s }));
        sectors[idx] = {
          ...sectors[idx]!,
          id: action.id,
          kind: action.kind,
          key: action.key ?? "",
          ...(action.id === "home" ? state.settings.quickMenu.home : { rx: 0, ry: 0, calibrated: false }),
        };
        await saveSettings({ quickMenu: { ...state.settings.quickMenu, sectors } }, "quickMenu");
      } else {
        renderQuickSlots();
      }
      return;
    }
    if (target.id === "btnCalibrateHome") {
      await runBridge("校准返回我家", () => Controller.startHomeCalibration());
      return;
    }
    if (target.id === "btnClearHome") {
      const ok = await runBridge("清除校准", () => Controller.clearHomeCalibration());
      if (ok) await refreshSnapshot();
      return;
    }

    if (target.id === "swHudOn") {
      await saveSettings({ overlayEnabled: !state.overlayEnabled }, "overlayEnabled");
      return;
    }
    if (target.dataset.hmode) {
      await saveSettings({ overlayCompact: target.dataset.hmode === "compact" }, "overlayCompact");
      return;
    }
    if (target.dataset.pos) {
      const map: Record<string, string> = {
        "pos-tl": "top-left", "pos-tr": "top-right",
        "pos-bl": "bottom-left", "pos-bc": "bottom-center", "pos-br": "bottom-right",
      };
      const pos = map[target.dataset.pos];
      if (pos) await saveSettings({ overlayPosition: pos }, "overlayPosition");
      return;
    }
    if (target.id === "btnHudHotkey") {
      recordingOverlayHotkey = true;
      target.textContent = "按键…";
      return;
    }

    if (target.id === "btnOpenBleModal") {
      closePopovers();
      get<HTMLElement>("#bleModalBackdrop")?.classList.add("open");
      renderBle();
      return;
    }
    if (target.id === "btnCloseBle") {
      get<HTMLElement>("#bleModalBackdrop")?.classList.remove("open");
      return;
    }
    if (target.dataset.action === "ble-scan") { await runBridge("扫描蓝牙", () => Controller.startBLEScan()); return; }
    if (target.dataset.action === "ble-stop") { await runBridge("停止扫描", () => Controller.stopBLEScan()); return; }
    if (target.dataset.action === "ble-disconnect") { await runBridge("断开蓝牙", () => Controller.disconnectBLE()); return; }
    if (target.dataset.bleAddress) { await runBridge("连接蓝牙", () => Controller.connectBLE(target.dataset.bleAddress!)); return; }

    if (target.id === "btnImportCfg") {
      closePopovers();
      get<HTMLInputElement>("#fileImportInput")?.click();
      return;
    }
    if (target.id === "btnExportCfg") {
      closePopovers();
      const ok = await runBridge("导出配置", async () => {
        const text = await Controller.exportSettings();
        const url = URL.createObjectURL(new Blob([text], { type: "application/json" }));
        const link = document.createElement("a");
        link.href = url;
        link.download = "starbitpad-config.json";
        link.click();
        URL.revokeObjectURL(url);
      });
      if (ok) notify("配置 JSON 已导出");
      return;
    }
    if (target.id === "btnResetAll") {
      closePopovers();
      const ok = await runBridge("恢复默认设置", () => Controller.resetDefaults());
      if (ok) await refreshSnapshot();
    }
  });

  root.addEventListener("input", event => {
    const input = event.target as HTMLInputElement;
    if (input.type === "range") void changeRange(input, false);
  });

  root.addEventListener("change", async event => {
    const input = event.target as HTMLInputElement;
    if (input.type === "range") {
      await changeRange(input, true);
      return;
    }
    if (input.id === "fileImportInput") {
      const file = input.files?.[0];
      if (!file) return;
      try {
        const text = await file.text();
        JSON.parse(text);
        const ok = await runBridge("导入配置", () => Controller.importSettings(text));
        if (ok) await refreshSnapshot();
      } catch (err) {
        notify(err instanceof Error ? `导入失败：${err.message}` : "配置文件无效");
      } finally {
        input.value = "";
      }
    }
  });

  // Zero-flicker hover sync between pin rails and pixel controller anchors (pure class toggle, zero DOM rewrite)
  root.addEventListener("mouseover", event => {
    const el = (event.target as Element).closest<HTMLElement | SVGElement>("[data-id]");
    const id = el?.dataset.id as PinId | undefined;
    if (!id || hoveredButton === id) return;
    if (!buttonIds.includes(id as ButtonId) && id !== "ls" && id !== "rs") return;
    hoveredButton = id;
    syncPinStates();
  });

  root.addEventListener("mouseout", event => {
    const cur = (event.target as Element).closest<HTMLElement | SVGElement>("[data-id]");
    const next = (event.relatedTarget as Element | null)?.closest<HTMLElement | SVGElement>("[data-id]");
    if (!cur || cur.dataset.id === next?.dataset.id) return;
    if (hoveredButton !== null) {
      hoveredButton = null;
      syncPinStates();
    }
  });

  window.addEventListener("keydown", async event => {
    if (recordingOverlayHotkey) {
      event.preventDefault();
      recordingOverlayHotkey = false;
      const key = event.key.toUpperCase();
      if (!["F7", "F8", "F9"].includes(key)) {
        notify("显隐热键仅支持 F7、F8 或 F9");
        updateSettingsControls();
        return;
      }
      await saveSettings({ toggleOverlayKey: key }, "toggleOverlayKey");
      return;
    }
    if (recording && editingButton) {
      event.preventDefault();
      if (event.key === "Escape") {
        recording = false;
        renderDrawer();
        return;
      }
      await saveAction(editingButton, canonicalKey(event), actionFor(mappingLayer, editingButton).mode);
      return;
    }
    if (event.key === "Escape") {
      closePopovers();
      closeDrawer();
      get<HTMLElement>("#bleModalBackdrop")?.classList.remove("open");
    }
  });

  window.addEventListener("mousedown", async event => {
    if (!recording || !editingButton || (event.target as HTMLElement).closest("#btnRecordKey")) return;
    const mouseKeys: Record<number, string> = { 0: "MOUSE_LEFT", 1: "MOUSE_MIDDLE", 2: "MOUSE_RIGHT", 3: "MOUSE_X1", 4: "MOUSE_X2" };
    const key = mouseKeys[event.button];
    if (!key) return;
    event.preventDefault();
    event.stopImmediatePropagation();
    pressedMouseRecordedAt = performance.now();
    await saveAction(editingButton, key, actionFor(mappingLayer, editingButton).mode);
  }, true);

  window.addEventListener("contextmenu", event => {
    if (recording) event.preventDefault();
  }, true);

  window.addEventListener("wheel", async event => {
    if (!recording || !editingButton) return;
    event.preventDefault();
    event.stopImmediatePropagation();
    pressedMouseRecordedAt = performance.now();
    await saveAction(editingButton, event.deltaY < 0 ? "WHEEL_UP" : "WHEEL_DOWN", actionFor(mappingLayer, editingButton).mode);
  }, { capture: true, passive: false });

  window.addEventListener("click", event => {
    const target = event.target as HTMLElement;
    if (!target.closest(".popover,.popover-wrap,.slot-picker")) closePopovers();
    if (target.id === "bleModalBackdrop") get<HTMLElement>("#bleModalBackdrop")?.classList.remove("open");
  });
}

function initialize() {
  mountApp();
  bindEvents();
  syncSnapshot(state);
}

initialize();

if (import.meta.env.DEV) {
  Object.assign(window, {
    __controllerViewTest: {
      applySnapshot(snapshot: Snapshot) { runtimeConnected = true; syncSnapshot(snapshot); },
      openMapping(button: ButtonId) { openDrawer(button); },
      setTheme(next: ThemeId) {
        theme = next;
        document.documentElement.dataset.theme = next;
        updateTopbarAndStatus();
        renderPadStage(true);
      },
      setScreen(screen: ScreenId) { setScreen(screen); },
      activeScreen() { return activeScreen; },
    },
  });
}

window.addEventListener("storage", event => {
  if (event.key === "petit-planet-switch-labels") previewBayx = event.newValue !== "abxy";
  else if (event.key === "petit-planet-theme") theme = event.newValue === "light" ? "light" : "dark";
  else return;
  document.documentElement.dataset.theme = theme;
  padRenderStamp = "";
  updateTopbarAndStatus();
  renderPadStage(true);
  renderHudBar();
});

if (isMyGo()) {
  events.snapshotChanged.on(snapshot => {
    runtimeConnected = true;
    syncSnapshot(snapshot);
  });
  void Controller.snapshot().then(snapshot => {
    runtimeConnected = true;
    mappingLayer = snapshot.activeLayer === "menu" ? "menu" : "base";
    syncSnapshot(snapshot);
  }).catch(() => {
    runtimeConnected = false;
    syncSnapshot(state);
  });
}
