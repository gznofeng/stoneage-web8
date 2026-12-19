package world

import (
	"strings"
	"testing"

	"sa/server/internal/proto"
)

func TestRemoteDepotFreeStorage(t *testing.T) {
	w, db, g := setup(t)
	n := findNPC(t, w, "PoolItemShop", "pis_1009_14_13")
	c, cl := besideNPC(t, w, db, "远程仓库", n)
	id := int(c.ID)
	giveItem(w, id, 0)
	slot := givePet(t, w, id, petEnemy(t, g, 1), 40)
	w.Do(func() {
		e := w.players[id]
		e.char.Level, e.char.Gold = 20, 1000
		e.pets.Battle = slot
		e.char.Items, e.char.Pets = e.inv.String(), e.pets.String()
	})
	cl.take()

	w.OpenDepot(id)
	menu, _ := find[*proto.NpcWindow](cl.take())
	if menu == nil || menu.Seq != seqRemoteDepotMenu || menu.ID != remoteDepotMenuID ||
		!strings.Contains(menu.Text, "道具仓库") || !strings.Contains(menu.Text, "宠物仓库") {
		t.Fatalf("expected remote depot menu, got %+v", menu)
	}

	// 道具仓库：存放不收费
	w.NpcWindowReply(id, menu.ID, menu.Seq, 0, "1")
	im, _ := find[*proto.NpcWindow](cl.take())
	if im == nil || im.Seq != seqItemDepotMenu || im.ID != remoteItemDepotID {
		t.Fatalf("expected item depot menu, got %+v", im)
	}
	w.NpcWindowReply(id, im.ID, im.Seq, 0, "1")
	list, _ := find[*proto.ShopWindow](cl.take())
	if list == nil || list.Seq != seqItemDepotAdd || len(list.Items) != 1 || list.Items[0].Price != 0 {
		t.Fatalf("expected free item depot listing, got %+v", list)
	}
	w.NpcWindowReply(id, list.ID, list.Seq, 0, itoa(list.Items[0].Slot))
	msgs := cl.take()
	if inv, _ := find[*proto.Inventory](msgs); inv == nil || inv.Gold != 1000 {
		t.Fatalf("item deposit must be free: %+v", inv)
	}
	im2, _ := find[*proto.NpcWindow](msgs)
	if im2 == nil || im2.Seq != seqItemDepotMenu {
		t.Fatalf("expected item depot menu after deposit, got %+v", im2)
	}
	// 返回主菜单，改选宠物仓库
	w.NpcWindowReply(id, im2.ID, im2.Seq, 0, "0")
	root, _ := find[*proto.NpcWindow](cl.take())
	if root == nil || root.Seq != seqRemoteDepotMenu || root.ID != remoteDepotMenuID {
		t.Fatalf("expected remote menu from item depot back, got %+v", root)
	}
	w.NpcWindowReply(id, root.ID, root.Seq, 0, "2")
	pm, _ := find[*proto.NpcWindow](cl.take())
	if pm == nil || pm.Seq != seqPetDepotMenu || pm.ID != remotePetDepotID {
		t.Fatalf("expected pet depot menu, got %+v", pm)
	}

	// 宠物仓库：存放不收费
	w.NpcWindowReply(id, pm.ID, pm.Seq, 0, "1")
	ps, _ := find[*proto.NpcWindow](cl.take())
	if ps == nil || ps.Seq != seqPetDepotAdd || ps.Kind != "petselect" {
		t.Fatalf("expected pet select after deposit choice, got %+v", ps)
	}
	w.NpcWindowReply(id, ps.ID, ps.Seq, 0, itoa(slot+1))
	ask, _ := find[*proto.NpcWindow](cl.take())
	if ask == nil || ask.Seq != seqPetDepotAskAdd || !strings.Contains(ask.Text, "0 stone") {
		t.Fatalf("expected free pet deposit confirm, got %+v", ask)
	}
	w.NpcWindowReply(id, ask.ID, ask.Seq, BtnYes, "")
	res, _ := find[*proto.NpcWindow](cl.take())
	if res == nil || res.Seq != seqPetShopEnd {
		t.Fatalf("expected pet deposit result, got %+v", res)
	}
	w.Do(func() {
		if got := w.players[id].char.Gold; got != 1000 {
			t.Fatalf("pet deposit must be free, gold=%d", got)
		}
	})
	w.NpcWindowReply(id, res.ID, res.Seq, BtnOK, "")
	pm2, _ := find[*proto.NpcWindow](cl.take())
	if pm2 == nil || pm2.Seq != seqPetDepotMenu {
		t.Fatalf("expected pet depot menu after result, got %+v", pm2)
	}
}