#!/usr/bin/env python3
# 生成 client/helpdata.js（GM 查询页 help.html 的数据）：道具来自 itemset6.txt，宠物来自 enemy1.txt。
# 用法：python3 tools/gen_helpdata.py
import json, gzip, struct, os

REPO = os.path.join(os.path.dirname(os.path.dirname(os.path.abspath(__file__))))
buf = gzip.open(f'{REPO}/assets/index.bin.gz','rb').read()
o = 8
chunks = struct.unpack('<I', buf[o:o+4])[0]; o += 4
img_set = {}
for i in range(chunks):
    c, n = struct.unpack('<II', buf[o:o+8]); o += 8
    base = c << 12
    for k in range(n):
        b = buf[o:o+16]; o += 16
        if b[0] == 255: continue
        img_set[base + k] = 1
o_anims = o
anims = struct.unpack('<I', buf[o:o+4])[0]; o += 4
animAt = {}
for i in range(anims):
    aid = struct.unpack('<I', buf[o:o+4])[0]
    animAt[aid] = o
    np_, na_ = struct.unpack('<HH', buf[o+4:o+8])
    o += 8 + np_*4
    for k in range(na_):
        fr = struct.unpack('<H', buf[o+6:o+8])[0]
        o += 8 + fr*12

def stand_frame(aid):
    if aid not in animAt: return None
    o = animAt[aid]
    aid2, np_, na_ = struct.unpack('<IHH', buf[o:o+8]); o += 8 + np_*4
    acts = []
    for k in range(na_):
        d, ty = buf[o], buf[o+1]
        fr = struct.unpack('<H', buf[o+6:o+8])[0]
        frames = []
        for j in range(fr):
            gno, fx, fy = struct.unpack('<ihh', buf[o+8+j*12:o+8+j*12+8])
            frames.append((gno, fx, fy))
        acts.append((d, ty, frames))
        o += 8 + fr*12
    act = next((a for a in acts if a[0]==1 and a[1]==3), None) \
       or next((a for a in acts if a[0]==1), None) \
       or (acts[0] if acts else None)
    return act[2][0] if act and act[2] else None

tiles = {r[0]: r[1] for r in json.load(open(f'{REPO}/assets/tiles.json'))['tiles']}

def num(s):
    s = s.strip()
    if not s: return 0
    e = 0
    while e < len(s) and (s[e].isdigit() or (e == 0 and s[e] in '+-')): e += 1
    try: return int(s[:e])
    except: return 0

# —— 道具 ——
TYPE = {1:'拳套',2:'斧',3:'棍棒',4:'枪',5:'弓',6:'盾',7:'头盔',8:'铠甲',9:'手环',10:'乐器',11:'项链',12:'戒指',
        13:'腰带',14:'耳环',15:'鼻环',16:'护身符',17:'其他',18:'回力镖',19:'投掷斧',20:'投掷石',21:'料理',
        22:'金属',23:'宝石',24:'腰带',25:'盾',26:'鞋',27:'手套'}
items = []
seen = {}
with open(f'{REPO}/gamedata/item/itemset6.txt', encoding='gbk', errors='replace') as f:
    for line in f:
        c = line.rstrip('\n').split(',')
        if len(c) < 94: continue
        iid = num(c[16]); name = c[0].strip(); ino = num(c[17])
        if iid <= 0 or not name or iid in seen: continue
        memo = ' '.join(c[2].split())
        lv = num(c[23])
        mods = []
        for lbl, i0 in (('攻',37),('防',39),('敏',41),('体',43)):
            a, b = num(c[i0]), num(c[i0+1])
            if a or b:
                lo, hi = min(a,b), max(a,b)
                mods.append([lbl, lo] if lo==hi else [lbl, lo, hi])
        seen[iid] = {'id': iid, 'n': name, 'img': ino, 'd': memo,
                     'typ': TYPE.get(num(c[19]), ''), 'ilv': lv if lv > 0 else 0, 'mods': mods}
items = sorted(seen.values(), key=lambda x: x['id'])
ok = 0
for it in items:
    no = it['img']
    idx = no if (no >= 1000000 and no in img_set) else tiles.get(no, -1)
    if idx < 0 and no in img_set: idx = no
    it['gi'] = idx
    if idx >= 0: ok += 1
print('道具:', ok, '/', len(items), '有描述:', sum(1 for it in items if it['d']))

# —— 宠物 ——
skills = {}
with open(f'{REPO}/gamedata/battle/petskill2.txt', encoding='gbk', errors='replace') as f:
    for line in f:
        c = line.rstrip('\n').split(',')
        if len(c) < 7: continue
        sid = num(c[6])
        if sid >= 0: skills[sid] = c[0].strip() or c[1].strip()

petflag = {}
with open(f'{REPO}/gamedata/battle/enemy1.txt', encoding='gbk', errors='replace') as f:
    for line in f:
        c = line.rstrip('\n').split(',')
        if len(c) < 3+11: continue
        eid = num(c[3])
        if eid and eid not in petflag: petflag[eid] = num(c[13])

temps = {}
with open(f'{REPO}/gamedata/battle/enemybase1.txt', encoding='gbk', errors='replace') as f:
    for line in f:
        c = line.rstrip('\n').split(',')
        if len(c) < 6+33: continue
        tno = num(c[6])
        if tno in temps: continue
        temps[tno] = {'init': num(c[7]), 'lvup': num(c[8]),
                      'base': (num(c[9]), num(c[10]), num(c[11]), num(c[12])),
                      'get': num(c[6+8]),
                      'attr': (num(c[6+9])//10, num(c[6+10])//10, num(c[6+11])//10, num(c[6+12])//10),
                      'img': num(c[6+30]),
                      'skills': [num(c[6+19+i]) for i in range(7)]}

rankRand = [[450,500],[470,520],[490,540],[510,560],[530,580],[550,600]]
def derive100(vit, str_, tgh, dex):
    r = lambda f: round(f)
    return [r(str_ + tgh*0.1 + vit*0.1 + dex*0.05), r(tgh + str_*0.1 + vit*0.1 + dex*0.05), r(dex), r(vit*4 + str_ + tgh + dex)]
def rank(base):
    s = sum(base)
    for i, n in enumerate([100, 95, 90, 85, 80, 0]):
        if s >= n: return i
    return 5

enemies = {}
with open(f'{REPO}/gamedata/battle/enemy1.txt', encoding='gbk', errors='replace') as f:
    for line in f:
        c = line.rstrip('\n').split(',')
        if len(c) < 3+11: continue
        eid = num(c[3]); tno = num(c[4]); lvmin = num(c[5]); lvmax = num(c[6])
        name = c[0].strip()
        if eid <= 0 or eid in enemies: continue
        p = {'id': eid, 'n': name, 'temp': tno,
             'lv': f"{lvmin}-{lvmax}" if lvmin != lvmax else str(lvmin or lvmax)}
        t = temps.get(tno)
        if t:
            sf = stand_frame(t['img'])
            p['gi'] = sf[0] if sf else -1
            p['img'] = t['img']
            b = t['base']; r = rank(b)
            p['capt'] = t['get'] if petflag.get(eid) else 0
            p['attr'] = list(t['attr'])
            p['grow'] = [t['lvup'], t['init']]
            p['base'] = list(b)
            p['rank'] = r + 1
            p['sk'] = list(dict.fromkeys(skills[s] for s in t['skills'] if s >= 0 and s in skills))
            f_ = (rankRand[r][0] + rankRand[r][1]) / 2 * 0.01
            per = [(b[k] + 2.5) * f_ for k in range(4)]
            p['grow100'] = derive100(per[0], per[1], per[2], per[3])
            # 预计总成长 = (攻 + 防 + 敏 + 血/100) / 100（扩展资料口径，档次倍率取中值）
            g = p['grow100']
            p['total'] = round((g[0] + g[1] + g[2] + g[3] / 100) / 100, 2)
        else:
            p['gi'] = -1; p['img'] = -1
        enemies[eid] = p
pets = sorted(enemies.values(), key=lambda x: x['id'])
okp = sum(1 for p in pets if p.get('gi', -1) >= 0 and p['gi'] in img_set)
print('宠物:', okp, '/', len(pets))

# —— 骑乘形象 ——
# 来自 ride/familyridefunction.lua：各骑宠在每个（12 种）人物身上的骑乘形象。
# rides = [{n: "人物·宠物", img: 骑乘形象号, gi: 图像索引, pet: 宠物原形象}]，help.html 的"骑乘"tab 展示、点卡片复制 /sprite 形象号。
import re
luaraw = re.sub(r'--.*', '', open(f'{REPO}/gamedata/ride/familyridefunction.lua', encoding='gbk', errors='replace').read())

def lua_def(name):
    m = re.search(re.escape(name) + r'\s*=\s*\{', luaraw)
    if not m: return None
    j, depth, k = m.end() - 1, 0, m.end() - 1
    while k < len(luaraw):
        if luaraw[k] == '{': depth += 1
        elif luaraw[k] == '}':
            depth -= 1
            if depth == 0: break
        k += 1
    return luaraw[j:k + 1]

def lua_nested(t):
    return [[int(x) for x in re.findall(r'-?\d+', m.group(1))] for m in re.finditer(r'\{([^{}]*)\}', t)]

def lua_flat(t):
    return [int(x) for x in re.findall(r'-?\d+', t)]

PEOPLE = ['小矮子', '赛亚人', '辫子男孩', '酷哥', '熊皮男', '大个', '小矮妹', '熊皮妹', '帽子妹', '短法发夹妹', '手套女', '辣妹']
petname = {}
m = re.search(r'petname\s*=\s*\{(.*?)\}', luaraw, re.S)
if m:
    names = re.findall(r'"([^"]*)"', m.group(1))
    ridepet = lua_flat(lua_def('ridepet'))
    for i, nm in enumerate(names):
        if i < len(ridepet): petname[ridepet[i]] = nm
petname.update({100872: '佩露夏', 100907: '斑尼迪克', 104124: '蓝狗'})  # 镶嵌蓝狗（104124）lua 没写名，enemy1 里也没有这只

rides = []
# 宠物原形象 → enemy 编号（/pet 用的）：enemy1 的敌人按模板的原形象（temp.img）反查，取编号最小的一条
img2enemy = {}
img2name = {}
for p in pets:
    t = temps.get(p['temp'])
    if t and t['img'] and p['id'] and (t['img'] not in img2enemy or p['id'] < img2enemy[t['img']]):
        img2enemy[t['img']] = p['id']
        img2name[t['img']] = p['n']

def add_rides(list_name, pets_of, label):
    rows = lua_nested(lua_def(list_name))
    for pi, row in enumerate(rows):
        if pi >= len(PEOPLE): break
        for ri, no in enumerate(row):
            pet_no, pet_nm = pets_of(ri)
            if no <= 0 or pet_no <= 0: continue
            if pet_nm == '':
                pet_nm = petname.get(pet_no) or img2name.get(pet_no) or ''  # lua 没写名的（镶嵌宠）用 enemy1 的名字
            rides.append({'n': f"{PEOPLE[pi]}·{pet_nm}", 'img': no, 'pet': pet_no, 'typ': label})

# petlist[i]：证书骑宠的原形象（蓝暴 08、红暴 09 填 -1，改用庄园的左迪洛斯 / 巴朵兰恩）
plist = lua_flat(lua_def('petlist'))
plist[8], plist[9] = 100372, 100373
add_rides('NewRideNoList', lambda i: (plist[i] if i < len(plist) else -1, petname.get(plist[i] if i < len(plist) else -1, '')), '骑证')
add_rides('CommonRideNoList', lambda i: ({0: 100329, 1: 100327, 2: 100330, 3: 100328}.get(i, -1), ''), '老虎')
# PointRideNoList：{蓝暴, 红暴}
add_rides('PointRideNoList', lambda i: ({0: 100372, 1: 100373}.get(i, -1), ''), '庄园')
# EquipageRideNoList：EquipagePetlist = {石猩猩,海主人,红飞,蓝狗,黑鸡,红鸡,灰鸡}
ep = [100307, 100348, 100360, 104124, 100904, 100370, 100369]
add_rides('EquipageRideNoList', lambda i: (ep[i] if i < len(ep) else -1, petname.get(ep[i] if i < len(ep) else -1, '')), '镶嵌')
# CommonPetList1：{骑乘形象, 人物原形象, 宠物原形象}（雷龙等固定配对，人物按形象里的行拆不开，只标宠物）
c1 = lua_nested(lua_def('CommonPetList1'))
for row in c1:
    if len(row) < 3 or row[0] <= 0: continue
    rides.append({'n': f"固定配对·{petname.get(row[2]) or img2name.get(row[2], '')}", 'img': row[0], 'pet': row[2], 'typ': '固定'})

# 8.0 packMounts（server/internal/data/ride.go addPackMounts）：{宠物原形象, 证书位元, 名字, [13]int{13 个造型的骑乘形象}}
ridedoc = open(f'{REPO}/server/internal/data/ride.go', encoding='utf-8').read()
for m in re.finditer(r'\{\s*(\d+),\s*(\d+),\s*"([^"]+)",\s*\[13\]int\{([^}]*)\}\s*\}', ridedoc):
    pet_no, code, nm, sp = int(m.group(1)), int(m.group(2)), m.group(3), [int(x) for x in re.findall(r'\d+', m.group(4))]
    if pet_no <= 0: continue
    for pi in range(min(len(PEOPLE), len(sp))):
        if sp[pi] <= 0: continue
        rides.append({'n': f"{PEOPLE[pi]}·{nm}", 'img': sp[pi], 'pet': pet_no, 'typ': '骑证'})

# 图像索引：骑乘形象号是动画号（sprite），要取它 STAND 帧的图像号才画得对（同宠物卡的做法）；宠物图用原形象的 STAND 帧
okr = 0
for r in rides:
    psf = stand_frame(r['pet'])
    r['pgi'] = psf[0] if psf else -1
    sf = stand_frame(r['img'])
    r['gi'] = sf[0] if sf else -1
    if r['gi'] < 0 or r['gi'] not in img_set:
        r['gi'] = r['pgi']   # 镶嵌骑乘（104xxx 动画不在资源索引里）画不了：退回宠物原形象的图
    r['pid'] = img2enemy.get(r['pet'], -1)   # 宠物编号（/pet 用的 enemy 编号）
    if r['gi'] is not None and r['gi'] >= 0 and r['gi'] in img_set: okr += 1
# 去重（同形象号多条目的情况）并排序
seen_r = {}
for r in rides:
    if r['img'] not in seen_r: seen_r[r['img']] = r
rides = sorted(seen_r.values(), key=lambda x: (x['typ'], x['n']))
okr = sum(1 for r in rides if r['gi'] >= 0 and r['gi'] in img_set)
print('骑乘形象:', okr, '/', len(rides), '有宠物编号:', sum(1 for r in rides if r['pid'] > 0))

data = {'items': items, 'pets': pets, 'rides': rides}
with open(f'{REPO}/client/helpdata.js', 'w', encoding='utf-8') as f:
    f.write('window.HELPDATA=')
    json.dump(data, f, ensure_ascii=False, separators=(',', ':'))
    f.write(';\n')
print('helpdata.js:', os.path.getsize(f'{REPO}/client/helpdata.js'))
