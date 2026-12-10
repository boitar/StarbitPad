import { expect, test } from "bun:test";
import { catalog, actionLabel, bindingFor, bindingLabel, controlValues, defaultSettings, presetLayers } from "../src/semantics";

test("all presets, layers, and 18 controls share exact actions and semantic labels", () => {
	const expected: Record<string, Record<string, { key: string; mode: string }>> = {
		base: {
			lt: { key: "MOUSE_RIGHT", mode: "hold" }, rt: { key: "MOUSE_LEFT", mode: "hold" },
			lb: { key: "TAB", mode: "hold" }, rb: { key: "Q", mode: "tap" },
			south: { key: "SPACE", mode: "hold" }, east: { key: "ESC", mode: "tap" },
			west: { key: "F", mode: "hold" }, north: { key: "E", mode: "tap" },
			ls: { key: "WASD", mode: "hold" }, rs: { key: "MOUSE_MOVE", mode: "hold" },
			l3: { key: "LCTRL", mode: "tap" }, r3: { key: "toggle_alt_cursor", mode: "tap" },
			dpadUp: { key: "M", mode: "hold" }, dpadDown: { key: "Z", mode: "hold" },
			dpadLeft: { key: "WHEEL_UP", mode: "tap" }, dpadRight: { key: "WHEEL_DOWN", mode: "tap" },
			back: { key: "J", mode: "short" }, start: { key: "ESC", mode: "tap" },
		},
		rb: {
			south: { key: "N", mode: "hold" }, east: { key: "K", mode: "hold" },
			west: { key: "T", mode: "hold" }, north: { key: "R", mode: "hold" },
			lb: { key: "C", mode: "hold" }, dpadUp: { key: "L", mode: "hold" },
			dpadDown: { key: "X", mode: "hold" }, dpadLeft: { key: "G", mode: "hold" },
			dpadRight: { key: "F3", mode: "hold" }, start: { key: "P", mode: "tap" },
			back: { key: "Y", mode: "tap" }, r3: { key: "toggle_alt_cursor", mode: "tap" },
		},
		menu: {
			dpadUp: { key: "W", mode: "hold" }, dpadDown: { key: "S", mode: "hold" },
			dpadLeft: { key: "A", mode: "hold" }, dpadRight: { key: "D", mode: "hold" },
			south: { key: "MOUSE_LEFT", mode: "hold" }, east: { key: "ESC", mode: "tap" },
			rt: { key: "MOUSE_LEFT", mode: "hold" }, r3: { key: "toggle_alt_cursor", mode: "tap" },
		},
	};
	expect(Object.keys(catalog.presets).sort()).toEqual(["nintendo", "playstation", "standard"]);
	expect(catalog.buttons).toHaveLength(18);
	for (const preset of Object.keys(catalog.presets)) {
		const layers = presetLayers(preset);
		if (preset === "nintendo") {
			for (const actions of Object.values(layers)) {
				for (const [first, second] of [["south", "east"], ["west", "north"]] as const) {
					const firstAction = actions[first];
					const secondAction = actions[second];
					if (secondAction) actions[first] = secondAction; else delete actions[first];
					if (firstAction) actions[second] = firstAction; else delete actions[second];
				}
			}
		}
		const settings = { layers };
		for (const layer of Object.keys(catalog.layers)) {
			for (const button of catalog.buttons) {
				const action = bindingFor(settings, layer, button);
				const want = button === "ls" ? { key: "WASD", mode: "hold" }
					: button === "rs" ? { key: "MOUSE_MOVE", mode: "hold" }
						: expected[layer]?.[button] ?? { key: "", mode: "hold" };
				expect({ key: action.key, mode: action.mode }).toEqual(want);
				let label = (catalog.buttonLabels as Record<string, Record<string, string>>)[button]?.[action.key]
					?? (catalog.layerLabels as Record<string, Record<string, string>>)[layer]?.[action.key]
					?? (catalog.semantics as Record<string, string>)[action.key]
					?? (action.key || "未设置");
				if (action.key) label += (catalog.buttonSuffixes as Record<string, Record<string, string>>)[layer]?.[button] ?? "";
				expect(bindingLabel(action, layer, button)).toBe(label);
				expect(label === action.key && action.key !== "").toBe(false);
			}
		}
	}
	expect(bindingLabel(bindingFor({ layers: presetLayers("standard") }, "base", "backLong"), "base", "backLong")).toBe("切追踪");
	expect(bindingLabel(bindingFor({ layers: presetLayers("standard") }, "menu", "south"), "menu", "south")).toBe("点击");
	expect(bindingLabel(bindingFor({ layers: presetLayers("standard") }, "rb", "dpadLeft"), "rb", "dpadLeft")).toBe("生活指南");
});

test("required action semantics and Nintendo labels stay coupled to their keys", () => {
	const settings = { layers: presetLayers("standard") };
	for (const [button, key, label] of [
		["lt", "MOUSE_RIGHT", "冲刺"], ["rt", "MOUSE_LEFT", "使用"], ["lb", "TAB", "工具"],
		["rb", "Q", "表情/菜单"], ["south", "SPACE", "跳跃"], ["east", "ESC", "返回"],
		["l3", "LCTRL", "慢走"], ["r3", "toggle_alt_cursor", "光标"], ["dpadDown", "Z", "食物"],
	] as const) {
		const action = bindingFor(settings, "base", button);
		expect(action.key).toBe(key);
		expect(bindingLabel(action, "base", button)).toBe(label);
	}
	for (const [key, label] of [["LCTRL", "慢走"], ["R", "收起工具"], ["G", "生活指南"], ["O", "时装特效"], ["hold_alt_cursor", "按住光标"]]) {
		expect(actionLabel(key)).toBe(label);
	}
	const nintendo = { layers: presetLayers("nintendo") };
	expect(bindingFor(nintendo, "base", "south").key).toBe("ESC");
	expect(bindingLabel(bindingFor(nintendo, "base", "south"), "base", "south")).toBe("返回");
	expect(bindingFor(nintendo, "base", "east").key).toBe("SPACE");
	expect(bindingLabel(bindingFor(nintendo, "base", "east"), "base", "east")).toBe("跳跃");
});

test("game-style camera and cursor levels preserve their exact scale", () => {
  expect(catalog.cameraSpeeds).toEqual([1200, 1800, 2400, 3000, 3800, 4800, 6000, 7400, 9000, 11000]);
  expect(catalog.cursorSpeeds).toEqual([600, 950, 1300, 1650, 2000, 2500, 3100, 3800, 4600, 5500]);
  expect(Object.keys(catalog.cameraModes).sort()).toEqual(["classic", "linear", "precise"]);
  for (const id of Object.keys(catalog.cameraModes) as Array<keyof typeof catalog.cameraModes>) {
    expect(controlValues({ cameraMode: id, cameraLevel: 5, cursorLevel: 5 })).toEqual({ cameraSensitivity: 3800, cursorSpeed: 2000, responseCurve: catalog.cameraModes[id].curve });
  }
  expect(actionLabel("hold_alt_cursor")).toBe("按住光标");
  expect(defaultSettings.schemaVersion).toBe(9);
  expect(defaultSettings.quickMenu.style).toBe("direct");
  expect(defaultSettings.quickMenu.opacity).toBe(0.76);
});
