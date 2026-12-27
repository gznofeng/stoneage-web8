package world

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"strconv"
	"strings"
)

// loadAddAITrialProfiles 读取 /addai 创建并保存的模拟玩家。
// 普通居民由模板固定 ID 直接恢复；addai 的 key 带随机 ID，必须按
// ai-player:v1:<line>:addai- 前缀从 kv 找回，否则重启后整批 AI 会消失。
func (w *World) loadAddAITrialProfiles(ctx context.Context, roster *aiActorRoster, line int) error {
	prefix := fmt.Sprintf("ai-player:v1:%d:addai-", line)
	rows, err := w.db.KVWithPrefix(ctx, prefix)
	if err != nil {
		return err
	}
	keys := make([]string, 0, len(rows))
	for key := range rows {
		keys = append(keys, key)
	}
	sort.Slice(keys, func(i, j int) bool {
		a, _ := strconv.ParseInt(strings.TrimPrefix(keys[i], prefix), 10, 64)
		b, _ := strconv.ParseInt(strings.TrimPrefix(keys[j], prefix), 10, 64)
		if a == b {
			return keys[i] < keys[j]
		}
		return a < b
	})
	fallbackOrd := 0
	for _, key := range keys {
		var state aiActorSave
		if err := json.Unmarshal([]byte(rows[key]), &state); err != nil {
			return fmt.Errorf("read addai profile %s: %w", key, err)
		}
		ord := fallbackOrd
		st := addAITrialFromSave(state.AddAI)
		if st != nil {
			ord = st.ord
		} else {
			// 旧版 addai 存档没有 aiAddAITrial：按存档顺序恢复；
			// 已过 120 的继续由 addAITrialTrain 练到 140。
			st = &addAITrial{phase: addAIPhaseTrain, initialDone: true, ord: ord, seq: fallbackOrd + 1}
		}
		fallbackOrd++
		slot := ord % MaxAIResidents
		// 如果两个旧存档的 ord 相同（例如都缺省），依次错开，保留单双数分布。
		if state.AddAI == nil {
			used := false
			for _, p := range roster.profiles {
				if p.addai != nil && p.residentSlot == slot {
					used = true
					break
				}
			}
			if used {
				for used {
					slot = (slot + 1) % MaxAIResidents
					used = false
					for _, p := range roster.profiles {
						if p.addai != nil && p.residentSlot == slot {
							used = true
							break
						}
					}
				}
				st.ord = slot
			}
		}
		p := &aiActorProfile{key: key, role: "模拟玩家", starterPet: addAIStarterPet, residentSlot: slot,
			resident: newAIResident(slot), petCareInitialized: state.PetCareInitialized, addai: st, char: state.Character,
			goal: state.Goal, history: state.History}
		if p.char.ID == 0 {
			return fmt.Errorf("addai profile %s has no character id", key)
		}
		if st.born == 0 {
			st.born = w.now().UnixNano()
		}
		if st.seq == 0 {
			st.seq = fallbackOrd
		}
		if st.seq > w.addaiSeq {
			w.addaiSeq = st.seq
		}
		p.resident.circuit = w.fishingResidentCircuit()
		if p.char.Hometown == 0 {
			p.resident.circuit = &samugirCircuit
		}
		if state.Disposition != nil && state.Disposition.Style != "" {
			p.resident.disposition = *state.Disposition
		} else {
			p.resident.disposition = newResidentDisposition(key)
		}
		if !p.petCareInitialized {
			bag := w.loginPets(p.char.Pets)
			w.initializeAIActorPetCare(p, bag, false)
			p.petCareInitialized = true
			p.char.Pets = bag.String()
		}
		roster.profiles = append(roster.profiles, p)
	}
	return nil
}
