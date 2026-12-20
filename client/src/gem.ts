// 悬浮功能图标（右下角）：自动遇敌（恶魔宝石 24702）、自动战斗（合成投掷斧头3 20507）、
// 融合材料（双星果 22403）、聊天记录（皇后写的信 22265）、羽毛传送（精灵的羽毛 24076）、商城（礼盒 24307）。
import { boxColor, type Ui } from "./ui.ts";
import type { Assets } from "./assets.ts";

// 自动遇敌：道具"恶魔宝石"的图标号 24702（itemset6 里 ID=20129）；自动战斗："合成投掷斧头3"的图标号 20507（ID=6660）
const GEM = 24702;
const AUTO_BATTLE = 20507;
const FEATHER = 24076;
const SHOP = 24307;
const CHAT = 22265;
const FUSION = 22403; // 双星果（item 1582）的图标
const DEPOT = 16071; // 旅行包裹（item 1986）的图标

/** 战斗画面用的竖排位置（置中，热区 ±24，间距 50）。 */
export const GEM_POS: [number, number] = [778, 223];
export const AUTO_POS: [number, number] = [778, 273];
export const FUSION_POS: [number, number] = [778, 323];
export const SHOP_POS: [number, number] = [778, 423];
export const DEPOT_POS: [number, number] = [728, 223];
/** 野外画面右侧一行：从左到右 原地遇敌、自动战斗、便捷传送、聊天。 */
export const FIELD_GEM_POS: [number, number] = [628, 473];
export const FIELD_AUTO_POS: [number, number] = [678, 473];
export const FEATHER_POS: [number, number] = [728, 473];
export const CHAT_POS: [number, number] = [778, 473];
/** 功能菜单总按钮（图标用旅行包裹 item 1986 的 16071，与仓库同图）：点开/收起面板（仓库、融合材料、商城）。 */
export const MENU_POS: [number, number] = [778, 323];
/** 面板里三项的位置（总按钮左侧竖排）：仓库、融合材料、商城。 */
const PANEL_POS: [number, number][] = [[722, 273], [722, 323], [722, 373]];

class GemButton {
  private feather: HTMLCanvasElement | null = null;
  private shop: HTMLCanvasElement | null = null;
  private chat: HTMLCanvasElement | null = null;
  private fusion: HTMLCanvasElement | null = null;
  private depot: HTMLCanvasElement | null = null;
  private menuOpen = false;
  private gemOn: HTMLCanvasElement | null = null;
  private gemOff: HTMLCanvasElement | null = null;
  private autoOn: HTMLCanvasElement | null = null;
  private autoOff: HTMLCanvasElement | null = null;

  private grey(src: HTMLCanvasElement): HTMLCanvasElement {
    const g = document.createElement("canvas");
    g.width = src.width; g.height = src.height;
    const c = g.getContext("2d")!;
    c.filter = "grayscale(1) brightness(0.55)";
    c.drawImage(src, 0, 0);
    return g;
  }

  async init(assets: Assets) {
    const fr = await assets.imageCanvas(FEATHER); if (fr) this.feather = fr[0];
    const sr = await assets.imageCanvas(SHOP); if (sr) this.shop = sr[0];
    const cr = await assets.imageCanvas(CHAT); if (cr) this.chat = cr[0];
    const fur = await assets.imageCanvas(FUSION); if (fur) this.fusion = fur[0];
    const dr = await assets.imageCanvas(DEPOT); if (dr) this.depot = dr[0];
    const gr = await assets.imageCanvas(GEM);
    if (gr) { this.gemOn = gr[0]; this.gemOff = this.grey(gr[0]); }
    const ar = await assets.imageCanvas(AUTO_BATTLE);
    if (ar) { this.autoOn = ar[0]; this.autoOff = this.grey(ar[0]); }
  }

  /** 画在 (cx, cy) 置中；返回这一帧有没有被点下 */
  private button(ui: Ui, img: HTMLCanvasElement | null, cx: number, cy: number, id: string): boolean {
    if (!img) return false;
    const x1 = cx - 24, y1 = cy - 24, x2 = cx + 24, y2 = cy + 24;
    const hover = ui.hitBox(x1, y1, x2, y2, id, false);
    ui.pic(img, Math.round(cx - img.width / 2), Math.round(cy - img.height / 2));
    if (hover) ui.box(x1, y1, x2, y2, boxColor(), false);
    return ui.clicked(id);
  }

  /** 自动遇敌（恶魔宝石）：on 亮起、关灰化；返回这一帧有没有被点下 */
  frame(ui: Ui, cx: number, cy: number, on: boolean, id: string): boolean {
    return this.button(ui, on ? this.gemOn : this.gemOff, cx, cy, id);
  }
  /** 自动战斗（合成投掷斧头3）：on 亮起、关灰化；返回这一帧有没有被点下 */
  autoFrame(ui: Ui, cx: number, cy: number, on: boolean, id: string): boolean {
    return this.button(ui, on ? this.autoOn : this.autoOff, cx, cy, id);
  }
  /** 羽毛传送（精灵的羽毛）：返回这一帧有没有被点下 */
  featherFrame(ui: Ui, cx: number, cy: number, id: string): boolean { return this.button(ui, this.feather, cx, cy, id); }
  /** 商城（礼盒图）：返回这一帧有没有被点下 */
  shopFrame(ui: Ui, cx: number, cy: number, id: string): boolean { return this.button(ui, this.shop, cx, cy, id); }
  /** 聊天记录（皇后写的信）：返回这一帧有没有被点下 */
  chatFrame(ui: Ui, cx: number, cy: number, id: string): boolean { return this.button(ui, this.chat, cx, cy, id); }
  /** 融合材料（双星果）：返回这一帧有没有被点下 */
  fusionFrame(ui: Ui, cx: number, cy: number, id: string): boolean { return this.button(ui, this.fusion, cx, cy, id); }
  /** 仓库（旅行包裹）：返回这一帧有没有被点下 */
  depotFrame(ui: Ui, cx: number, cy: number, id: string): boolean { return this.button(ui, this.depot, cx, cy, id); }

  /** 功能菜单总按钮：点一下切换面板的展开/收起；返回这一帧有没有被点下 */
  menuButton(ui: Ui, cx: number, cy: number, id: string): boolean {
    const clicked = this.button(ui, this.depot, cx, cy, id);
    if (clicked) this.menuOpen = !this.menuOpen;
    return clicked;
  }
  /** 面板是否展开 */
  get menuShown(): boolean { return this.menuOpen; }
  /** 收起面板 */
  closeMenu() { this.menuOpen = false; }
  /** 画展开面板（仓库 / 融合材料 / 商城，总按钮左侧竖排），返回点中的项（选中后自动收起） */
  menuFrame(ui: Ui): "depot" | "fusion" | "shop" | null {
    if (!this.menuOpen) return null;
    ui.box(PANEL_POS[0][0] - 28, PANEL_POS[0][1] - 26, PANEL_POS[0][0] + 26, PANEL_POS[2][1] + 26, "rgba(0,0,0,0.55)", true);
    let picked: "depot" | "fusion" | "shop" | null = null;
    if (this.button(ui, this.depot, PANEL_POS[0][0], PANEL_POS[0][1], "gem-menu-depot")) picked = "depot";
    if (this.button(ui, this.fusion, PANEL_POS[1][0], PANEL_POS[1][1], "gem-menu-fusion")) picked = "fusion";
    if (this.button(ui, this.shop, PANEL_POS[2][0], PANEL_POS[2][1], "gem-menu-shop")) picked = "shop";
    if (picked) this.menuOpen = false;
    return picked;
  }

  /** 商城图标（礼盒礼包图 24307） */
  shopIcon(): HTMLCanvasElement | null { return this.shop; }
  /** 积分商城页的礼盒装饰（同图） */
  giftIcon(): HTMLCanvasElement | null { return this.shop; }
}

export const gem = new GemButton();
