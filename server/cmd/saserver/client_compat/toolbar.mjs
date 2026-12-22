// 右上角工具栏（辅助 / 便捷传送 / 积分商城 / 仓库 / 职业技能树）挂载与显隐测试。
// 从 served main.js 切出 topMallBtn..mountTopButtons 一段，在假 DOM 上执行，
// 确认按钮插进 .sa-assist-bar、顺序与显隐正确；配合 Go 测试确认 compat patch 已生效。
import assert from "node:assert/strict";
import { readFileSync } from "node:fs";

const main = readFileSync(0, "utf8");
const from = "let topMallBtn", to = "let frames = 0";
const start = main.indexOf(from), end = main.indexOf(to, start + from.length);
assert.ok(start >= 0 && end > start, `main.js 缺少工具栏代码段（${from}..${to}）`);
const code = main.slice(start, end);
assert.match(code, /function mountTopButtons\(/, "缺少 mountTopButtons");
assert.match(code, /function syncTopButtons\(/, "缺少 syncTopButtons");

class FakeEl {
  constructor(tag) { this.tagName = tag; this.children = []; this.parent = null; this.hidden = false; this.className = ""; this.textContent = ""; this.title = ""; this.listeners = {}; }
  appendChild(el) { el.parent = this; this.children.push(el); return el; }
  insertAdjacentElement(pos, el) {
    assert.equal(pos, "afterend");
    const p = this.parent, i = p.children.indexOf(this);
    assert.ok(i >= 0, "insertAdjacentElement 的参照按钮不在栏里");
    el.parent = p; p.children.splice(i + 1, 0, el); return el;
  }
  addEventListener(type, fn) { (this.listeners[type] ??= []).push(fn); }
  querySelector(sel) {
    if (sel === ".sa-assist-bar") return this.children.find((c) => c.className.split(/\s+/).includes("sa-assist-bar")) ?? null;
    if (sel === "button.sa-assist-launch") return this.children.find((c) => c.tagName === "button" && c.className.split(/\s+/).includes("sa-assist-launch")) ?? null;
    return null;
  }
}

const bar = new FakeEl("div"); bar.className = "sa-assist-bar";
const launch = new FakeEl("button"); launch.className = "sa-assist-launch"; launch.textContent = "辅助"; bar.appendChild(launch);
bar.appendChild(new FakeEl("output"));
bar.appendChild(new FakeEl("button"));
bar.appendChild(new FakeEl("button"));
const profession = new FakeEl("button"); profession.className = "sa-assist-launch sa-prof-btn"; profession.textContent = "职业技能树"; bar.appendChild(profession);

class FieldScreen {}
const env = {
  canvas: { parentElement: { querySelector: (sel) => sel === ".sa-assist-bar" ? bar : null } },
  document: { createElement: (tag) => new FakeEl(tag) },
  field: { self: { x: 1, y: 2 } }, selfStatus: {}, screen: new FieldScreen(), battle: null,
  FieldScreen, app: { net: { send() {} } },
};
new Function("env", `with (env) { ${code}\nenv.mount = mountTopButtons; env.sync = syncTopButtons; env.visible = topButtonsVisible; }`)(env);

env.mount();
env.mount(); // 重复调用不应重复插按钮
const labels = bar.children.map((c) => c.textContent).filter(Boolean);
for (const want of ["辅助", "便捷传送", "积分商城", "仓库", "职业技能树"]) assert.ok(labels.includes(want), `缺少按钮：${want}（实际 ${labels.join("|")}）`);
assert.equal(labels.filter((x) => x === "便捷传送").length, 1, "便捷传送被重复插入");
assert.ok(bar.children.indexOf(launch) + 1 === bar.children.findIndex((c) => c.textContent === "便捷传送"), "便捷传送应在辅助后面");
const added = ["便捷传送", "积分商城", "仓库"].map((x) => bar.children.find((c) => c.textContent === x));
assert.ok(added.every((b) => b.hidden), "进入游戏前按钮应隐藏");

env.sync();
assert.ok(added.every((b) => !b.hidden), "野外有角色时右上角工具栏应显示");
env.battle = { quick: false };
env.sync();
assert.ok(added.every((b) => b.hidden), "战斗时工具栏应隐藏");
env.battle = null; env.screen = {};
env.sync();
assert.ok(added.every((b) => b.hidden), "离开野外画面时工具栏应隐藏");
env.screen = new FieldScreen();
env.sync();
assert.ok(added.every((b) => !b.hidden), "回到野外画面时工具栏应重新显示");
console.log("toolbar ok: " + labels.join(" | "));
