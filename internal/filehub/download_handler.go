package filehub

import (
	"archive/zip"
	"errors"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
)

func (a *app) download(w http.ResponseWriter, r *http.Request, s session) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	rel, token := downloadRequestPath(r)
	if rel == "" {
		http.NotFound(w, r)
		return
	}
	if token != "" {
		tokenRole := a.validDownloadToken(rel, token)
		if tokenRole == "" && strings.HasSuffix(rel, ".zip") {
			dirRel := strings.TrimSuffix(rel, ".zip")
			tokenRole = a.validDownloadToken(dirRel, token)
			if tokenRole != "" {
				rel = dirRel
			}
		}
		switch tokenRole {
		case "admin":
			s = session{username: a.user, root: a.root, role: "admin"}
		case "normal":
			s = session{username: a.normalUser, root: a.root, role: "normal"}
		case "guest":
			s = a.guestSession()
		case "":
			http.Error(w, "invalid or expired download token", http.StatusForbidden)
			return
		}
	}
	full, err := a.resolveFor(s, rel)
	if err == nil {
		if _, statErr := os.Stat(full); statErr != nil && strings.HasSuffix(rel, ".zip") {
			dirRel := strings.TrimSuffix(rel, ".zip")
			if dirFull, dirErr := a.resolveFor(s, dirRel); dirErr == nil {
				if dirSt, dirStatErr := os.Stat(dirFull); dirStatErr == nil && dirSt.IsDir() {
					rel = dirRel
					full = dirFull
				}
			}
		}
	}
	if err != nil {
		if s.role == "guest" {
			if errors.Is(err, errPathEscapesGuestDirs) {
				downloadAuthRequired(w)
				return
			}
			http.NotFound(w, r)
			return
		}
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if !a.visibleTo(s, rel) {
		if s.role == "guest" {
			downloadAuthRequired(w)
			return
		}
		http.Error(w, "file is hidden", http.StatusForbidden)
		return
	}
	st, err := os.Stat(full)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	if !st.IsDir() {
		w.Header().Set("Content-Disposition", contentDisposition(st.Name()))
		http.ServeFile(w, r, full)
		return
	}

	name := st.Name()
	if rel == "" {
		name = filepath.Base(s.root)
	}
	w.Header().Set("Content-Type", "application/zip")
	w.Header().Set("Content-Disposition", contentDisposition(name+".zip"))
	zw := zip.NewWriter(w)
	defer zw.Close()

	base := filepath.Dir(full)
	err = filepath.WalkDir(full, func(p string, d os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		itemRel, relErr := filepath.Rel(s.root, p)
		if relErr == nil {
			itemRel = filepath.ToSlash(itemRel)
			if itemRel != "." && !a.visibleTo(s, itemRel) {
				if d.IsDir() {
					return filepath.SkipDir
				}
				return nil
			}
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		zipRel, err := filepath.Rel(base, p)
		if err != nil {
			return err
		}
		zipRel = filepath.ToSlash(zipRel)
		if d.IsDir() {
			_, err = zw.Create(zipRel + "/")
			return err
		}
		h, err := zip.FileInfoHeader(info)
		if err != nil {
			return err
		}
		h.Name = zipRel
		h.Method = zip.Deflate
		dst, err := zw.CreateHeader(h)
		if err != nil {
			return err
		}
		src, err := os.Open(p)
		if err != nil {
			return err
		}
		defer src.Close()
		_, err = io.Copy(dst, src)
		return err
	})
	if err != nil {
		log.Printf("zip download %s: %v", full, err)
	}
}

func downloadAuthRequired(w http.ResponseWriter) {
	w.Header().Set("WWW-Authenticate", `Basic realm="filehub"`)
	http.Error(w, "authentication required", http.StatusUnauthorized)
}

func downloadRequestPath(r *http.Request) (string, string) {
	switch {
	case strings.HasPrefix(r.URL.Path, "/download-token/"):
		rest := strings.TrimPrefix(r.URL.Path, "/download-token/")
		token, rel, _ := strings.Cut(rest, "/")
		unescapedToken, err := url.PathUnescape(token)
		if err == nil {
			token = unescapedToken
		}
		unescapedRel, err := url.PathUnescape(rel)
		if err == nil {
			rel = unescapedRel
		}
		return cleanRel(rel), token
	case strings.HasPrefix(r.URL.Path, "/download/"):
		rel := strings.TrimPrefix(r.URL.Path, "/download/")
		unescapedRel, err := url.PathUnescape(rel)
		if err == nil {
			rel = unescapedRel
		}
		return cleanRel(rel), ""
	default:
		return "", ""
	}
}
