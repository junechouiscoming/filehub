package filehub

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"os"
)

func (a *app) index(w http.ResponseWriter, r *http.Request, s session) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	data, filePath, err := a.buildPageData(r, s)
	if err != nil {
		if errors.Is(err, errPathIsFile) {
			st, statErr := os.Stat(filePath)
			if statErr != nil {
				http.NotFound(w, r)
				return
			}
			w.Header().Set("Content-Disposition", contentDisposition(st.Name()))
			http.ServeFile(w, r, filePath)
			return
		}
		if s.role == "guest" && errors.Is(err, errPathEscapesGuestDirs) {
			http.Redirect(w, r, "/", http.StatusSeeOther)
			return
		}
		if errors.Is(err, os.ErrNotExist) {
			http.NotFound(w, r)
			return
		}
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := page.Execute(w, data); err != nil {
		log.Printf("render: %v", err)
	}
}

func (a *app) apiList(w http.ResponseWriter, r *http.Request, s session) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	data, _, err := a.buildPageData(r, s)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			http.NotFound(w, r)
			return
		}
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(data)
}
