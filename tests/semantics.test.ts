import { expect, test } from "bun:test";
import { catalog, actionLabel, bindingFor, bindingLabel, controlValues, presetLayers } from "../src/semantics";

test("controller bindings and labels come from the shared catalog", () => {
  const settings = { layers: catalog.layers } as Parameters<typeof bindingFor>[0];
  for (const [layer, actions] of Object.entries(catalog.layers)) {
    for (const [button, action] of Object.entries(actions)) {
      expect(bindingFor(settings, layer, button)).toEqual(action);
      expect(bindingLabel(action, layer, button).length).toBeGreaterThan(0);
    }
  }
  for (const [button, key, label] of [["east", "ESC", "返回"], ["rb", "Q", "表情/更多"], ["l3", "LCTRL", "慢走"], ["r3", "toggle_alt_cursor", "光标"], ["lb", "TAB", "工具环"], ["south", "SPACE", "翻越"], ["dpadDown", "Z", "餐食"], ["start", "ESC", "手机"]]) {
    const action = bindingFor(settings, "base", button);
    expect(action.key).toBe(key);
    expect(bindingLabel(action, "base", button)).toBe(label);
  }
  expect(bindingLabel(bindingFor(settings, "menu", "south"), "menu", "south")).toBe("点击");
  expect(bindingFor(settings, "base", "ls").key).toBe("WASD");
  expect(bindingLabel(bindingFor(settings, "rb", "dpadLeft"), "rb", "dpadLeft")).toBe("指南");
});

test("all three presets swap face bindings and labels together", () => {
  expect(Object.keys(catalog.presets).sort()).toEqual(["nintendo", "playstation", "standard"]);
  expect(presetLayers("standard").base?.south?.key).toBe("SPACE");
  expect(presetLayers("nintendo").base?.south?.key).toBe("ESC");
  expect(presetLayers("nintendo").base?.east?.key).toBe("SPACE");
  expect(presetLayers("playstation").base?.south?.key).toBe("SPACE");
  expect(catalog.buttons).toHaveLength(18);
  for (const preset of Object.keys(catalog.presets)) {
    const settings = { layers: presetLayers(preset) };
    for (const layer of Object.keys(catalog.layers)) {
      for (const button of catalog.buttons) {
        const action = bindingFor(settings, layer, button);
        const label = bindingLabel(action, layer, button);
        if (action.key) expect(label).not.toBe(action.key);
        else expect(label).toBe("未设置");
      }
    }
  }
});

test("game-style camera and cursor levels preserve their exact scale", () => {
  expect(catalog.cameraSpeeds).toEqual([1200, 1800, 2400, 3000, 3800, 4800, 6000, 7400, 9000, 11000]);
  expect(catalog.cursorSpeeds).toEqual([600, 950, 1300, 1650, 2000, 2500, 3100, 3800, 4600, 5500]);
  expect(Object.keys(catalog.cameraModes).sort()).toEqual(["classic", "linear", "precise"]);
  for (const id of Object.keys(catalog.cameraModes) as Array<keyof typeof catalog.cameraModes>) {
    expect(controlValues({ cameraMode: id, cameraLevel: 5, cursorLevel: 5 })).toEqual({ cameraSensitivity: 3800, cursorSpeed: 2000, responseCurve: catalog.cameraModes[id].curve });
  }
  expect(actionLabel("hold_alt_cursor")).toBe("按住光标");
});
