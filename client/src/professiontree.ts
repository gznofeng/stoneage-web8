// 职业技能树：右上角按钮（与「辅助」按钮并排）+ 技能书面板（DOM 覆盖层）。
// 数据来自服务端 ProfessionTree 消息（ProfessionTreeReq 请求，ProfessionLearn 加点）。
// 只做 DOM 与类型导入，不 import 其他运行时模块（避免共享模块版本不一致造成双实例）。

import type { S2CProfessionTree, S2CProfessionTreeSkill } from "./proto.gen.ts";

export interface ProfessionTreeHost {
  send(msg: { t: string } & Record<string, unknown>): void;
  visible(): boolean;   // 现在是否在游戏里（有角色、在野外画面），决定按钮显不显示
}

const TIER_LABEL = ["基础技能", "进阶技能", "高级技能", "终极技能"];

function tierTitle(tier: number): string {
  const name = TIER_LABEL[Math.min(tier, TIER_LABEL.length - 1)];
  return `第 ${tier + 1} 层 · ${name}`;
}

export class ProfessionTree {
  private host: ProfessionTreeHost;
  private button: HTMLButtonElement | null = null;
  private panel: HTMLDivElement | null = null;
  private title: HTMLSpanElement | null = null;
  private summary: HTMLDivElement | null = null;
  private body: HTMLDivElement | null = null;
  private toastEl: HTMLDivElement | null = null;
  private toastTimer = 0;
  private data: S2CProfessionTree | null = null;
  private open = false;
  private wantOpen = false;
  private busy = 0;
  private shown: boolean | null = null;
  private mounted = false;

  constructor(host: ProfessionTreeHost) { this.host = host; }

  mount(stage: HTMLElement) {
    if (this.mounted) return;
    this.mounted = true;
    injectStyle();
    const btn = document.createElement("button");
    btn.type = "button";
    btn.className = "sa-prof-btn";
    btn.textContent = "职业技能树";
    btn.title = "职业技能树：查看职业技能与熟练度，用职业技能点加点";
    btn.hidden = true;
    btn.addEventListener("click", () => this.toggle());
    // 有「辅助」按钮栏就并排放进去（跟着它同一套样式与布局），没有就自己在右上角放一个按钮。
    const bar = stage.querySelector(".sa-assist-bar");
    if (bar) {
      btn.classList.add("sa-assist-launch");
      bar.appendChild(btn);
    } else {
      const holder = document.createElement("div");
      holder.className = "sa-prof-standalone";
      holder.appendChild(btn);
      stage.appendChild(holder);
    }
    this.button = btn;
    const panel = document.createElement("div");
    panel.className = "sa-prof-panel";
    panel.hidden = true;
    panel.setAttribute("role", "dialog");
    panel.setAttribute("aria-label", "职业技能树");
    const head = document.createElement("div");
    head.className = "sa-prof-head";
    const title = document.createElement("strong");
    title.className = "sa-prof-title";
    title.textContent = "职业技能树";
    const close = document.createElement("button");
    close.type = "button";
    close.className = "sa-prof-close";
    close.textContent = "✕";
    close.title = "关闭";
    close.addEventListener("click", () => this.close());
    head.appendChild(title);
    head.appendChild(close);
    panel.appendChild(head);
    const summary = document.createElement("div");
    summary.className = "sa-prof-summary";
    panel.appendChild(summary);
    const body = document.createElement("div");
    body.className = "sa-prof-body";
    panel.appendChild(body);
    panel.addEventListener("wheel", (event) => event.stopPropagation(), { passive: true });
    stage.appendChild(panel);
    this.panel = panel; this.title = title; this.summary = summary; this.body = body;
    const toast = document.createElement("div");
    toast.className = "sa-prof-toast";
    toast.hidden = true;
    stage.appendChild(toast);
    this.toastEl = toast;
  }

  /** 每帧由 main.ts 调用：按当前画面显示/隐藏按钮；离开游戏画面就收起面板。 */
  frame() {
    if (!this.mounted) return;
    const show = this.host.visible();
    if (show !== this.shown) {
      this.shown = show;
      if (this.button) this.button.hidden = !show;
      if (!show) this.close();
    }
  }

  /** 收到服务端的 ProfessionTree 消息：没有职业就提示未就职，否则刷新面板（并打开）。 */
  set(m: S2CProfessionTree) {
    this.busy = 0;
    if (!m.profession) {
      this.close();
      this.toast(m.message || "你尚未就职，无法查看职业技能树。");
      return;
    }
    this.data = m;
    if (this.wantOpen) { this.wantOpen = false; this.open = true; }
    this.render();
    if (m.message) this.toast(m.message);
  }

  close() {
    this.open = false;
    this.wantOpen = false;
    if (this.panel) this.panel.hidden = true;
  }

  toggle() {
    if (this.open || this.wantOpen) { this.close(); return; }
    this.open = true;
    this.wantOpen = true;
    this.data = null;
    this.render();
    this.host.send({ t: "ProfessionTreeReq" });
  }

  private learn(id: number) {
    if (this.busy) return;
    this.busy = id;
    this.render();
    this.host.send({ t: "ProfessionLearn", skill: id });
  }

  private render() {
    if (!this.panel || !this.summary || !this.body) return;
    this.panel.hidden = !this.open;
    this.summary.textContent = "";
    this.body.textContent = "";
    const data = this.data;
    if (!data) {
      const loading = document.createElement("div");
      loading.className = "sa-prof-loading";
      loading.textContent = "读取职业技能……";
      this.body.appendChild(loading);
      return;
    }
    if (this.title) this.title.textContent = `职业技能树 · ${data.professionName}`;
    const line = document.createElement("span");
    line.className = "sa-prof-stat";
    line.textContent = `职业：${data.professionName}`;
    this.summary.appendChild(line);
    this.summary.appendChild(stat(`职业等级：${data.level} 级`));
    this.summary.appendChild(stat(`职业技能点：${data.points}`));
    this.summary.appendChild(stat(`总职业熟练度：${data.total}`));
    this.summary.appendChild(stat(`已学技能：${data.learned}/${data.maxSkills}`));
    const remain = data.nextNeed - data.total;
    const need = document.createElement("div");
    need.className = "sa-prof-need";
    need.textContent = remain > 0
      ? `距下一级职业等级还需 ${remain} 熟练度（${data.total} / ${data.nextNeed}）`
      : `总熟练度已满足升到 ${data.level + 1} 级的条件（下次熟练度到整百时升级）`;
    this.summary.appendChild(need);
    const skills = data.skills ?? [];
    if (!skills.length) {
      const empty = document.createElement("div");
      empty.className = "sa-prof-loading";
      empty.textContent = "这个职业还没有技能数据。";
      this.body.appendChild(empty);
      return;
    }
    let tier = -1;
    for (const skill of skills) {
      if (skill.tier !== tier) {
        tier = skill.tier;
        const head = document.createElement("div");
        head.className = "sa-prof-tier";
        head.textContent = tierTitle(tier);
        this.body.appendChild(head);
      }
      this.body.appendChild(this.skillRow(skill));
    }
  }

  private skillRow(skill: S2CProfessionTreeSkill): HTMLDivElement {
    const row = document.createElement("div");
    row.className = "sa-prof-row" + (skill.learned ? " learned" : "");
    row.dataset.skill = String(skill.id);
    const top = document.createElement("div");
    top.className = "sa-prof-row-top";
    const name = document.createElement("span");
    name.className = "sa-prof-name";
    name.textContent = skill.name;
    top.appendChild(name);
    if (skill.learned) {
      const lv = document.createElement("span");
      lv.className = "sa-prof-lv";
      lv.textContent = `Lv.${skill.level}`;
      top.appendChild(lv);
      const prof = document.createElement("span");
      prof.className = "sa-prof-prof";
      prof.textContent = `熟练度 ${skill.proficiency}`;
      top.appendChild(prof);
      const done = document.createElement("span");
      done.className = "sa-prof-done";
      done.textContent = "已学会";
      top.appendChild(done);
    } else {
      const state = document.createElement("span");
      state.className = "sa-prof-prof";
      state.textContent = "未学习";
      top.appendChild(state);
      const button = document.createElement("button");
      button.type = "button";
      button.className = "sa-prof-learn";
      if (skill.canLearn && !this.busy) {
        button.textContent = `学习（1 点 · ${skill.price} 石币）`;
        button.disabled = false;
        button.addEventListener("click", () => this.learn(skill.id));
      } else {
        button.textContent = this.busy === skill.id ? "学习中…" : "不能学习";
        button.disabled = true;
      }
      top.appendChild(button);
    }
    row.appendChild(top);
    if (skill.desc) {
      const desc = document.createElement("div");
      desc.className = "sa-prof-desc";
      desc.textContent = skill.desc;
      row.appendChild(desc);
    }
    const pre = document.createElement("div");
    pre.className = "sa-prof-pre";
    pre.textContent = skill.prereq || "独立技能（无前置）";
    row.appendChild(pre);
    if (!skill.learned && !skill.canLearn && skill.reason) {
      const reason = document.createElement("div");
      reason.className = "sa-prof-reason";
      reason.textContent = skill.reason;
      row.appendChild(reason);
    }
    return row;
  }

  private toast(text: string) {
    if (!this.toastEl) return;
    this.toastEl.textContent = text;
    this.toastEl.hidden = false;
    window.clearTimeout(this.toastTimer);
    this.toastTimer = window.setTimeout(() => { if (this.toastEl) this.toastEl.hidden = true; }, 3000);
  }
}

function stat(text: string): HTMLSpanElement {
  const el = document.createElement("span");
  el.className = "sa-prof-stat";
  el.textContent = text;
  return el;
}

let styleAdded = false;
function injectStyle() {
  if (styleAdded) return;
  styleAdded = true;
  const style = document.createElement("style");
  style.id = "sa-prof-style";
  style.textContent = `
.sa-prof-standalone { position: absolute; top: 0.7%; right: 20%; z-index: 3; }
.sa-prof-btn { cursor: pointer; font: 13px/1.4 system-ui, sans-serif; }
.sa-prof-panel { position: absolute; top: calc(1% + 37px); right: 1.5%; z-index: 4; box-sizing: border-box;
  width: min(520px, 64%); max-height: 76%; overflow: auto; padding: 8px 10px 10px;
  background: #261d18; color: #fff0cd; border: 1px solid #97734d; border-radius: 5px;
  box-shadow: 0 3px 12px #0008; font: 13px/1.45 system-ui, sans-serif; }
.sa-prof-head { display: flex; justify-content: space-between; align-items: center; margin-bottom: 6px; }
.sa-prof-title { font-size: 15px; }
.sa-prof-close { background: #684524; color: #fff0cd; border: 1px solid #97734d; border-radius: 4px; cursor: pointer; padding: 0 6px; }
.sa-prof-summary { display: flex; flex-wrap: wrap; gap: 4px 12px; margin-bottom: 6px; color: #d1bc91; }
.sa-prof-stat { white-space: nowrap; }
.sa-prof-need { width: 100%; color: #ffce93; }
.sa-prof-tier { margin: 8px 0 2px; padding-bottom: 2px; border-bottom: 1px solid #97734d55; color: #ffd84a; font-weight: 600; }
.sa-prof-row { padding: 5px 0 6px; border-bottom: 1px dashed #97734d33; }
.sa-prof-row.learned .sa-prof-name { color: #a0f43a; }
.sa-prof-row-top { display: flex; align-items: center; gap: 8px; flex-wrap: wrap; }
.sa-prof-name { font-weight: 600; }
.sa-prof-lv { color: #ffd84a; }
.sa-prof-prof { color: #d1bc91; }
.sa-prof-done { color: #a0f43a; font-size: 12px; }
.sa-prof-learn { margin-left: auto; background: #684524; color: #fff0cd; border: 1px solid #97734d; border-radius: 4px; cursor: pointer; padding: 1px 8px; font: inherit; }
.sa-prof-learn:disabled { opacity: .55; cursor: default; }
.sa-prof-desc { color: #d1bc91; font-size: 12px; margin-top: 2px; white-space: pre-line; }
.sa-prof-pre { color: #9fd0ff; font-size: 12px; margin-top: 1px; }
.sa-prof-reason { color: #ff9e7a; font-size: 12px; }
.sa-prof-loading { color: #d1bc91; padding: 16px 0; }
.sa-prof-toast { position: absolute; left: 50%; top: 14%; transform: translateX(-50%); z-index: 6;
  pointer-events: none; background: #261d18ee; color: #fff0cd; border: 1px solid #97734d;
  border-radius: 5px; padding: 6px 14px; font: 14px/1.4 system-ui, sans-serif; box-shadow: 0 3px 12px #0008; }`;
  document.head.appendChild(style);
}
