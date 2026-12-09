import { Controller, events, type Device, type Settings, type Snapshot } from "./mygo";
import { isMyGo } from "mygo-runtime";
import prototypeHtml from "../design-ref/index.html?raw";
import overrides from "./style.css?raw";
import { v3Glyph, v3PinOrder } from "./v3-pad";
import { renderPixelPad } from "./pixel-pad";
import { playClick, playMappingSaved, playScaleTick } from "./ui-sounds";
import { catalog, quickMenuCatalog, defaultSettings, bindingFor, bindingLabel, actionLabel, presetLayers, controlValues } from "./semantics";

type LayerId = "base" | "rb" | "menu";
type ButtonId = "guide" | "touchpad" | "misc1" | "c" | "paddleLeft1" | "paddleRight1" | "paddleLeft2" | "paddleRight2" | "south" | "east" | "west" | "north" | "lb" | "rb" | "back" | "backLong" | "start" | "l3" | "r3" | "lt" | "rt" | "dpadUp" | "dpadDown" | "dpadLeft" | "dpadRight";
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
const buttonIds: ButtonId[] = ["guide", "touchpad", "misc1", "c", "paddleLeft1", "paddleRight1", "paddleLeft2", "paddleRight2", "south", "east", "west", "north", "lb", "rb", "back", "backLong", "start", "l3", "r3", "lt", "rt", "dpadUp", "dpadDown", "dpadLeft", "dpadRight"];
const buttonNames: Record<ButtonId, string> = {
  guide: "主页", touchpad: "触摸板", misc1: "分享 / 截图", c: "C", paddleLeft1: "左背键 1",
  paddleRight1: "右背键 1", paddleLeft2: "左背键 2", paddleRight2: "右背键 2",
  south: "南键", east: "东键", west: "西键", north: "北键", lb: "LB", rb: "RB", lt: "LT", rt: "RT",
  back: "Back", backLong: "Back 长按", start: "Start", l3: "L3", r3: "R3", dpadUp: "十字键 ↑",
  dpadDown: "十字键 ↓", dpadLeft: "十字键 ←", dpadRight: "十字键 →",
};
const ecosystemNames: Record<string, string> = {
  xbox: "Xbox / XInput", ps5: "PS5 DualSense / PS4", switch1: "Switch Pro", switch2: "Switch 2 Pro",
};
const modes: Array<{ id: string; name: string; note: string }> = [
  { id: "hold", name: "按住", note: "持续触发" },
  { id: "tap", name: "短按", note: "轻按触发一次" },
  { id: "long", name: "长按", note: "按住后触发" },
  { id: "short", name: "轻触释放", note: "短按后松开触发" },
];
const quickActions = [
  ["SPACE", "翻越"], ["ESC", "返回"], ["TAB", "工具环"], ["ENTER", "聊天打字"], ["BACKSPACE", "退格"],
  ["LSHIFT", "左 Shift"], ["RSHIFT", "右 Shift"], ["LALT", "左 Alt"], ["RALT", "右 Alt"],
  ["CTRL", "Ctrl"], ["LCTRL", "左 Ctrl"], ["RCTRL", "右 Ctrl"],
  ..."ABCDEFGHIJKLMNOPQRSTUVWXYZ".split("").map(key => [key, key] as const),
  ..."0123456789".split("").map(key => [key, key] as const),
  ...Array.from({ length: 12 }, (_, index) => [`F${index + 1}`, `F${index + 1}`] as const),
  ["UP", "方向键 ↑"], ["DOWN", "方向键 ↓"], ["LEFT", "方向键 ←"], ["RIGHT", "方向键 →"],
  ["HOME", "Home"], ["END", "End"], ["PAGEUP", "Page Up"], ["PAGEDOWN", "Page Down"],
  ["INSERT", "Insert"], ["DELETE", "Delete"], ["CAPSLOCK", "Caps Lock"], ["NUMLOCK", "Num Lock"], ["PRINTSCREEN", "Print Screen"],
  ["MOUSE_LEFT", "鼠标左键"], ["MOUSE_RIGHT", "鼠标右键"], ["MOUSE_MIDDLE", "鼠标中键"], ["MOUSE_X1", "鼠标侧键 1"], ["MOUSE_X2", "鼠标侧键 2"],
  ["WHEEL_UP", "滚轮上"], ["WHEEL_DOWN", "滚轮下"],
  ["toggle_alt_cursor", "光标"], ["hold_alt_cursor", "按住光标"], ["CURSOR_SLOW_TOGGLE", "切换光标速度"], ["CURSOR_HOLD_SLOW", "按住光标"], ["", "清除映射"],
] as const;
const emptyGamepad = { cursorVisible: false, id: "", name: "", ecosystem: "", axes: [0, 0, 0, 0], triggers: [0, 0], buttons: {} };
const defaults = defaultSettings;

let state: Snapshot = {
  settings: structuredClone(defaults), devices: [], gamepad: emptyGamepad, connected: false,
  overlayEnabled: false, paused: false, activeLayer: "base", cursorMode: false, toolRing: false,
  quickMenu:{visible:false,selected:-1},notice:"",calibrationRemaining:0,
  sdlAvailable: false, sdlVersion: "", bleStatus: "", bleDevices: [], lastError: "",
};
let runtimeConnected = false;
let theme: ThemeId = localStorage.getItem("petit-planet-theme") === "light" ? "light" : "dark";
let previewEcosystem = "xbox";
let previewBayx = localStorage.getItem("petit-planet-switch-labels") !== "abxy";
let previewOverride = false;
let previewRb = false;
let showExtraButtons = false;
let mappingLayer: LayerId = "base";
let editingButton: ButtonId | null = null;
let hoveredButton: PinId | null = null;
let recording = false;
let recordingOverlayHotkey = false;
let pressedMouseRecordedAt = 0;
let toastTimer = 0;
let renderStamp = "";
let rangeDraft: Partial<Settings> | null = null;
let pendingRange: Partial<Settings> | null = null;
let savingRange = false;
let rangePreviewTimer = 0;
let rangePreviewAt = 0;
let rangePreview = Promise.resolve(true);
let deviceMenuStamp = "";
let bleRenderStamp = "";
let hudRenderStamp = "";

function mountPrototype() {
  const documentTemplate = new DOMParser().parseFromString(prototypeHtml, "text/html");
  const baseCss = documentTemplate.querySelector("style")?.textContent ?? "";
  documentTemplate.querySelectorAll("script").forEach(script => script.remove());
  document.documentElement.dataset.theme = theme;
  document.title = "星布谷地 · 手柄助手";

  const baseStyle = document.createElement("style");
  baseStyle.dataset.prototype = "v3";
  baseStyle.textContent = baseCss;
  document.head.append(baseStyle);
  const overrideStyle = document.createElement("style");
  overrideStyle.dataset.prototype = "runtime";
  overrideStyle.textContent = overrides;
  document.head.append(overrideStyle);

  if (isHudRoute) {
    document.body.classList.add("hud-page");
    root.innerHTML = `<div class="viewport hud-viewport"><main class="window hud-window" aria-label="游戏内操作提示"><div class="hud-preview-stage hud-transparent-stage"><div class="hud-bar pos-br" id="hudOverlayBar"></div><div class="hud-offline" id="hudOffline"></div></div></main></div>`;
    return;
  }

  if (isMenuRoute) {
    document.body.classList.add("quick-menu-page");
    root.innerHTML = `<main class="quick-menu-overlay"><section id="quickMenuCard" class="quick-menu-card radial" aria-live="polite"></section><div id="quickMenuNotice" class="quick-menu-notice"></div></main>`;
    return;
  }

  root.innerHTML = documentTemplate.body.innerHTML;
  document.querySelectorAll("#devicePopover [data-dev], #nsCapSwitchRow").forEach(node => node.remove());
  const presetMenu = get<HTMLElement>("#presetPopover");
  if (presetMenu) presetMenu.innerHTML = Object.entries(catalog.presets).map(([key, preset]) =>
    `<button type="button" class="menu-item" data-preset="${key}">${preset.name}</button>`).join("");
  const extra = get<HTMLButtonElement>("#btnToggleBackPaddles");
  if (extra) { extra.title = "显示附加按键"; extra.querySelector("span")!.textContent = "附加按键"; }
  const currentDeviceLabel = root.querySelector<HTMLElement>("#currentDeviceLabel");
  if (currentDeviceLabel) currentDeviceLabel.textContent = "未连接设备";
  const adminStatus = root.querySelectorAll<HTMLElement>("#gearPopover .menu-item");
  adminStatus.forEach(node => { if (node.textContent?.includes("管理员权限")) node.remove(); });
  const topbar = root.querySelector<HTMLElement>(".topbar");
  const topbarRight = root.querySelector<HTMLElement>(".topbar-right");
  if (topbar && topbarRight) {
    const banner = document.createElement("aside");
    banner.id = "offlinePreview";
    banner.className = "offline-preview";
    banner.setAttribute("role", "status");
    banner.textContent = "离线只读预览 · MyGo bridge 未连接；设备、按键输入和保存状态均来自真实快照。";
    topbar.insertAdjacentElement("afterend", banner);

    const soundButton = document.createElement("button");
    soundButton.type = "button";
    soundButton.id = "btnSoundToggle";
    soundButton.className = "tactile-pill sound-toggle";
    soundButton.dataset.action = "sound-toggle";
    topbarRight.insertBefore(soundButton, root.querySelector("#btnTopHud"));

    const mappingButton = document.createElement("button");
    mappingButton.type = "button";
    mappingButton.id = "btnMappingState";
    mappingButton.className = "run-pill mapping-pill";
    mappingButton.dataset.action = "mapping-toggle";
    topbarRight.insertBefore(mappingButton, root.querySelector("#btnTopHud"));

    const layerIndicator = document.createElement("span");
    layerIndicator.id = "snapshotLayerStatus";
    layerIndicator.className = "snapshot-layer";
    topbarRight.insertBefore(layerIndicator, mappingButton);
  }

  const modal = root.querySelector<HTMLElement>("#bleModalBackdrop");
  if (modal) {
    const panel = modal.querySelector<HTMLElement>(".ble-modal");
    if (panel) panel.innerHTML = `<div class="radar-ring" aria-hidden="true"><span>BLE</span></div><h2>Switch 2 Pro 蓝牙连接</h2><p class="ble-caption">扫描结果和连接状态仅显示系统返回的数据。</p><div class="ble-status" id="bleStatusLine"></div><div class="ble-modal-actions"><button type="button" class="tactile-pill" data-action="ble-scan">开始扫描</button><button type="button" class="tactile-pill" data-action="ble-stop">停止扫描</button><button type="button" class="tactile-pill" data-action="ble-disconnect">断开连接</button></div><div class="ble-device-list" id="bleDeviceList"></div>`;
  }

  const layerGroup = root.querySelector<HTMLElement>("#layerGroup");
  if (layerGroup) {
    const cursorButton = layerGroup.querySelector<HTMLElement>('[data-layer="cursor"]');
    if (cursorButton) cursorButton.setAttribute("data-layer", "menu");
    layerGroup.querySelectorAll<HTMLElement>("[data-layer]").forEach(button => {
      if (button.dataset.layer === "menu") button.textContent = "菜单光标";
    });
    const rbButton = layerGroup.querySelector<HTMLElement>('[data-layer="rb"]');
    if (rbButton) rbButton.textContent = "RB 菜单";
  }

  const view = get<HTMLElement>("#screen-view");
  if (view) view.innerHTML = renderViewSettings();
  const hudControls=get<HTMLElement>("#screen-hud .hud-controls-col");
  hudControls?.insertAdjacentHTML("afterbegin",renderQuickSettings());
}

function renderQuickSettings() {
  const menu=state.settings.quickMenu;
  const options=quickMenuCatalog.actions.map(action=>`<option value="${action.id}">${action.name}</option>`).join("");
  return `<section class="quick-settings-card"><header><div><b>星海快捷菜单</b><small>按住 RB 呼出 · 短按仍发送表情</small></div><button type="button" class="apple-switch" id="quickMenuEnabled" role="switch" aria-checked="${menu.enabled}" aria-label="启用星海快捷菜单"></button></header><div class="feel-segments quick-style-segments" role="group" aria-label="菜单样式"><button type="button" data-quick-style="radial" aria-pressed="${menu.style==="radial"}">8 向轮盘</button><button type="button" data-quick-style="pad" aria-pressed="${menu.style==="pad"}">纯按键直达</button></div><div class="home-calibration"><span><b>返回我家</b><small id="homePointStatus"></small></span><button type="button" class="tactile-pill" id="btnCalibrateHome">校准位置</button><button type="button" class="tactile-pill" id="btnClearHome">清除</button></div><div class="home-calibration-notice" id="homeCalibrationNotice"></div><div class="quick-slot-grid">${menu.sectors.map((sector,index)=>`<label><span>${index+1} · ${index===7?"返回我家":quickMenuCatalog.actions.find(action=>action.id===sector.id)?.name??"动作"}</span><select data-quick-slot="${index}" aria-label="槽位 ${index+1}">${options}</select></label>`).join("")}</div><button type="button" class="tactile-pill quick-preview-trigger" id="btnPreviewStyle">预览样式</button><div class="quick-preview-mini" id="quickPreviewMini" hidden></div></section>`;
}

function renderViewSettings(): string {
  const slider = (title: string, id: string, label: string, min: number, max: number, step = 1) => `<div class="slim-slider"><div class="slim-row"><label class="slim-title" for="${id}">${title}</label><span class="slim-val num" id="${label}"></span></div><input type="range" id="${id}" min="${min}" max="${max}" step="${step}" aria-label="${title}"/><div class="level-ends"><span>${min}</span><span>${max}</span></div></div>`;
  const toggle = (title: string, id: string) => `<div class="switch-line"><span>${title}</span><button type="button" class="apple-switch" id="${id}" role="switch" aria-checked="false" aria-label="${title}"></button></div>`;
  return `<div class="view-settings"><div class="view-heading"><h2>调到顺手，就去玩吧</h2><p>镜头与菜单光标，可以分别调节。</p></div><div class="view-card"><div class="slim-title">视角手感</div><div class="feel-segments" role="group" aria-label="视角手感">${["classic", "linear", "precise"].map(id => { const mode = catalog.cameraModes[id as keyof typeof catalog.cameraModes]; return `<button type="button" data-camera-mode="${id}" aria-pressed="false"><b>${mode.name}</b><small>${mode.note}</small></button>`; }).join("")}</div>${slider("镜头灵敏度", "rngSens", "lblSens", 1, 10)}${slider("菜单光标速度", "rngCursor", "lblCursor", 1, 10)}${toggle("自动感知光标", "swAutoCursor")}${toggle("反转上下视角", "swInvertY")}<details class="advanced-options"><summary>高级选项</summary>${slider("垂直视角比例", "rngYRatio", "lblYRatio", .5, 1.2, .05)}${slider("左摇杆防漂移", "rngLeftDeadzone", "lblLeftDeadzone", 0, 80)}${slider("右摇杆防漂移", "rngDeadzone", "lblDeadzone", 0, 80)}${slider("扳机灵敏度", "rngTrig", "lblTrig", 0, 100)}${toggle("点击后自动松开 Alt", "swReleaseAlt")}${toggle("震动反馈", "swRumble")}</details></div></div>`;
}

function escapeHtml(value: unknown): string {
  return String(value ?? "").replace(/[&<>"']/g, character => ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;" })[character]!);
}

function get<T extends Element>(selector: string): T | null {
  return root.querySelector<T>(selector);
}

function notify(message: string) {
  const toast = get<HTMLElement>("#runtimeToast") ?? document.createElement("div");
  toast.id = "runtimeToast";
  toast.className = "runtime-toast";
  toast.setAttribute("role", "status");
  toast.textContent = message;
  if (!toast.isConnected) root.append(toast);
  window.clearTimeout(toastTimer);
  toastTimer = window.setTimeout(() => toast.remove(), 3200);
}

async function runBridge(actionName: string, action: () => Promise<unknown>): Promise<boolean> {
  if (!runtimeConnected) {
    notify("离线只读预览：MyGo bridge 未连接，操作未执行。");
    return false;
  }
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
  return ecosystemNames[ecosystem] ?? (ecosystem ? "标准手柄" : "未识别生态");
}

function availableDevices(): Device[] {
  const devices = [...state.devices];
  if (state.connected && state.gamepad.id && !devices.some(device => device.id === state.gamepad.id)) {
    devices.unshift({ id: state.gamepad.id, name: state.gamepad.name, ecosystem: state.gamepad.ecosystem });
  }
  return devices;
}

function selectedDevice(): Device | undefined {
  return availableDevices().find(device => device.id === state.settings.selectedDevice)
    ?? availableDevices().find(device => device.id === state.gamepad.id);
}

function currentEcosystem(): string {
  return state.connected && !previewOverride ? state.gamepad.ecosystem : previewEcosystem;
}

function glyph(id: PinId, ecosystem: string): string {
  if (id === "ls" || id === "rs") return id.toUpperCase();
  const extra: Partial<Record<ButtonId, string>> = { guide: "⌂", touchpad: "触摸板", misc1: "截图", c: "C",
    paddleLeft1: ecosystem === "switch2" ? "GL" : "L1 背", paddleRight1: ecosystem === "switch2" ? "GR" : "R1 背",
    paddleLeft2: "L2 背", paddleRight2: "R2 背", backLong: "Back 长按" };
  return extra[id as ButtonId] ?? v3Glyph(ecosystem, id, previewBayx);
}

function actionFor(layer: LayerId, button: PinId) {
  return bindingFor(state.settings, layer, button);
}

function actionName(key: string): string {
  return actionLabel(key);
}

function renderPin(id: PinId, ecosystem: string, selected = mappingLayer): string {
  if (id === "ls" || id === "rs") {
    const name = id === "ls" ? "左摇杆" : "右摇杆";
    const action = actionFor(selected, id);
    return `<button type="button" class="pin-item axis-pin" data-id="${id}" aria-label="${name}，${bindingLabel(action, selected, id)}"><span class="cap-3d">${id.toUpperCase()}</span><span class="pin-label"><span class="pin-key">${action.key}</span><span class="pin-act">${bindingLabel(action, selected, id)}</span></span></button>`;
  }
  const action = actionFor(selected, id);
  const active = runtimeConnected && state.connected && (id === "lt" ? (state.gamepad.triggers[0] ?? 0) > state.settings.triggerThreshold
    : id === "rt" ? (state.gamepad.triggers[1] ?? 0) > state.settings.triggerThreshold
      : !!state.gamepad.buttons[id]);
  return `<button type="button" class="pin-item ${editingButton === id ? "selected" : ""} ${active ? "pressed" : ""}" data-id="${id}" aria-label="${escapeHtml(buttonNames[id])}，${escapeHtml(action.key || "未设置")}，${escapeHtml(bindingLabel(action, selected, id))}"><span class="cap-3d">${escapeHtml(glyph(id, ecosystem))}</span><span class="pin-label"><span class="pin-key">${escapeHtml(action.key || "未设置")}</span><span class="pin-act">${escapeHtml(bindingLabel(action, selected, id))}</span></span></button>`;
}

function renderDeviceMenu() {
  const menu = get<HTMLElement>("#devicePopover");
  if (!menu) return;
  const available = availableDevices();
  const nextStamp = JSON.stringify({ devices: available, selected: state.settings.selectedDevice, connected: state.connected, previewEcosystem, previewBayx, runtimeConnected });
  if (nextStamp !== deviceMenuStamp) {
    const deviceButtons = available.map(device => `<button type="button" class="menu-item ${device.id === state.settings.selectedDevice ? "selected" : ""}" data-device="${escapeHtml(device.id)}"><span>${escapeHtml(device.name)}</span><span class="num device-ecosystem">${escapeHtml(mapName(device.ecosystem))}</span></button>`).join("");
    const separator = menu.querySelector(".menu-sep")?.outerHTML ?? "<div class=\"menu-sep\"></div>";
    const bleButton = menu.querySelector("#btnOpenBleModal")?.outerHTML ?? "";
    const previews = Object.entries(ecosystemNames).map(([ecosystem, name]) => `<button type="button" class="menu-item ${previewEcosystem === ecosystem ? "selected" : ""}" data-preview-ecosystem="${ecosystem}"><span>${escapeHtml(name)}</span><span class="num device-ecosystem">外观</span></button>`).join("");
    const bayxControls = currentEcosystem().startsWith("switch")
      ? `<div class="menu-sub-row"><span>Switch 键帽顺序</span><div class="sub-seg"><button type="button" class="sub-opt ${previewBayx ? "active" : ""}" data-bayx="bayx" style="height:22px;padding:0 9px;font-size:11px;">BAYX</button><button type="button" class="sub-opt ${previewBayx ? "" : "active"}" data-bayx="abxy" style="height:22px;padding:0 9px;font-size:11px;">ABXY</button></div></div>`
      : "";
    menu.innerHTML = `<div class="menu-group-label">真实设备</div>${deviceButtons || `<div class="device-menu-empty">${runtimeConnected ? "未检测到已连接设备" : "离线预览 · 等待 MyGo 快照"}</div>`}${separator}<div class="menu-group-label">外观预览 · 仅本机</div>${previews}${bayxControls}${separator}${bleButton}`;
    deviceMenuStamp = nextStamp;
  }
  const label = get<HTMLElement>("#currentDeviceLabel");
  if (label) label.textContent = state.connected ? state.gamepad.name : "未连接设备";
  const dot = get<HTMLElement>("#deviceDot");
  dot?.classList.toggle("paused", !state.connected);
  dot?.classList.toggle("connected", state.connected);
}

function renderPadStage(force = false) {
  const ecosystem = currentEcosystem();
  const stamp = `${ecosystem}|${previewBayx}|${mappingLayer}|${theme}|${JSON.stringify(state.settings.layers)}`;
  if (!force && stamp === renderStamp) return;
  renderStamp = stamp;
  const left = get<HTMLElement>("#leftPins");
  const right = get<HTMLElement>("#rightPins");
  const svg = get<SVGElement>("#padSvg");
  const { left: leftOrder, right: rightOrder } = v3PinOrder(ecosystem);
  if (left) left.innerHTML = leftOrder.map(id => renderPin(id as PinId, ecosystem)).join("");
  if (right) right.innerHTML = rightOrder.map(id => renderPin(id as PinId, ecosystem)).join("");
  const extra = get<HTMLElement>("#paddlesStrip");
  if (extra) {
    const buttons: ButtonId[] = ["guide", "misc1", "backLong", "paddleLeft1", "paddleRight1"];
    if (ecosystem === "ps5") buttons.push("touchpad", "paddleLeft2", "paddleRight2");
    if (ecosystem === "xbox") buttons.push("paddleLeft2", "paddleRight2");
    if (ecosystem === "switch2") buttons.push("c");
    extra.classList.toggle("visible", showExtraButtons);
    extra.innerHTML = showExtraButtons ? buttons.map(id => renderPin(id, ecosystem)).join("") : "";
  }
  if (svg) {
    svg.setAttribute("viewBox", "0 0 480 340");
    svg.setAttribute("preserveAspectRatio", "none");
    svg.setAttribute("shape-rendering", "crispEdges");
    svg.innerHTML = renderPixelPad(ecosystem, editingButton, hoveredButton, previewBayx);
    svg.setAttribute("aria-label", `${mapName(ecosystem)} 外观预览与按键映射`);
  }
  updatePressedState();
}

function updatePressedState() {
  root.querySelectorAll<HTMLElement | SVGElement>(".pin-item[data-id], .pad-spot[data-id]").forEach(element => {
    const id = element.dataset.id ?? "";
    element.classList.toggle("selected", id === editingButton);
    element.classList.toggle("hovered", id === hoveredButton);
    const pressed = runtimeConnected && state.connected && (id === "lt" ? (state.gamepad.triggers[0] ?? 0) > state.settings.triggerThreshold
      : id === "rt" ? (state.gamepad.triggers[1] ?? 0) > state.settings.triggerThreshold
        : !!state.gamepad.buttons[id]);
    element.classList.toggle("pressed", pressed);
  });
}

function updateRangeFill(input: HTMLInputElement) {
  const min = Number(input.min);
  const max = Number(input.max);
  const value = Number(input.value);
  const fill = input.id === "rngSens" || input.id === "rngCursor" ? value / 10 : (value - min) / (max - min);
  input.style.setProperty("--fill", `${fill * 100}%`);
}

function renderRanges() {
  const values: Array<[string, string]> = [
    ["#lblSens", `${state.settings.cameraLevel} 档`], ["#lblYRatio", `${state.settings.verticalScale.toFixed(2)}×`],
    ["#lblCursor", `${state.settings.cursorLevel} 档`],
    ["#lblDeadzone", `${Math.round(state.settings.rightDeadzone * 100)}%`],
    ["#lblLeftDeadzone", `${Math.round(state.settings.leftDeadzone * 100)}%`],
    ["#lblTrig", `${Math.round(state.settings.triggerThreshold * 100)}%`],
  ];
  for (const [selector, value] of values) {
    const node = get<HTMLElement>(selector);
    if (node) node.textContent = value;
  }
  const inputValues: Array<[string, number]> = [
    ["#rngSens", state.settings.cameraLevel], ["#rngYRatio", state.settings.verticalScale],
    ["#rngCursor", state.settings.cursorLevel],
    ["#rngDeadzone", state.settings.rightDeadzone * 100], ["#rngLeftDeadzone", state.settings.leftDeadzone * 100],
    ["#rngTrig", state.settings.triggerThreshold * 100], ["#rngHudAlpha", state.settings.overlayOpacity * 100],
  ];
  for (const [selector, value] of inputValues) {
    const input = get<HTMLInputElement>(selector);
    if (input && !(document.activeElement === input && rangeDraft)) input.value = String(value);
    if (input) updateRangeFill(input);
  }
}

function renderHudBar() {
  if(isMenuRoute){renderQuickMenu();return;}
  const bar = get<HTMLElement>("#hudOverlayBar");
  if (!bar) return;
  const position = ({ "top-left": "pos-tl", "top-right": "pos-tr", "bottom-left": "pos-bl", "bottom-center": "pos-bc", "bottom-right": "pos-br" } as Record<string, string>)[state.settings.overlayPosition] ?? "pos-br";
  const rbExpanded = (!isHudRoute && previewRb) || (runtimeConnected && state.activeLayer === "rb");
  const expanded = rbExpanded || !state.settings.overlayCompact;
  const cursorMode = runtimeConnected && state.cursorMode && !previewRb;
  const layer: LayerId = cursorMode ? "menu" : rbExpanded ? "rb" : "base";
  bar.className = `hud-bar ${position} ${expanded ? "expanded-grid" : ""} ${isHudRoute && runtimeConnected && !state.overlayEnabled ? "off" : ""} ${cursorMode ? "cursor-active" : ""}`;
  bar.style.setProperty("--hud-alpha", isHudRoute && isMyGo() ? "1" : state.settings.overlayOpacity.toFixed(2));
  const configured = buttonIds.filter(id => actionFor(layer, id).key !== "");
  const primary: PinId[] = state.toolRing ? ["lb", "lt", "rt", "ls"] : cursorMode ? ["south", "rt", "east", "r3"] : ["east", "rb", "l3", "south"];
  const items = expanded ? configured : [...primary, ...configured.filter(id => !primary.includes(id))].slice(0, 4);
  const currentName = runtimeConnected && state.connected ? state.gamepad.name : "未连接设备";
  const units = items.map(id => {
    const action = actionFor(layer, id);
    return { id, key: glyph(id, state.connected ? state.gamepad.ecosystem : currentEcosystem()), label: bindingLabel(action, layer, id) };
  });
  const actualLayer = previewRb ? "RB 菜单预览" : !runtimeConnected ? "离线预览" : state.toolRing ? "工具环 · 推方向选择" : cursorMode ? "菜单光标" : rbExpanded ? "RB 菜单" : "基础层";
  const structureStamp = `${layer}|${units.map(unit => `${unit.id}:${unit.key}:${unit.label}`).join("|")}`;
  if (structureStamp !== hudRenderStamp) {
    bar.innerHTML = `<div class="hud-device-row"><span class="hud-device-led"></span><b data-hud-device></b><span class="hud-layer-state" data-hud-layer></span></div><div class="hud-actions">${units.map(unit => `<span class="hud-unit" data-button="${unit.id}"><span class="hud-key">${escapeHtml(unit.key)}</span><span>${escapeHtml(unit.label)}</span></span>`).join("")}</div>`;
    hudRenderStamp = structureStamp;
  }
  bar.querySelector(".hud-device-led")?.classList.toggle("idle", !runtimeConnected || !state.connected);
  const device = bar.querySelector<HTMLElement>("[data-hud-device]");
  if (device) device.textContent = currentName;
  const layerState = bar.querySelector<HTMLElement>("[data-hud-layer]");
  if (layerState) {
    layerState.className = `hud-layer-state ${cursorMode ? "cursor" : rbExpanded ? "expanded" : ""}`;
    layerState.textContent = actualLayer;
  }
  bar.querySelectorAll<HTMLElement>(".hud-unit[data-button]").forEach(unit => {
    const id = unit.dataset.button ?? "";
    unit.classList.toggle("active", runtimeConnected && state.connected && !!state.gamepad.buttons[id]);
  });
  if (isHudRoute) {
    const notice = get<HTMLElement>("#hudOffline");
    if (notice) notice.textContent = state.calibrationRemaining>0?`请切回游戏，将鼠标停在「返回我家」按钮上（${state.calibrationRemaining-1||1}…）`:state.notice||(!runtimeConnected?"离线只读预览 · 等待 MyGo 快照":"");
  }
}

function faceGlyph(id: string, ecosystem: string) { return v3Glyph(ecosystem,id,ecosystem.startsWith("switch") && previewBayx); }
function renderQuickMenu() {
  const card=get<HTMLElement>("#quickMenuCard"); if(!card)return;
  const menu=state.settings.quickMenu, ecosystem=state.connected?state.gamepad.ecosystem:currentEcosystem();
  const actions=quickMenuCatalog.actions;
  const title=(id:string)=>actions.find(action=>action.id===id)?.name??"未设置";
  const iconPaths=["M12 3v18M3 12h18","M7 4h10l2 16H5L7 4Zm2 5h6","M4 6h16M6 6v14h12V6M9 10h6M9 14h6","M4 19l5-14 5 14m-8-5h6M14 13h5m-2-2 2 2-2 2","M12 3 3 8v8l9 5 9-5V8l-9-5Zm0 0v18m9-13L3 16","M4 12a8 8 0 1 0 2-5m-2-3v5h5","M12 3v18m-9-9h18M5 5l14 14m0-14L5 19","M4 8h16M6 8v12h12V8m-9-4v4m6-4v4"];
  const entry=(index:number,id:string,shortcut="",selected=false)=>`<div class="quick-slot ${selected?"selected":""}" style="--slot:${index}"><span class="quick-icon"><svg viewBox="0 0 24 24" aria-hidden="true"><path d="${iconPaths[index%iconPaths.length]}"/></svg></span><b>${escapeHtml(title(id))}</b>${id==="home"&&!menu.home.calibrated?"<small>待校准</small>":""}${shortcut?`<span class="quick-cap">${escapeHtml(shortcut)}</span>`:""}</div>`;
  const sectors=menu.sectors;
  const pointerIndex=state.quickMenu.selected;
  const pointerAngle=pointerIndex>=0?pointerIndex*Math.PI/4:0;
  const pointerX=Math.round(Math.sin(pointerAngle)*72);
  const pointerY=Math.round(-Math.cos(pointerAngle)*72);
  if(menu.style==="radial") {
    const center=state.quickMenu.selected>=0&&state.quickMenu.selected<sectors.length?title(sectors[state.quickMenu.selected]!.id):"右摇杆选择";
    card.className="quick-menu-card radial";
    card.innerHTML=`<header><b>星海快捷菜单</b><span>松开 ${escapeHtml(faceGlyph("rb",ecosystem))} 确认</span></header><div class="radial-dial">${sectors.map((slot,index)=>entry(index,slot!.id,"",state.quickMenu.selected===index)).join("")}<span class="radial-pointer" style="transform:translate(${pointerX}px,${pointerY}px)" aria-hidden="true"></span><div class="radial-core"><svg viewBox="0 0 24 24" aria-hidden="true"><path d="m12 2 2.6 7.4L22 12l-7.4-2.6L12 22l-2.6-7.4L2 12l7.4-2.6L12 2Z"/></svg><b>${escapeHtml(center)}</b></div></div><div class="quick-direct">${[["west","plant"],["north","stow"],["south","pattern"],["east","guide"],["r3","cursor"]].map(([button,id],index)=>entry(index,id!,faceGlyph(button!,ecosystem))).join("")}</div>`;
  } else {
    const pad=configuredPadSlots(sectors,ecosystem);
    card.className="quick-menu-card pad";
    card.innerHTML=`<header><b>星海快捷菜单</b><span>按键直达</span></header><div class="pad-panels"><div class="pad-diamond">${pad.slice(0,4).map((slot,index)=>entry(index,slot.id,slot.cap)).join("")}</div><div class="pad-diamond">${pad.slice(4,8).map((slot,index)=>entry(index+4,slot.id,slot.cap)).join("")}</div></div><footer><span>${escapeHtml(faceGlyph("lb",ecosystem))} 收起工具</span><span>${escapeHtml(faceGlyph("r3",ecosystem))} 切换光标模式</span></footer>`;
  }
  const notice=get<HTMLElement>("#quickMenuNotice");if(notice)notice.textContent=state.notice;
}

function configuredPadSlots(sectors:Settings["quickMenu"]["sectors"],ecosystem:string) {
  return [["dpadUp",0],["dpadLeft",5],["dpadRight",1],["dpadDown",2],["north",3],["west",6],["east",4],["south",7]].map(([button,index])=>({id:sectors[index as number]?.id??"home",cap:({dpadUp:"↑",dpadLeft:"←",dpadRight:"→",dpadDown:"↓"} as Record<string,string>)[button as string]??faceGlyph(button as string,ecosystem)}));
}

function renderBle() {
  const status = get<HTMLElement>("#bleStatusLine");
  const list = get<HTMLElement>("#bleDeviceList");
  if (status) status.textContent = state.bleStatus || (runtimeConnected ? "蓝牙状态等待系统快照" : "离线只读预览：蓝牙服务未连接");
  if (list) {
    const nextStamp = JSON.stringify({ devices: state.bleDevices, runtimeConnected });
    if (nextStamp !== bleRenderStamp) {
      if (state.bleDevices.length) {
        list.innerHTML = state.bleDevices.map(device => `<div class="ble-device-row"><span><b>${escapeHtml(device.name)}</b><small>${escapeHtml(device.address)} · ${device.rssi} dBm</small></span><button type="button" class="connect-pill" data-ble-address="${escapeHtml(device.address)}">连接</button></div>`).join("");
      } else {
        list.innerHTML = `<div class="device-menu-empty">${runtimeConnected ? "没有扫描到附近设备" : "连接运行时后可扫描真实蓝牙设备"}</div>`;
      }
      bleRenderStamp = nextStamp;
    }
  }
}

function updateRuntimeLocks() {
  const offline = !runtimeConnected;
  root.querySelector<HTMLElement>(".window")?.classList.toggle("preview-offline", offline);
  const banner = get<HTMLElement>("#offlinePreview");
  if (banner) {
    banner.hidden = !offline;
    banner.textContent = "离线只读预览 · MyGo bridge 未连接；设备、输入状态和保存结果不会被模拟。";
  }
  const hudNotice = get<HTMLElement>("#hudOffline");
  if (hudNotice) hudNotice.textContent = offline ? "离线只读预览 · MyGo bridge 未连接" : "";
  const writeControls = [
    "#btnMappingState", "#btnRunState", "#btnTopHud", "#btnRecordKey", "#btnResetKey", "#btnToggleAutoGame",
    "#btnExportCfg", "#btnImportCfg", "#btnResetAll", "#btnBleConnect", "[data-action='ble-scan']",
    "[data-action='ble-stop']", "[data-action='ble-disconnect']", "[data-device]", "[data-preset]",
    "[data-trig]", "[data-camera-mode]", "#btnHudHotkey", "[data-hmode]", "[data-pos]", ".act-cell", "#screen-view input[type='range']",
    "#screen-hud input[type='range']", ".apple-switch", "[data-ble-address]",
  ];
  root.querySelectorAll<HTMLButtonElement | HTMLInputElement>(writeControls.join(",")).forEach(control => {
    control.disabled = offline;
  });
}

function renderDrawer() {
  if (!editingButton) return;
  const action = actionFor(mappingLayer, editingButton);
  const ecosystem = currentEcosystem();
  const cap = get<HTMLElement>("#drawerCap");
  const name = get<HTMLElement>("#drawerKeyName");
  if (cap) cap.textContent = glyph(editingButton, ecosystem);
  if (name) name.textContent = `${buttonNames[editingButton]} · ${bindingLabel(action, mappingLayer, editingButton)}`;
  get<HTMLElement>("#btnRecordKey")?.classList.toggle("recording", recording);
  const recordText = get<HTMLElement>("#recordBtnText");
  if (recordText) recordText.textContent = recording ? "请按键盘、鼠标或滚轮…" : "按键盘 / 鼠标 / 滚轮录制";
  const grid = get<HTMLElement>("#actionGrid");
  if (grid && !grid.childElementCount) {
    grid.innerHTML = quickActions.map(([key, title]) => `<button type="button" class="act-cell" data-action-key="${key}"><span>${escapeHtml(actionLabel(key) === key ? title : actionLabel(key))}</span><span class="num">${escapeHtml(key)}</span></button>`).join("");
  }
  grid?.querySelectorAll<HTMLElement>("[data-action-key]").forEach(button => button.classList.toggle("active", button.dataset.actionKey === action.key));
  let hint = get<HTMLElement>("#bindingHint");
  if (!hint && name) { hint = document.createElement("p"); hint.id = "bindingHint"; name.insertAdjacentElement("afterend", hint); }
  if (hint) hint.textContent = mappingLayer === "base" && editingButton === "rb" ? `短按 ${action.key || "未设置"} · ${actionLabel(action.key)}；按住进入更多操作` : mappingLayer === "base" && editingButton === "back" ? `短按 ${action.key} · ${actionLabel(action.key)}；长按 ${actionFor("base", "backLong").key} · ${actionLabel(actionFor("base", "backLong").key)}` : `${action.key || "未设置"} · ${modes.find(mode => mode.id === action.mode)?.name ?? action.mode}`;
  root.querySelectorAll<HTMLElement>("#triggerSeg [data-trig]").forEach(button => button.classList.toggle("active", button.dataset.trig === action.mode));
}

function updateRuntimeStatus() {
  const deviceName = runtimeConnected && state.connected ? state.gamepad.name : "未连接设备";
  const online = get<HTMLElement>("#deviceDot");
  online?.classList.toggle("paused", !runtimeConnected || !state.connected);
  const run = get<HTMLElement>("#btnRunState");
  const runDot = get<HTMLElement>("#runDot");
  const runText = get<HTMLElement>("#runText");
  const runLabel = !runtimeConnected ? "离线只读" : state.paused ? "已暂停" : state.connected ? "运行中" : "等待设备";
  run?.classList.toggle("paused", state.paused || !runtimeConnected);
  runDot?.classList.toggle("paused", state.paused || !state.connected);
  if (runText) runText.textContent = runLabel;
  const mappingButton = get<HTMLElement>("#btnMappingState");
  if (mappingButton) {
    const enabled = runtimeConnected && state.settings.mappingEnabled;
    mappingButton.classList.toggle("paused", !enabled || !runtimeConnected);
    if (!mappingButton.childElementCount) mappingButton.innerHTML = `<span class="led-dot"></span><span></span>`;
    mappingButton.firstElementChild?.classList.toggle("paused", !enabled);
    mappingButton.lastElementChild!.textContent = runtimeConnected ? enabled ? "映射已启用" : "映射已关闭" : "映射状态未知";
  }
  const soundButton = get<HTMLButtonElement>("#btnSoundToggle");
  if (soundButton) {
    const enabled = state.settings.soundEnabled;
    soundButton.classList.toggle("muted", !enabled);
    soundButton.setAttribute("aria-pressed", String(enabled));
    soundButton.setAttribute("aria-label", enabled ? "关闭音效" : "开启音效");
    if (!soundButton.childElementCount) soundButton.innerHTML = `<svg viewBox="0 0 16 16" shape-rendering="crispEdges" aria-hidden="true"><path d="M1 6h3l4-4v12l-4-4H1z"/><path class="sound-wave" d="M10 5a4 4 0 0 1 0 6m2-8a7 7 0 0 1 0 10"/></svg><span></span>`;
    soundButton.lastElementChild!.textContent = enabled ? "音效开" : "已静音";
  }
  const topHud = get<HTMLElement>("#btnTopHud");
  topHud?.classList.toggle("active", state.overlayEnabled);
  const autoGame = get<HTMLElement>("#autoGameText");
  if (autoGame) autoGame.textContent = state.settings.globalTest ? "全局" : "已开启";
  const themeText = get<HTMLElement>("#themeValText");
  if (themeText) themeText.textContent = theme === "dark" ? "星夜石墨" : "晨光暖纸";
  const layerText = get<HTMLElement>("#snapshotLayerStatus");
  if (layerText) layerText.textContent = runtimeConnected ? `实际层 · ${state.cursorMode ? "菜单光标" : state.activeLayer === "rb" ? "RB 菜单" : "基础"}` : "实际层 · 离线未知";
  const screenTitle = get<HTMLElement>("#screen-keys");
  if (screenTitle) screenTitle.setAttribute("aria-label", `按键映射 · ${deviceName}`);
  const runtimeLine = get<HTMLElement>("#runtimeHealth");
  if (runtimeLine) runtimeLine.textContent = state.lastError || (state.sdlAvailable ? `SDL ${state.sdlVersion}` : runtimeConnected ? "SDL 尚未加载" : "等待 MyGo bridge");
}

function updateSettingsControls() {
  const settings = state.settings;
  get<HTMLElement>("#swAutoCursor")?.setAttribute("aria-checked", String(settings.autoCursorDetect));
  get<HTMLElement>("#swReleaseAlt")?.setAttribute("aria-checked", String(settings.autoReleaseAltOnClick));
  root.querySelectorAll<HTMLElement>("[data-camera-mode]").forEach(button => button.setAttribute("aria-pressed", String(button.dataset.cameraMode === settings.cameraMode)));
  const invert = get<HTMLButtonElement>("#swInvertY");
  invert?.setAttribute("aria-checked", String(settings.invertY));
  const rumble = get<HTMLButtonElement>("#swRumble");
  rumble?.setAttribute("aria-checked", String(settings.vibration));
  const hud = get<HTMLButtonElement>("#swHudOn");
  hud?.setAttribute("aria-checked", String(state.overlayEnabled));
  const hudMode = get<HTMLElement>("#hudModeSeg");
  hudMode?.querySelectorAll<HTMLElement>("[data-hmode]").forEach(button => button.classList.toggle("active", (button.dataset.hmode === "compact") === settings.overlayCompact));
  const position = ({ "top-left": "pos-tl", "top-right": "pos-tr", "bottom-left": "pos-bl", "bottom-center": "pos-bc", "bottom-right": "pos-br" } as Record<string, string>)[settings.overlayPosition] ?? "pos-br";
  root.querySelectorAll<HTMLElement>("#hudPosPicker [data-pos]").forEach(button => button.classList.toggle("active", button.dataset.pos === position));
  const profileName = get<HTMLElement>("#presetBtnText");
  if (profileName) profileName.textContent = settings.profile || "标准映射";
  const hudAlpha = get<HTMLElement>("#lblHudAlpha");
  if (hudAlpha) hudAlpha.textContent = `${Math.round(settings.overlayOpacity * 100)}%`;
  const hotkey = get<HTMLElement>("#btnHudHotkey");
  if (hotkey && !recordingOverlayHotkey) hotkey.textContent = settings.toggleOverlayKey;
  updateQuickSettings();
  root.querySelectorAll<HTMLElement>("#presetPopover [data-preset]").forEach(button =>
    button.classList.toggle("selected", catalog.presets[button.dataset.preset as keyof typeof catalog.presets]?.name === settings.profile));
}

function updateQuickSettings() {
  const menu=state.settings.quickMenu;
  get<HTMLButtonElement>("#quickMenuEnabled")?.setAttribute("aria-checked",String(menu.enabled));
  root.querySelectorAll<HTMLElement>("[data-quick-style]").forEach(button=>button.setAttribute("aria-pressed",String(button.dataset.quickStyle===menu.style)));
  root.querySelectorAll<HTMLSelectElement>("[data-quick-slot]").forEach((select,index)=>{if(menu.sectors[index]){select.value=menu.sectors[index]!.id;const label=select.parentElement?.querySelector("span");if(label)label.textContent=`${index+1} · ${quickActionName(menu.sectors[index]!.id)}`;}});
  const status=get<HTMLElement>("#homePointStatus");
  if(status)status.textContent=menu.home.calibrated?`已校准（${Math.round(menu.home.rx*100)}%, ${Math.round(menu.home.ry*100)}%）`:"未校准";
  const clear=get<HTMLButtonElement>("#btnClearHome");if(clear)clear.disabled=!menu.home.calibrated||!runtimeConnected;
  const calibrate=get<HTMLButtonElement>("#btnCalibrateHome");if(calibrate){calibrate.disabled=!runtimeConnected;calibrate.textContent=state.calibrationRemaining>0?`${state.calibrationRemaining} 秒`:menu.home.calibrated?"重新校准":"校准位置";}
  const notice=get<HTMLElement>("#homeCalibrationNotice");if(notice)notice.textContent=state.notice;
  renderQuickStylePreview();
}

function quickActionName(id:string) { return quickMenuCatalog.actions.find(action=>action.id===id)?.name??"未设置"; }

function renderQuickStylePreview() {
  const preview=get<HTMLElement>("#quickPreviewMini");
  if(!preview||preview.hidden)return;
  const menu=state.settings.quickMenu;
  if(menu.style==="radial") {
    preview.innerHTML=`<div class="quick-style-sample radial">${menu.sectors.map((slot,index)=>`<span class="preview-sector sector-${index}">${escapeHtml(quickActionName(slot.id))}</span>`).join("")}<b>星海菜单</b></div><small>底部直达：精准种植 · 收起工具 · 滚筒图案 · 生活指南 · 光标模式</small>`;
  } else {
    const pad=configuredPadSlots(menu.sectors,state.connected?state.gamepad.ecosystem:currentEcosystem());
    preview.innerHTML=`<div class="quick-style-sample pad"><div>${pad.slice(0,4).map(slot=>`<span>${escapeHtml(quickActionName(slot.id))}</span>`).join("")}</div><div>${pad.slice(4,8).map(slot=>`<span>${escapeHtml(quickActionName(slot.id))}<small>${escapeHtml(slot.cap)}</small></span>`).join("")}</div></div><small>LB 收起工具 · R3 切换光标模式</small>`;
  }
}

function syncSnapshot(next: Snapshot) {
  state = next;
  if (rangeDraft) state.settings = { ...state.settings, ...rangeDraft };
  updateRuntimeLocks();
  renderDeviceMenu();
  updateRuntimeStatus();
  updateSettingsControls();
  renderPadStage();
  updatePressedState();
  renderRanges();
  renderHudBar();
  renderBle();
  renderDrawer();
}

async function refreshSnapshot() {
  await runBridge("读取设备快照", async () => syncSnapshot(await Controller.snapshot()));
}

async function saveSettings(changes: Partial<Settings>, changedKey: keyof Settings) {
  const next = { ...state.settings, ...changes };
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
  const ok = await runBridge("保存按键映射", () => Controller.setLayerAction(layer, button, key, mode));
  if (!ok) return;
  playMappingSaved(state.settings.soundEnabled);
  state.settings.layers[layer] ??= {};
  state.settings.layers[layer][button] = { key, mode };
  recording = false;
  renderStamp = "";
  renderPadStage();
  renderDrawer();
  renderHudBar();
  notify(`${buttonNames[button]} 已保存为 ${key || "未设置"} · ${mode}`);
}

function openDrawer(button: ButtonId) {
  if (!runtimeConnected) {
    notify("离线预览暂不可编辑映射。");
    return;
  }
  editingButton = button;
  recording = false;
  renderDrawer();
  get<HTMLElement>("#keyDrawer")?.classList.add("open");
  get<HTMLElement>("#drawerScrim")?.classList.add("open");
  updatePressedState();
}

function closeDrawer() {
  editingButton = null;
  recording = false;
  get<HTMLElement>("#keyDrawer")?.classList.remove("open");
  get<HTMLElement>("#drawerScrim")?.classList.remove("open");
  updatePressedState();
}

function canonicalKey(event: KeyboardEvent): string {
  const named: Record<string, string> = {
    " ": "SPACE", Escape: "ESC", Tab: "TAB", Enter: "ENTER", Shift: event.location === 2 ? "RSHIFT" : "LSHIFT",
    Alt: event.location === 2 ? "RALT" : "LALT", Control: event.location === 2 ? "RCTRL" : "LCTRL",
    ArrowUp: "UP", ArrowDown: "DOWN", ArrowLeft: "LEFT", ArrowRight: "RIGHT",
    Backspace: "BACKSPACE", Delete: "DELETE", Home: "HOME", End: "END", PageUp: "PAGEUP", PageDown: "PAGEDOWN",
  };
  return named[event.key] ?? (event.key.length === 1 ? event.key.toUpperCase() : event.key.toUpperCase());
}

function startRecording() {
  if (!runtimeConnected) {
    notify("离线只读预览：无法录制或保存输入。");
    return;
  }
  if (!editingButton) return;
  recording = true;
  renderDrawer();
}

async function selectDevice(id: string) {
  const device = availableDevices().find(candidate => candidate.id === id);
  if (!device) return;
  const ok = await runBridge("选择设备", () => Controller.setSelectedDevice(id));
  if (ok) {
    previewOverride = false;
    closePopovers();
    await refreshSnapshot();
  }
}

function closePopovers() {
  root.querySelectorAll<HTMLElement>(".popover.open").forEach(popover => popover.classList.remove("open"));
}

function openPopover(buttonSelector: string, popoverSelector: string) {
  const popover = get<HTMLElement>(popoverSelector);
  const open = popover?.classList.contains("open") ?? false;
  closePopovers();
  if (!open) {
    popover?.classList.add("open");
    get<HTMLElement>(buttonSelector)?.setAttribute("aria-expanded", "true");
  }
}

function setScreen(screen: string) {
  closeDrawer();
  root.querySelectorAll<HTMLElement>(".seg-tab[data-screen]").forEach(tab => {
    const active = tab.dataset.screen === screen;
    tab.classList.toggle("active", active);
    tab.setAttribute("aria-selected", String(active));
  });
  root.querySelectorAll<HTMLElement>(".screen").forEach(section => section.classList.toggle("active", section.id === `screen-${screen}`));
}

async function applyPreset(name: string) {
  await runBridge("应用映射预设", async () => {
    await Controller.applyPreset(name);
    syncSnapshot(await Controller.snapshot());
  });
}

async function setMappingEnabled(enabled: boolean) {
  await saveSettings({ mappingEnabled: enabled }, "mappingEnabled");
}

async function importSettingsFile(input: HTMLInputElement) {
  const file = input.files?.[0];
  if (!file) return;
  try {
    const text = await file.text();
    JSON.parse(text) as Settings;
    const ok = await runBridge("导入配置", () => Controller.importSettings(text));
    if (ok) await refreshSnapshot();
  } catch (error) {
    notify(error instanceof Error ? `配置导入失败：${error.message}` : "配置文件格式无效。");
  } finally {
    input.value = "";
  }
}

async function exportSettings() {
  const ok = await runBridge("导出配置", async () => {
    const text = await Controller.exportSettings();
    const link = document.createElement("a");
    const url = URL.createObjectURL(new Blob([text], { type: "application/json" }));
    link.href = url;
    link.download = "petit-planet-config.json";
    link.click();
    URL.revokeObjectURL(url);
  });
  if (ok) notify("配置 JSON 已导出。");
}

async function changeRange(input: HTMLInputElement, persist: boolean) {
  const keyMap: Record<string, keyof Settings> = {
    rngSens: "cameraLevel", rngYRatio: "verticalScale", rngCursor: "cursorLevel",
    rngDeadzone: "rightDeadzone", rngLeftDeadzone: "leftDeadzone", rngTrig: "triggerThreshold", rngHudAlpha: "overlayOpacity",
  };
  const key = keyMap[input.id];
  if (!key) return;
  const factor = key === "rightDeadzone" || key === "leftDeadzone" || key === "triggerThreshold" || key === "overlayOpacity" ? .01 : 1;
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
        rangePreview = rangePreview.then(() => runBridge("实时预览视角手感", () => Controller.previewSettings(preview)));
      }, delay);
    }
    return;
  }
  window.clearTimeout(rangePreviewTimer);
  if (!runtimeConnected) return;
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
  } finally { savingRange = false; rangeDraft = null; }
  if (persist) await refreshSnapshot();
}

async function openBleModal() {
  get<HTMLElement>("#bleModalBackdrop")?.classList.add("open");
  renderBle();
}

function bindEvents() {
  if (isHudRoute || isMenuRoute) return;
  root.addEventListener("click", async event => {
    if (performance.now() - pressedMouseRecordedAt < 280) {
      pressedMouseRecordedAt = 0;
      return;
    }
    const target = (event.target as HTMLElement).closest<HTMLElement>("[data-camera-mode],#swAutoCursor,#swReleaseAlt,[data-screen],[data-layer],[data-action],[data-id],[data-preset],[data-device],[data-preview-ecosystem],[data-bayx],[data-trig],[data-hmode],[data-pos],[data-action-key],[data-ble-address],[data-quick-style],#quickMenuEnabled,#btnCalibrateHome,#btnClearHome,#btnPreviewStyle,#btnDeviceMenu,#btnGearMenu,#btnPresetMenu,#btnToggleBackPaddles,#btnTopHud,#btnRunState,#btnToggleTheme,#btnToggleAutoGame,#btnOpenBleModal,#btnRecordKey,#btnCloseDrawer,#drawerScrim,#btnResetKey,#btnExportCfg,#btnImportCfg,#btnResetAll,#btnHudHotkey,#btnHoldRbPreview,#swInvertY,#swRumble,#swHudOn,#btnBleConnect");
    if (!target) return;
    if (target.dataset.action !== "mapping-toggle" && target.dataset.action !== "sound-toggle" &&
      target.dataset.actionKey === undefined && target.dataset.trig === undefined && target.id !== "btnResetKey" &&
      target.id !== "btnRecordKey" && target.id !== "btnRunState") playClick(state.settings.soundEnabled);
    if (target.dataset.cameraMode) {
      const cameraMode = target.dataset.cameraMode;
      await saveSettings({ cameraMode, ...controlValues({ ...state.settings, cameraMode }) }, "cameraMode");
      return;
    }
    if (target.id === "swAutoCursor") { await saveSettings({ autoCursorDetect: !state.settings.autoCursorDetect }, "autoCursorDetect"); return; }
    if (target.id === "swReleaseAlt") { await saveSettings({ autoReleaseAltOnClick: !state.settings.autoReleaseAltOnClick }, "autoReleaseAltOnClick"); return; }

    if (target.dataset.screen) { setScreen(target.dataset.screen); return; }
    if (target.id === "btnDeviceMenu") { openPopover("#btnDeviceMenu", "#devicePopover"); return; }
    if (target.id === "btnGearMenu") { openPopover("#btnGearMenu", "#gearPopover"); return; }
    if (target.id === "btnPresetMenu") { openPopover("#btnPresetMenu", "#presetPopover"); return; }
    if (target.id === "btnToggleBackPaddles") {
      showExtraButtons = !showExtraButtons;
      target.setAttribute("aria-expanded", String(showExtraButtons));
      renderPadStage(true);
      return;
    }
    if (target.dataset.previewEcosystem && ecosystemNames[target.dataset.previewEcosystem]) {
      previewEcosystem = target.dataset.previewEcosystem;
      previewOverride = true;
      renderStamp = "";
      renderDeviceMenu();
      renderPadStage(true);
      renderHudBar();
      return;
    }
    if (target.dataset.bayx) {
      previewBayx = target.dataset.bayx === "bayx";
      localStorage.setItem("petit-planet-switch-labels", previewBayx ? "bayx" : "abxy");
      renderDeviceMenu();
      renderPadStage(true);
      renderHudBar();
      return;
    }
    if (target.dataset.device) { await selectDevice(target.dataset.device); return; }
    if (target.dataset.layer && ["base", "rb", "menu"].includes(target.dataset.layer)) {
      if (target.dataset.layer === "rb") { setScreen("hud"); return; }
      mappingLayer = target.dataset.layer as LayerId;
      root.querySelectorAll<HTMLElement>("#layerGroup [data-layer]").forEach(button => button.classList.toggle("active", button.dataset.layer === mappingLayer));
      renderStamp = "";
      renderPadStage(true);
      renderDrawer();
      return;
    }
    if (target.dataset.id === "ls" || target.dataset.id === "rs") { setScreen("view"); return; }
    if (target.dataset.id && buttonIds.includes(target.dataset.id as ButtonId)) { openDrawer(target.dataset.id as ButtonId); return; }
    if (target.dataset.preset) { await applyPreset(target.dataset.preset); closePopovers(); return; }
    if (target.dataset.actionKey !== undefined && editingButton) { await saveAction(editingButton, target.dataset.actionKey, actionFor(mappingLayer, editingButton).mode); return; }
    if (target.dataset.trig && editingButton) { await saveAction(editingButton, actionFor(mappingLayer, editingButton).key, target.dataset.trig); return; }
    if (target.dataset.action === "mapping-toggle") { await setMappingEnabled(!state.settings.mappingEnabled); return; }
    if (target.dataset.action === "sound-toggle") { await saveSettings({ soundEnabled: !state.settings.soundEnabled }, "soundEnabled"); return; }
    if (target.dataset.action === "ble-scan") { await runBridge("扫描蓝牙", () => Controller.startBLEScan()); return; }
    if (target.dataset.action === "ble-stop") { await runBridge("停止扫描", () => Controller.stopBLEScan()); return; }
    if (target.dataset.action === "ble-disconnect") { await runBridge("断开蓝牙", () => Controller.disconnectBLE()); return; }
    if (target.dataset.bleAddress) { await runBridge("连接 Switch 2 Pro", () => Controller.connectBLE(target.dataset.bleAddress!)); return; }
    if (target.id === "btnTopHud" || target.id === "swHudOn") { await saveSettings({ overlayEnabled: !state.overlayEnabled }, "overlayEnabled"); return; }
    if(target.id==="quickMenuEnabled"){const quickMenu={...state.settings.quickMenu,enabled:!state.settings.quickMenu.enabled};await saveSettings({quickMenu},"quickMenu");return;}
    if(target.dataset.quickStyle){const quickMenu={...state.settings.quickMenu,style:target.dataset.quickStyle as "radial"|"pad"};await saveSettings({quickMenu},"quickMenu");return;}
    if(target.id==="btnCalibrateHome"){await runBridge("校准返回我家位置",()=>Controller.startHomeCalibration());return;}
    if(target.id==="btnClearHome"){const ok=await runBridge("清除返回我家校准",()=>Controller.clearHomeCalibration());if(ok)await refreshSnapshot();return;}
    if(target.id==="btnPreviewStyle"){const preview=get<HTMLElement>("#quickPreviewMini");if(preview){preview.hidden=!preview.hidden;renderQuickStylePreview();}return;}
    if (target.id === "btnRunState") {
      const ok = await runBridge("切换暂停状态", () => Controller.togglePaused());
      if (ok) await refreshSnapshot();
      return;
    }
    if (target.id === "btnToggleTheme") {
      theme = theme === "dark" ? "light" : "dark";
      document.documentElement.dataset.theme = theme;
      localStorage.setItem("petit-planet-theme", theme);
      updateRuntimeStatus();
      renderPadStage(true);
      renderHudBar();
      return;
    }
    if (target.id === "btnToggleAutoGame") { await saveSettings({ globalTest: !state.settings.globalTest }, "globalTest"); return; }
    if (target.id === "btnOpenBleModal") { closePopovers(); await openBleModal(); return; }
    if (target.id === "btnBleConnect") {
      const candidate = state.bleDevices.find(device => device.name.toLowerCase().includes("switch 2")) ?? state.bleDevices[0];
      if (candidate) await runBridge("连接 Switch 2 Pro", () => Controller.connectBLE(candidate.address));
      else notify("当前没有可连接的扫描结果。");
      return;
    }
    if (target.id === "btnRecordKey") { startRecording(); return; }
    if (target.id === "btnCloseDrawer" || target.id === "drawerScrim") { closeDrawer(); return; }
    if (target.id === "btnResetKey" && editingButton) {
      const preset = Object.entries(catalog.presets).find(([, value]) => value.name === state.settings.profile)?.[0] ?? "standard";
      const fallback = bindingFor({ layers: presetLayers(preset) }, mappingLayer, editingButton);
      await saveAction(editingButton, fallback.key, fallback.mode);
      return;
    }
    if (target.id === "btnExportCfg") { closePopovers(); await exportSettings(); return; }
    if (target.id === "btnImportCfg") { closePopovers(); get<HTMLInputElement>("#fileImportInput")?.click(); return; }
    if (target.id === "btnResetAll") {
      closePopovers();
      const ok = await runBridge("恢复默认设置", () => Controller.resetDefaults());
      if (ok) await refreshSnapshot();
      return;
    }
    if (target.dataset.hmode) {
      await saveSettings({ overlayCompact: target.dataset.hmode === "compact" }, "overlayCompact");
      return;
    }
    if (target.dataset.pos) {
      const positionMap: Record<string, string> = { "pos-tl": "top-left", "pos-tr": "top-right", "pos-bl": "bottom-left", "pos-bc": "bottom-center", "pos-br": "bottom-right" };
      const position = positionMap[target.dataset.pos];
      if (position) await saveSettings({ overlayPosition: position }, "overlayPosition");
      return;
    }
    if (target.id === "swInvertY") { await saveSettings({ invertY: !state.settings.invertY }, "invertY"); return; }
    if (target.id === "swRumble") { await saveSettings({ vibration: !state.settings.vibration }, "vibration"); return; }
    if (target.id === "btnHudHotkey") {
      recordingOverlayHotkey = true;
      target.textContent = "按键…";
      return;
    }
    if (target.id === "btnHoldRbPreview") {
      previewRb = !previewRb;
      target.classList.toggle("holding", previewRb);
      target.setAttribute("aria-pressed", String(previewRb));
      renderHudBar();
      return;
    }
    if (target.dataset.action === "refresh") await refreshSnapshot();
  });

  root.addEventListener("input", event => {
    const input = event.target as HTMLInputElement;
    if (input.type === "range") void changeRange(input, false);
  });
  root.addEventListener("change", async event => {
    const input = event.target as HTMLInputElement;
    if(input.matches("[data-quick-slot]")){const sectors=state.settings.quickMenu.sectors.map(sector=>({...sector}));const index=Number(input.dataset.quickSlot);const action=quickMenuCatalog.actions.find(item=>item.id===input.value);if(action&&sectors[index]){sectors[index]={...sectors[index]!,id:action.id,kind:action.kind,key:action.key??"",...(action.id==="home"?state.settings.quickMenu.home:{rx:0,ry:0,calibrated:false})};const quickMenu={...state.settings.quickMenu,sectors};await saveSettings({quickMenu},"quickMenu");}return;}
    if (input.type === "range") { await changeRange(input, true); return; }
    if (input.id === "fileImportInput") { await importSettingsFile(input); return; }
  });

  root.addEventListener("mouseover", event => {
    const element = (event.target as Element).closest<HTMLElement | SVGElement>("[data-id]");
    const id = element?.dataset.id as PinId | undefined;
    if (!id || ![...buttonIds, "ls", "rs"].includes(id as PinId) || hoveredButton === id) return;
    hoveredButton = id;
    root.querySelectorAll<HTMLElement | SVGElement>(".pin-item[data-id], .pad-spot[data-id]").forEach(pin => pin.classList.toggle("hovered", pin.dataset.id === id));
  });
  root.addEventListener("mouseout", event => {
    const current = (event.target as Element).closest<HTMLElement | SVGElement>("[data-id]");
    const next = (event.relatedTarget as Element | null)?.closest<HTMLElement | SVGElement>("[data-id]");
    if (!current || current.dataset.id === next?.dataset.id) return;
    hoveredButton = null;
    root.querySelectorAll<HTMLElement | SVGElement>(".pin-item[data-id], .pad-spot[data-id]").forEach(pin => pin.classList.remove("hovered"));
  });

  window.addEventListener("keydown", async event => {
    if (recordingOverlayHotkey) {
      event.preventDefault();
      recordingOverlayHotkey = false;
      const key = event.key.toUpperCase();
      if (!["F7", "F8", "F9"].includes(key)) { notify("HUD 快捷键仅支持 F7、F8 或 F9。"); updateSettingsControls(); return; }
      await saveSettings({ toggleOverlayKey: key }, "toggleOverlayKey");
      const hotkey = get<HTMLElement>("#btnHudHotkey");
      if (hotkey) hotkey.textContent = key;
      return;
    }
    if (recording && editingButton) {
      event.preventDefault();
      if (event.key === "Escape") { recording = false; renderDrawer(); return; }
      const key = canonicalKey(event);
      await saveAction(editingButton, key, actionFor(mappingLayer, editingButton).mode);
      return;
    }
    if (event.key === "Escape") {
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
    if (!(event.target as HTMLElement).closest(".popover,#btnDeviceMenu,#btnGearMenu,#btnPresetMenu")) closePopovers();
    if ((event.target as HTMLElement).id === "bleModalBackdrop") get<HTMLElement>("#bleModalBackdrop")?.classList.remove("open");
  });
}

function initializeVisuals() {
  root.classList.add("v3-root");
  mountPrototype();
  document.documentElement.dataset.theme = theme;
  if (!isHudRoute) {
    const input = get<HTMLInputElement>("#fileImportInput");
    input?.setAttribute("accept", ".json,application/json");
    const scanner = get<HTMLElement>("#devicePopover");
    scanner?.querySelectorAll("[data-dev]").forEach(node => node.remove());
    get<HTMLElement>("#hudOverlayBar")?.classList.add("pos-br");
  }
  bindEvents();
  renderDeviceMenu();
  updateRuntimeLocks();
  updateRuntimeStatus();
  updateSettingsControls();
  renderPadStage(true);
  renderRanges();
  renderHudBar();
  renderBle();
  renderDrawer();
}

initializeVisuals();
if (import.meta.env.DEV) {
  Object.assign(window, {
    __controllerViewTest: {
      applySnapshot(snapshot: Snapshot) { runtimeConnected = true; syncSnapshot(snapshot); },
      openMapping(button: ButtonId) { openDrawer(button); },
    },
  });
}
window.addEventListener("storage", event => {
  if (event.key === "petit-planet-switch-labels") previewBayx = event.newValue !== "abxy";
  else if (event.key === "petit-planet-theme") theme = event.newValue === "light" ? "light" : "dark";
  else return;
  document.documentElement.dataset.theme = theme;
  renderStamp = "";
  renderPadStage(true);
  renderHudBar();
});

if (isMyGo()) {
  events.snapshotChanged.on(snapshot => { runtimeConnected = true; syncSnapshot(snapshot); });
  void Controller.snapshot().then(snapshot => {
    runtimeConnected = true;
    mappingLayer = snapshot.activeLayer === "rb" || snapshot.activeLayer === "menu" ? snapshot.activeLayer : "base";
    syncSnapshot(snapshot);
  }).catch(() => {
    runtimeConnected = false;
    updateRuntimeLocks();
    updateRuntimeStatus();
    renderDeviceMenu();
    renderPadStage(true);
    renderHudBar();
    renderBle();
  });
} else {
  runtimeConnected = false;
  updateRuntimeLocks();
  updateRuntimeStatus();
  renderDeviceMenu();
  renderPadStage(true);
  renderHudBar();
  renderBle();
}
