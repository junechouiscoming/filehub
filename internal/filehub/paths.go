package filehub

import (
	"errors"
	"path"
	"path/filepath"
	"strings"
)

var (
	errPathIsFile           = errors.New("path is file")
	errPathEscapesGuestDirs = errors.New("path escapes guest directories")
)

func (a *app) resolve(rel string) (string, error) {
	return a.resolveFrom(a.root, rel)
}

func (a *app) resolveFor(s session, rel string) (string, error) {
	rel = cleanRel(rel)
	if s.role == "guest" {
		actualRel, ok := a.guestActualRel(rel)
		if !ok {
			return "", errPathEscapesGuestDirs
		}
		rel = actualRel
	}
	return a.resolveFrom(s.root, rel)
}

func (a *app) resolveFrom(root, rel string) (string, error) {
	rel = cleanRel(rel)
	full := filepath.Join(root, filepath.FromSlash(rel))
	full = filepath.Clean(full)
	if !inside(root, full) {
		return "", errors.New("path escapes root")
	}
	return full, nil
}

func cleanRel(v string) string {
	v = strings.ReplaceAll(v, "\\", "/")
	v = path.Clean("/" + v)
	v = strings.TrimPrefix(v, "/")
	if v == "." {
		return ""
	}
	return v
}

func joinRel(base, name string) string {
	return cleanRel(path.Join(base, name))
}

func parentRel(rel string) string {
	rel = cleanRel(rel)
	if rel == "" {
		return ""
	}
	return cleanRel(path.Dir(rel))
}

func crumbs(rel string) []crumb {
	out := []crumb{{Name: "root", Rel: ""}}
	if rel == "" {
		return out
	}
	parts := strings.Split(rel, "/")
	for i := range parts {
		out = append(out, crumb{
			Name: parts[i],
			Rel:  strings.Join(parts[:i+1], "/"),
		})
	}
	return out
}

func inside(root, p string) bool {
	root = filepath.Clean(root)
	p = filepath.Clean(p)
	if p == root {
		return true
	}
	rel, err := filepath.Rel(root, p)
	return err == nil && rel != "." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) && rel != ".."
}

func (a *app) inGuestDirs(rel string) bool {
	rel = cleanRel(rel)
	for _, dir := range a.guestDirs {
		if rel == dir || strings.HasPrefix(rel, dir+"/") {
			return true
		}
	}
	return false
}

func (a *app) guestActualRel(rel string) (string, bool) {
	rel = cleanRel(rel)
	if rel == "" {
		return "", true
	}
	name, rest, _ := strings.Cut(rel, "/")
	for _, dir := range a.guestDirs {
		if path.Base(dir) != name {
			continue
		}
		if rest == "" {
			return dir, true
		}
		return joinRel(dir, rest), true
	}
	return "", false
}

func (a *app) visibleTo(s session, rel string) bool {
	rel = cleanRel(rel)
	if s.role == "admin" {
		return true
	}
	if s.role == "guest" {
		actualRel, ok := a.guestActualRel(rel)
		if ok {
			return a.visibleActualTo(s, actualRel)
		}
		return a.visibleActualTo(s, rel)
	}
	return a.visibleActualTo(s, rel)
}

func (a *app) visibleActualTo(s session, rel string) bool {
	rel = cleanRel(rel)
	if s.role == "admin" {
		return true
	}
	if s.role == "guest" && !a.inGuestDirs(rel) {
		if rel == "" {
			return true
		}
		return false
	}
	for _, part := range strings.Split(rel, "/") {
		if strings.HasPrefix(part, ".") {
			return false
		}
	}
	return !a.isHidden(rel)
}
