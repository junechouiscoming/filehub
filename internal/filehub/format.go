package filehub

import (
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

func listURL(rel, search, sortBy, sortDir string) string {
	v := url.Values{}
	if rel != "" {
		v.Set("p", cleanRel(rel))
	}
	if search != "" {
		v.Set("q", search)
	}
	if sortBy != "" && sortBy != "name" {
		v.Set("sort", sortBy)
	}
	if sortDir != "" && sortDir != "asc" {
		v.Set("dir", sortDir)
	}
	if len(v) == 0 {
		return "/"
	}
	return "/?" + v.Encode()
}

func sortURL(rel, search, currentSort, currentDir, nextSort string) string {
	nextDir := "asc"
	if currentSort == nextSort && currentDir == "asc" {
		nextDir = "desc"
	}
	return listURL(rel, search, nextSort, nextDir)
}

func pageURL(rel, search, sortBy, sortDir string, pageNum, pageSize int) string {
	v := url.Values{}
	if rel != "" {
		v.Set("p", cleanRel(rel))
	}
	if search != "" {
		v.Set("q", search)
	}
	if sortBy != "" && sortBy != "name" {
		v.Set("sort", sortBy)
	}
	if sortDir != "" && sortDir != "asc" {
		v.Set("dir", sortDir)
	}
	if pageNum > 1 {
		v.Set("page", strconv.Itoa(pageNum))
	}
	if pageSize > 0 && pageSize != 10 {
		v.Set("page-size", strconv.Itoa(pageSize))
	}
	if len(v) == 0 {
		return "/"
	}
	return "/?" + v.Encode()
}

func parsePositiveInt(v string, fallback int) int {
	n, err := strconv.Atoi(strings.TrimSpace(v))
	if err != nil || n <= 0 {
		return fallback
	}
	return n
}

func contentDisposition(filename string) string {
	clean := strings.NewReplacer("\\", "_", `"`, "_", "\r", "_", "\n", "_").Replace(filename)
	return `attachment; filename="` + asciiFilename(clean) + `"; filename*=UTF-8''` + url.PathEscape(clean)
}

func downloadURL(rel, token string, isDir bool) string {
	rel = escapeRelPath(rel)
	if isDir {
		rel += ".zip"
	}
	if token != "" {
		return "/download-token/" + url.PathEscape(token) + "/" + rel
	}
	return "/download/" + rel
}

func escapeRelPath(rel string) string {
	rel = cleanRel(rel)
	if rel == "" {
		return ""
	}
	parts := strings.Split(rel, "/")
	for i, part := range parts {
		parts[i] = url.PathEscape(part)
	}
	return strings.Join(parts, "/")
}

func asciiFilename(filename string) string {
	var b strings.Builder
	for _, r := range filename {
		if r >= 0x20 && r <= 0x7e && r != '"' && r != '\\' {
			b.WriteRune(r)
			continue
		}
		b.WriteByte('_')
	}
	out := strings.Trim(b.String(), " ._")
	if out == "" {
		return "file"
	}
	if strings.HasPrefix(out, ".") {
		return "file" + out
	}
	if !strings.Contains(out, ".") {
		ext := asciiExtension(filepath.Ext(filename))
		if ext != "" && out == strings.TrimPrefix(ext, ".") {
			return "file" + ext
		}
	}
	return out
}

func asciiExtension(ext string) string {
	if ext == "" {
		return ""
	}
	var b strings.Builder
	for _, r := range ext {
		if r >= 0x20 && r <= 0x7e && r != '"' && r != '\\' {
			b.WriteRune(r)
		}
	}
	out := b.String()
	if !strings.HasPrefix(out, ".") || len(out) == 1 {
		return ""
	}
	return out
}

func parseBytes(v string) (int64, error) {
	v = strings.TrimSpace(strings.ToUpper(v))
	if v == "" {
		return 0, errors.New("empty size")
	}
	mult := int64(1)
	for _, suffix := range []struct {
		s string
		m int64
	}{
		{"KB", 1024}, {"K", 1024},
		{"MB", 1024 * 1024}, {"M", 1024 * 1024},
		{"GB", 1024 * 1024 * 1024}, {"G", 1024 * 1024 * 1024},
	} {
		if strings.HasSuffix(v, suffix.s) {
			mult = suffix.m
			v = strings.TrimSuffix(v, suffix.s)
			break
		}
	}
	n, err := strconv.ParseInt(strings.TrimSpace(v), 10, 64)
	if err != nil {
		return 0, err
	}
	if n <= 0 {
		return 0, errors.New("size must be positive")
	}
	return n * mult, nil
}

func humanBytes(n int64) string {
	units := []string{"B", "KiB", "MiB", "GiB", "TiB"}
	f := float64(n)
	i := 0
	for f >= 1024 && i < len(units)-1 {
		f /= 1024
		i++
	}
	if i == 0 {
		return fmt.Sprintf("%d %s", n, units[i])
	}
	return fmt.Sprintf("%.1f %s", f, units[i])
}

func splitNameMiddle(name string) (string, string) {
	runes := []rune(name)
	if len(runes) <= 18 {
		return name, ""
	}
	ext := filepath.Ext(name)
	extRunes := []rune(ext)
	if ext != "" && len(extRunes) <= 10 && len(runes) > len(extRunes)+8 {
		return string(runes[:len(runes)-len(extRunes)]), ext
	}
	keep := 8
	if len(runes) < keep {
		keep = len(runes)
	}
	return string(runes[:len(runes)-keep]), string(runes[len(runes)-keep:])
}

func nameStart(name string) string {
	start, _ := splitNameMiddle(name)
	return start
}

func nameEnd(name string) string {
	_, end := splitNameMiddle(name)
	return end
}

func getenv(k, fallback string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return fallback
}
