package filehub

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"sort"
	"strings"
)

func (a *app) markNew(rel string) {
	rel = cleanRel(rel)
	if rel == "" {
		return
	}
	a.newMu.Lock()
	defer a.newMu.Unlock()
	if a.newFiles == nil {
		a.newFiles = make(map[string]timeMarker)
	}
	a.newFiles["admin:"+rel] = timeMarker{}
	for _, dir := range a.guestDirs {
		if rel == dir {
			a.newFiles["guest:"+dir] = timeMarker{}
		} else if strings.HasPrefix(rel, dir+"/") {
			a.newFiles["guest:"+rel] = timeMarker{}
		}
	}
}

func (a *app) typeKey(s session, rel string) string {
	if s.role == "guest" {
		if actualRel, ok := a.guestActualRel(rel); ok {
			rel = actualRel
		}
	}
	return "admin:" + cleanRel(rel)
}

func (a *app) setTypeOverride(s session, rel, kind string) {
	key := a.typeKey(s, rel)
	a.typeMu.Lock()
	defer a.typeMu.Unlock()
	if a.typeKinds == nil {
		a.typeKinds = make(map[string]string)
	}
	a.typeKinds[key] = kind
}

func (a *app) saveTypeOverride(s session, rel, kind string) error {
	a.setTypeOverride(s, rel, kind)
	return a.saveMeta()
}

func (a *app) moveTypeOverride(s session, oldRel, newRel, kind string) error {
	oldKey := a.typeKey(s, oldRel)
	newKey := a.typeKey(s, newRel)
	a.typeMu.Lock()
	if a.typeKinds == nil {
		a.typeKinds = make(map[string]string)
	}
	delete(a.typeKinds, oldKey)
	a.typeKinds[newKey] = kind
	a.typeMu.Unlock()
	return a.saveMeta()
}

func (a *app) clearTypeOverrideTree(s session, rel string) error {
	key := a.typeKey(s, rel)
	prefix := key + "/"
	a.typeMu.Lock()
	for k := range a.typeKinds {
		if k == key || strings.HasPrefix(k, prefix) {
			delete(a.typeKinds, k)
		}
	}
	a.typeMu.Unlock()
	return a.saveMeta()
}

func (a *app) saveHidden(rel string, hidden bool) error {
	rel = cleanRel(rel)
	a.typeMu.Lock()
	if a.hidden == nil {
		a.hidden = make(map[string]bool)
	}
	if hidden {
		a.hidden[rel] = true
	} else {
		delete(a.hidden, rel)
	}
	a.typeMu.Unlock()
	return a.saveMeta()
}

func (a *app) isHidden(rel string) bool {
	rel = cleanRel(rel)
	a.typeMu.Lock()
	defer a.typeMu.Unlock()
	for rel != "" {
		if a.hidden[rel] {
			return true
		}
		rel = parentRel(rel)
	}
	return false
}

func (a *app) clearHiddenTree(rel string) error {
	rel = cleanRel(rel)
	prefix := rel + "/"
	a.typeMu.Lock()
	for k := range a.hidden {
		if k == rel || strings.HasPrefix(k, prefix) {
			delete(a.hidden, k)
		}
	}
	a.typeMu.Unlock()
	return a.saveMeta()
}

func (a *app) typeOverride(s session, rel string) string {
	key := a.typeKey(s, rel)
	a.typeMu.Lock()
	defer a.typeMu.Unlock()
	return a.typeKinds[key]
}

func (a *app) applyTypeOverride(s session, e *entry) {
	if kind := a.typeOverride(s, e.Rel); kind != "" {
		e.Kind = kind
		e.Label = fileLabelForKind(kind)
	}
}

type metaFile struct {
	Types  map[string]string `json:"types"`
	Hidden []string          `json:"hidden"`
}

func (a *app) loadMeta() error {
	a.typeMu.Lock()
	defer a.typeMu.Unlock()
	a.typeKinds = make(map[string]string)
	b, err := os.ReadFile(a.metaPath)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return fmt.Errorf("read metadata: %w", err)
	}
	var meta metaFile
	if err := json.Unmarshal(b, &meta); err != nil {
		return fmt.Errorf("parse metadata: %w", err)
	}
	for rel, kind := range meta.Types {
		rel = cleanRel(rel)
		if rel != "" && validFileKind(kind) {
			a.typeKinds["admin:"+rel] = kind
		}
	}
	a.hidden = make(map[string]bool)
	for _, rel := range meta.Hidden {
		rel = cleanRel(rel)
		if rel != "" {
			a.hidden[rel] = true
		}
	}
	return nil
}

func (a *app) saveMeta() error {
	a.typeMu.Lock()
	defer a.typeMu.Unlock()
	types := make(map[string]string)
	for key, kind := range a.typeKinds {
		if rel, ok := strings.CutPrefix(key, "admin:"); ok && rel != "" {
			types[rel] = kind
		}
	}
	hidden := make([]string, 0, len(a.hidden))
	for rel := range a.hidden {
		hidden = append(hidden, rel)
	}
	sort.Strings(hidden)
	b, err := json.MarshalIndent(metaFile{Types: types, Hidden: hidden}, "", "  ")
	if err != nil {
		return err
	}
	b = append(b, '\n')
	tmp := a.metaPath + ".tmp"
	if err := os.WriteFile(tmp, b, 0644); err != nil {
		return err
	}
	return os.Rename(tmp, a.metaPath)
}

func (a *app) isNew(s session, rel string) bool {
	key := a.newKey(s, rel)
	a.newMu.Lock()
	defer a.newMu.Unlock()
	_, ok := a.newFiles[key]
	return ok
}

func (a *app) isNewEntry(s session, rel string, isDir bool) bool {
	key := a.newKey(s, rel)
	a.newMu.Lock()
	defer a.newMu.Unlock()
	if _, ok := a.newFiles[key]; ok {
		return true
	}
	if !isDir {
		return false
	}
	prefix := key + "/"
	for item := range a.newFiles {
		if strings.HasPrefix(item, prefix) {
			return true
		}
	}
	return false
}

func (a *app) clearNewMark(s session, rel string) {
	key := a.newKey(s, rel)
	a.newMu.Lock()
	defer a.newMu.Unlock()
	delete(a.newFiles, key)
}

func (a *app) newKey(s session, rel string) string {
	scope := "admin"
	if s.role == "guest" {
		scope = "guest"
		if actualRel, ok := a.guestActualRel(rel); ok {
			rel = actualRel
		}
	}
	return scope + ":" + cleanRel(rel)
}
