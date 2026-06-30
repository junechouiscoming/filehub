package filehub

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

func (a *app) clearNew(w http.ResponseWriter, r *http.Request, s session) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	rel := cleanRel(r.FormValue("p"))
	a.clearNewMark(s, rel)
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(map[string]bool{"ok": true})
}

func (a *app) setType(w http.ResponseWriter, r *http.Request, s session) {
	if s.role != "admin" {
		http.Error(w, "read-only user", http.StatusForbidden)
		return
	}
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	rel := cleanRel(r.FormValue("p"))
	kind := strings.TrimSpace(r.FormValue("kind"))
	if rel == "" {
		http.Error(w, "refuse to change root type", http.StatusBadRequest)
		return
	}
	if !validFileKind(kind) {
		http.Error(w, "invalid type", http.StatusBadRequest)
		return
	}
	if kind == "dir" {
		http.Error(w, "file type cannot be changed to directory", http.StatusBadRequest)
		return
	}
	full, err := a.resolveFor(s, rel)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	info, err := os.Stat(full)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	if info.IsDir() {
		http.Error(w, "directory type cannot be changed", http.StatusBadRequest)
		return
	}
	e := entryFromInfo(rel, info)
	if err := a.saveTypeOverride(s, rel, kind); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	a.applyTypeOverride(s, &e)
	e.DownloadToken = a.downloadToken(e.Rel, "admin")
	e.IsNew = a.isNew(s, e.Rel)
	e.Hidden = a.isHidden(e.Rel)
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(map[string]any{"file": e})
}

func (a *app) setHidden(w http.ResponseWriter, r *http.Request, s session) {
	if s.role != "admin" {
		http.Error(w, "read-only user", http.StatusForbidden)
		return
	}
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	rel := cleanRel(r.FormValue("p"))
	hidden := r.FormValue("hidden") == "1"
	if rel == "" {
		http.Error(w, "refuse to hide root", http.StatusBadRequest)
		return
	}
	full, err := a.resolveFor(s, rel)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	info, err := os.Stat(full)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	if err := a.saveHidden(rel, hidden); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	e := entryFromInfo(rel, info)
	a.applyTypeOverride(s, &e)
	e.DownloadToken = a.downloadTokenForEntry(e.Rel, s.role)
	e.IsNew = a.isNew(s, e.Rel)
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(map[string]any{"file": e, "hidden": hidden})
}

func (a *app) mkdir(w http.ResponseWriter, r *http.Request, s session) {
	if s.role != "admin" {
		http.Error(w, "read-only user", http.StatusForbidden)
		return
	}
	if !a.allowMkdir {
		http.Error(w, "mkdir disabled", http.StatusForbidden)
		return
	}
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	rel := cleanRel(r.URL.Query().Get("dir"))
	name := cleanRel(r.FormValue("name"))
	if name == "" || strings.Contains(name, "/") {
		http.Error(w, "invalid directory name", http.StatusBadRequest)
		return
	}
	base, err := a.resolveFor(s, rel)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	target := filepath.Join(base, name)
	if !inside(s.root, target) {
		http.Error(w, "directory escapes root", http.StatusBadRequest)
		return
	}
	if err := os.Mkdir(target, 0755); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	http.Redirect(w, r, listURL(joinRel(rel, name), "", "", ""), http.StatusSeeOther)
}

func (a *app) rename(w http.ResponseWriter, r *http.Request, s session) {
	if s.role != "admin" {
		http.Error(w, "read-only user", http.StatusForbidden)
		return
	}
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	rel := cleanRel(r.FormValue("p"))
	name := cleanRel(r.FormValue("name"))
	if rel == "" {
		http.Error(w, "refuse to rename root", http.StatusBadRequest)
		return
	}
	if name == "" || strings.Contains(name, "/") {
		http.Error(w, "invalid target name", http.StatusBadRequest)
		return
	}
	oldPath, err := a.resolveFor(s, rel)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if _, err := os.Stat(oldPath); err != nil {
		http.NotFound(w, r)
		return
	}
	newRel := joinRel(parentRel(rel), name)
	newPath, err := a.resolveFor(s, newRel)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if oldPath == newPath {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		info, _ := os.Stat(oldPath)
		item := entryFromInfo(rel, info)
		a.applyTypeOverride(s, &item)
		item.DownloadToken = a.downloadTokenForEntry(item.Rel, s.role)
		item.IsNew = a.isNew(s, item.Rel)
		item.Hidden = a.isHidden(item.Rel)
		_ = json.NewEncoder(w).Encode(map[string]any{"file": item})
		return
	}
	if _, err := os.Stat(newPath); err == nil {
		http.Error(w, "target exists", http.StatusConflict)
		return
	}
	if !inside(s.root, newPath) {
		http.Error(w, "target escapes root", http.StatusBadRequest)
		return
	}
	wasNew := a.isNew(s, rel)
	oldKind := a.typeOverride(s, rel)
	oldHidden := a.isHidden(rel)
	if err := os.Rename(oldPath, newPath); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	a.clearNewMark(s, rel)
	if wasNew {
		a.markNew(newRel)
	}
	if oldKind != "" {
		if err := a.moveTypeOverride(s, rel, newRel, oldKind); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
	}
	if oldHidden {
		_ = a.saveHidden(rel, false)
		if err := a.saveHidden(newRel, true); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
	}
	info, err := os.Stat(newPath)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	item := entryFromInfo(newRel, info)
	a.applyTypeOverride(s, &item)
	item.DownloadToken = a.downloadTokenForEntry(item.Rel, s.role)
	item.IsNew = a.isNew(s, item.Rel)
	item.Hidden = a.isHidden(item.Rel)
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(map[string]any{"file": item})
}

func (a *app) delete(w http.ResponseWriter, r *http.Request, s session) {
	if s.role != "admin" {
		http.Error(w, "read-only user", http.StatusForbidden)
		return
	}
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	rel := cleanRel(r.FormValue("p"))
	if rel == "" {
		http.Error(w, "refuse to delete root", http.StatusBadRequest)
		return
	}
	full, err := a.resolveFor(s, rel)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if err := os.RemoveAll(full); err != nil {
		if r.Header.Get("X-Requested-With") == "XMLHttpRequest" {
			w.Header().Set("Content-Type", "application/json; charset=utf-8")
			w.WriteHeader(http.StatusInternalServerError)
			_ = json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
			return
		}
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if err := a.clearTypeOverrideTree(s, rel); err != nil {
		if r.Header.Get("X-Requested-With") == "XMLHttpRequest" {
			w.Header().Set("Content-Type", "application/json; charset=utf-8")
			w.WriteHeader(http.StatusInternalServerError)
			_ = json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
			return
		}
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if err := a.clearHiddenTree(rel); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if r.Header.Get("X-Requested-With") == "XMLHttpRequest" {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		_ = json.NewEncoder(w).Encode(map[string]bool{"ok": true})
		return
	}
	http.Redirect(w, r, listURL(parentRel(rel), r.FormValue("q"), r.FormValue("sort"), r.FormValue("dir")), http.StatusSeeOther)
}
