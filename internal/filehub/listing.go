package filehub

import (
	"net/http"
	"os"
	"path"
	"sort"
	"strings"
)

func (a *app) buildPageData(r *http.Request, s session) (pageData, string, error) {
	rel := cleanRel(r.URL.Query().Get("p"))
	search := strings.TrimSpace(r.URL.Query().Get("q"))
	sortBy := r.URL.Query().Get("sort")
	sortDir := r.URL.Query().Get("dir")
	if sortBy != "mtime" {
		sortBy = "name"
	}
	if sortDir != "desc" {
		sortDir = "asc"
	}
	pageNum := parsePositiveInt(r.URL.Query().Get("page"), 1)
	pageSize := parsePositiveInt(r.URL.Query().Get("page-size"), 10)
	if pageSize > 200 {
		pageSize = 200
	}
	full, err := a.resolveFor(s, rel)
	if err != nil {
		return pageData{}, "", err
	}
	if !a.visibleTo(s, rel) {
		return pageData{}, full, os.ErrNotExist
	}
	st, err := os.Stat(full)
	if err != nil {
		return pageData{}, full, os.ErrNotExist
	}
	if !st.IsDir() {
		return pageData{}, full, errPathIsFile
	}
	entries, err := a.listEntriesFor(s, rel, full, search)
	if err != nil {
		return pageData{}, full, err
	}
	sort.Slice(entries, func(i, j int) bool {
		if entries[i].IsDir != entries[j].IsDir {
			return entries[i].IsDir
		}
		cmp := 0
		switch sortBy {
		case "mtime":
			if entries[i].ModUnix == entries[j].ModUnix {
				cmp = strings.Compare(strings.ToLower(entries[i].Name), strings.ToLower(entries[j].Name))
			} else if entries[i].ModUnix < entries[j].ModUnix {
				cmp = -1
			} else {
				cmp = 1
			}
		default:
			cmp = strings.Compare(strings.ToLower(entries[i].Name), strings.ToLower(entries[j].Name))
		}
		if sortDir == "desc" {
			return cmp > 0
		}
		return cmp < 0
	})
	total := len(entries)
	totalPages := 1
	if total > 0 {
		totalPages = (total + pageSize - 1) / pageSize
	}
	if pageNum > totalPages {
		pageNum = totalPages
	}
	start := (pageNum - 1) * pageSize
	if start > total {
		start = total
	}
	end := start + pageSize
	if end > total {
		end = total
	}
	entries = entries[start:end]
	return pageData{
		Title:      "FileHub",
		Rel:        rel,
		Parent:     parentRel(rel),
		Username:   s.username,
		Guest:      s.role == "guest",
		Admin:      s.role == "admin",
		Search:     search,
		Sort:       sortBy,
		Dir:        sortDir,
		Page:       pageNum,
		PageSize:   pageSize,
		Total:      total,
		TotalPages: totalPages,
		HasPrev:    pageNum > 1,
		HasNext:    pageNum < totalPages,
		PrevPage:   pageNum - 1,
		NextPage:   pageNum + 1,
		Entries:    entries,
		Crumbs:     crumbs(rel),
		MaxUpload:  humanBytes(a.maxUpload),
		AllowMkdir: a.allowMkdir && s.role == "admin",
	}, full, nil
}

func (a *app) listEntriesFor(s session, rel, full, search string) ([]entry, error) {
	if s.role == "guest" && cleanRel(rel) == "" {
		return a.listGuestRootEntries(search), nil
	}
	items, err := os.ReadDir(full)
	if err != nil {
		return nil, err
	}
	entries := make([]entry, 0, len(items))
	for _, item := range items {
		info, err := item.Info()
		if err != nil {
			continue
		}
		childRel := joinRel(rel, item.Name())
		if !a.visibleTo(s, childRel) {
			continue
		}
		if search != "" && !strings.Contains(strings.ToLower(item.Name()), strings.ToLower(search)) {
			continue
		}
		e := entryFromInfo(childRel, info)
		actualRel := childRel
		if s.role == "guest" {
			if mapped, ok := a.guestActualRel(childRel); ok {
				actualRel = mapped
			}
		}
		a.applyTypeOverride(s, &e)
		e.DownloadToken = a.downloadTokenForEntry(e.Rel, s.role)
		e.IsNew = a.isNewEntry(s, actualRel, e.IsDir)
		e.Hidden = a.isHidden(actualRel)
		entries = append(entries, e)
	}
	return entries, nil
}

func (a *app) listGuestRootEntries(search string) []entry {
	entries := make([]entry, 0, len(a.guestDirs))
	seen := make(map[string]bool)
	for _, dir := range a.guestDirs {
		name := path.Base(dir)
		if name == "." || name == "/" || name == "" || seen[name] {
			continue
		}
		seen[name] = true
		if search != "" && !strings.Contains(strings.ToLower(name), strings.ToLower(search)) {
			continue
		}
		if !a.visibleActualTo(a.guestSession(), dir) {
			continue
		}
		full, err := a.resolveFrom(a.root, dir)
		if err != nil {
			continue
		}
		info, err := os.Stat(full)
		if err != nil {
			continue
		}
		e := entryFromInfo(name, info)
		a.applyTypeOverride(a.guestSession(), &e)
		e.DownloadToken = a.downloadTokenForEntry(e.Rel, "guest")
		e.IsNew = a.isNewEntry(a.guestSession(), dir, e.IsDir)
		e.Hidden = a.isHidden(dir)
		entries = append(entries, e)
	}
	return entries
}
