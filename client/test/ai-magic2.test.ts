// 人物出招支持装备的第二套咒术（如福利lv5弓：滋润Lv5 + 恩惠Lv5）的单元测试。运行：node client/test/ai-magic2.test.ts
import { AiWindow } from "../src/aisetting.ts";
import { defaultAi } from "../src/ai.ts";
import { smartChoose, type SmartFighter } from "../src/aismart.ts";

let fail = 0;
const ok = (cond: boolean, what: string) => { console.log(`${cond ? "✓" : "✗"} ${what}`); if (!cond) fail++; };

const bow: any = { slot: 0, name: "福利lv5弓", magic: "滋润的精灵 Lv5", magicMemo: "", magicMp: 0, magicField: 0, magicTarget: 1,
  magicDead: false, magicFunc: "MAGIC_OtherRecovery", magicOption: "650",
  magic2: "恩惠的精灵Lv5", magic2Memo: "", magic2Mp: 0, magic2Field: 0, magic2Target: 8,
  magic2Dead: false, magic2Func: "MAGIC_Recovery", magic2Option: "500" };

// 1) 辅助/战斗设定的人物出招候选与对象：两套咒术都要出现
{
  const win = new AiWindow({ inv: () => [bow], professionSkills: () => [] } as any);
  const choices = (win as any).choices(false, null);
  ok(choices.some((c: any) => c.kind === "magic" && c.name === "滋润的精灵 Lv5"), "候选含第一套 滋润5");
  ok(choices.some((c: any) => c.kind === "magic" && c.name === "恩惠的精灵Lv5"), "候选含第二套 恩5");
  const targets = (win as any).targetsFor({ kind: "magic", name: "恩惠的精灵Lv5", target: "allies" }, false, null);
  ok(targets.includes("allies") && targets.includes("enemies"), "恩5 的对象按第二套的范围（一方全体）");
  ok((win as any).actionName({ kind: "magic", name: "恩惠的精灵Lv5", target: "allies" }, false, null) === "恩惠的精灵Lv5", "恩5 能按名字认出来");
}

// 2) 固定人物出招选恩5：智能战斗要送出第二套咒术（装备位+100）
{
  const s = { ...defaultAi(), healAt: 0, escape: false, magic: false, capture: false,
    first: { kind: "magic" as const, name: "恩惠的精灵Lv5", target: "allies" as const } };
  const fighters = new Map<number, SmartFighter>();
  fighters.set(20, { slot: 20, name: "我", hp: 10000, maxHp: 10000, mp: 100, level: 10, status: 0, gone: false });
  fighters.set(25, { slot: 25, name: "战宠", hp: 10000, maxHp: 10000, mp: 0, level: 10, status: 0, gone: false });
  fighters.set(0, { slot: 0, name: "敌人", hp: 10000, maxHp: 10000, mp: 0, level: 1, status: 0, gone: false });
  const cmd = smartChoose(s, { me: 20, first: true, fighters, inv: [bow], myAtk: 10,
    pet: { name: "战宠", atk: 10, skills: [] }, capturePlace: false, noEscape: true,
    mem: { get: () => undefined, threat: () => 1 } as any, professions: [] } as any);
  ok(cmd.kind === "magic" && cmd.item === 100 && cmd.target === 21, `固定出招 恩5 送出 magic slot=100 target=21（实际 kind=${cmd.kind} item=${cmd.item} target=${cmd.target}）`);
}

process.exit(fail ? 1 : 0);
