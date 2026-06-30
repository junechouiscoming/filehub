package filehub

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

func (a *app) upload(w http.ResponseWriter, r *http.Request, s session) {
	if s.role != "admin" {
		http.Error(w, "read-only user", http.StatusForbidden)
		return
	}
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	rel := cleanRel(r.URL.Query().Get("dir"))
	destDir, err := a.resolveFor(s, rel)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if st, err := os.Stat(destDir); err != nil || !st.IsDir() {
		http.Error(w, "destination directory not found", http.StatusBadRequest)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, a.maxUpload)
	if err := r.ParseMultipartForm(a.maxUpload); err != nil {
		http.Error(w, "upload failed: "+err.Error(), http.StatusBadRequest)
		return
	}
	files := r.MultipartForm.File["files"]
	if len(files) == 0 {
		http.Error(w, "no files uploaded", http.StatusBadRequest)
		return
	}
	overwrite := r.URL.Query().Get("overwrite") == "1" || r.FormValue("overwrite") == "1"
	if conflicts := uploadConflicts(destDir, files); len(conflicts) > 0 && !overwrite {
		if r.Header.Get("X-Requested-With") == "XMLHttpRequest" {
			w.Header().Set("Content-Type", "application/json; charset=utf-8")
			w.WriteHeader(http.StatusConflict)
			_ = json.NewEncoder(w).Encode(map[string]any{"error": "upload target exists", "conflicts": conflicts})
			return
		}
		http.Error(w, "upload target exists", http.StatusConflict)
		return
	}
	saved := make([]entry, 0, len(files))
	for _, fh := range files {
		item, err := a.saveUpload(destDir, rel, fh)
		if err != nil {
			http.Error(w, "save upload failed: "+err.Error(), http.StatusBadRequest)
			return
		}
		a.markNew(item.Rel)
		item.IsNew = true
		saved = append(saved, item)
	}
	if r.Header.Get("X-Requested-With") == "XMLHttpRequest" {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		if err := json.NewEncoder(w).Encode(map[string]any{"files": saved}); err != nil {
			log.Printf("upload encode response: %v", err)
		}
		return
	}
	http.Redirect(w, r, listURL(rel, "", "", ""), http.StatusSeeOther)
}

func (a *app) checkUpload(w http.ResponseWriter, r *http.Request, s session) {
	if s.role != "admin" {
		http.Error(w, "read-only user", http.StatusForbidden)
		return
	}
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	rel := cleanRel(r.URL.Query().Get("dir"))
	destDir, err := a.resolveFor(s, rel)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if st, err := os.Stat(destDir); err != nil || !st.IsDir() {
		http.Error(w, "destination directory not found", http.StatusBadRequest)
		return
	}
	if err := r.ParseForm(); err != nil {
		http.Error(w, "check upload failed: "+err.Error(), http.StatusBadRequest)
		return
	}
	conflicts := uploadNameConflicts(destDir, r.Form["name"])
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(map[string]any{"conflicts": conflicts})
}

func (a *app) saveUpload(destDir, baseRel string, fh *multipart.FileHeader) (entry, error) {
	relName := cleanRel(fh.Filename)
	if relName == "" {
		return entry{}, errors.New("empty upload filename")
	}
	target := filepath.Join(destDir, filepath.FromSlash(relName))
	target = filepath.Clean(target)
	if !inside(destDir, target) {
		return entry{}, fmt.Errorf("upload path escapes destination: %s", fh.Filename)
	}
	if err := os.MkdirAll(filepath.Dir(target), 0755); err != nil {
		return entry{}, err
	}
	src, err := fh.Open()
	if err != nil {
		return entry{}, err
	}
	defer src.Close()
	dst, err := os.OpenFile(target, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0644)
	if err != nil {
		return entry{}, err
	}
	defer dst.Close()
	if _, err := io.Copy(dst, src); err != nil {
		return entry{}, err
	}
	info, err := os.Stat(target)
	if err != nil {
		return entry{}, err
	}
	e := entryFromInfo(joinRel(baseRel, relName), info)
	e.DownloadToken = a.downloadToken(e.Rel, "admin")
	e.Hidden = a.isHidden(e.Rel)
	return e, nil
}

func uploadConflicts(destDir string, files []*multipart.FileHeader) []string {
	names := make([]string, 0, len(files))
	for _, fh := range files {
		names = append(names, fh.Filename)
	}
	return uploadNameConflicts(destDir, names)
}

func uploadNameConflicts(destDir string, names []string) []string {
	seen := make(map[string]bool)
	conflicts := make([]string, 0)
	for _, name := range names {
		relName := cleanRel(name)
		if relName == "" {
			continue
		}
		target := filepath.Clean(filepath.Join(destDir, filepath.FromSlash(relName)))
		if !inside(destDir, target) {
			continue
		}
		if _, err := os.Stat(target); err == nil {
			name := strings.Split(relName, "/")[0]
			if !seen[name] {
				seen[name] = true
				conflicts = append(conflicts, name)
			}
		}
	}
	return conflicts
}
