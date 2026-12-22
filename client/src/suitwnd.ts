// 套装兑换多 TAB 面板（NPC SuitEx 的新窗口）：五个部位 TAB（兜/铠/腰带/靴/手套），
// 每页 8 行，点一行送 pick:<道具号> 给服务端发确认窗。
import { FONT, type Ui } from "./ui.ts";
import type { S2CNpcWindow } from "./proto.gen.ts";

interface SuitItem { id: number; name: string; need: string; have: number }
interface SuitTab { name: string; items: SuitItem[] }
interface SuitData { title?: string; tabs?: SuitTab[] }

let activeWin: S2CNpcWindow | null = null;
let tabIdx = 0;
let page = 0;

export function drawSuitPanel(ui: Ui, win: S2CNpcWindow, reply: (button: number, data: string) => void, esc: boolean) {
  if (activeWin !== win) { activeWin = win; tabIdx = 0; page = 0; }
  if (esc) { reply(2, ""); return; }
  let data: SuitData;
  try { data = JSON.parse(win.text || "{}") as SuitData; } catch { reply(2, ""); return; }
  const tabs = data.tabs ?? [];
  if (tabIdx >= tabs.length) tabIdx = 0;
  const W = 8, H = 7, x = (800 - W * 64) / 2, y = (600 - H * 48) / 2;
  ui.window(x, y, W, H, "suit-wnd");
  ui.text(x + W * 32 - 42, y + 14, data.title || "套装兑换", FONT.YELLOW);
  let tx = x + 26;
  tabs.forEach((t, i) => {
    const on = i === tabIdx;
    if (ui.text(tx, y + 40, t.name, on ? FONT.YELLOW : FONT.AQUA, `suit-tab-${i}`) && !on) { tabIdx = i; page = 0; }
    tx += 72;
  });
  const items = tabs[tabIdx]?.items ?? [];
  const per = 8;
  const pages = Math.max(1, Math.ceil(items.length / per));
  if (page >= pages) page = pages - 1;
  const start = page * per;
  for (let i = 0; i < per && start + i < items.length; i++) {
    const it = items[start + i], yy = y + 68 + i * 22;
    if (ui.text(x + 26, yy, `${it.name}（${it.need}，有${it.have}）`, FONT.WHITE, `suit-item-${it.id}`)) {
      reply(0, `pick:${it.id}`);
      return;
    }
  }
  const fy = y + H * 48 - 26;
  if (page > 0 && ui.text(x + 26, fy, "上一页", FONT.AQUA, "suit-prev")) page--;
  if (page < pages - 1 && ui.text(x + 110, fy, "下一页", FONT.AQUA, "suit-next")) page++;
  ui.text(x + W * 64 - 72, fy, `${page + 1}/${pages}`, FONT.GRAY);
  if (ui.text(x + W * 64 - 120, fy, "关闭", FONT.YELLOW, "suit-close")) reply(2, "");
}