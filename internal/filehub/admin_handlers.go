package filehub

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

func cleanGuestDirs(dirs []string) []string {
	out := make([]string, 0, len(dirs))
	seen := make(map[string]bool)
	for _, dir := range dirs {
		dir = cleanRel(strings.TrimSpace(dir))
		if dir == "" || seen[dir] {
			continue
		}
		seen[dir] = true
		out = append(out, dir)
	}
	if len(out) == 0 {
		out = append(out, "guest")
	}
	return out
}

func parseGuestDirList(v string) []string {
	v = strings.ReplaceAll(v, "\r\n", "\n")
	v = strings.ReplaceAll(v, "\r", "\n")
	return strings.FieldsFunc(v, func(r rune) bool {
		return r == '\n' || r == ',' || r == '，'
	})
}

func (a *app) admin(w http.ResponseWriter, r *http.Request, s session) {
	if s.role != "admin" {
		http.NotFound(w, r)
		return
	}
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	data := a.adminPageData(s)
	data.Message = r.URL.Query().Get("ok")
	data.Error = r.URL.Query().Get("error")
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := adminPage.Execute(w, data); err != nil {
		log.Printf("render admin: %v", err)
	}
}

func (a *app) adminConfig(w http.ResponseWriter, r *http.Request, s session) {
	if s.role != "admin" {
		http.NotFound(w, r)
		return
	}
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if a.configPath == "" {
		http.Redirect(w, r, "/admin?error="+url.QueryEscape("当前进程不是通过配置文件启动，无法写回配置"), http.StatusSeeOther)
		return
	}
	if err := r.ParseForm(); err != nil {
		http.Redirect(w, r, "/admin?error="+url.QueryEscape("表单解析失败"), http.StatusSeeOther)
		return
	}
	nextMaxUpload := strings.TrimSpace(r.FormValue("max_upload"))
	limit, err := parseBytes(nextMaxUpload)
	if err != nil {
		http.Redirect(w, r, "/admin?error="+url.QueryEscape("上传上限格式错误"), http.StatusSeeOther)
		return
	}
	adminUser := strings.TrimSpace(r.FormValue("admin_user"))
	if adminUser == "" {
		http.Redirect(w, r, "/admin?error="+url.QueryEscape("管理员用户名不能为空"), http.StatusSeeOther)
		return
	}
	guestDirs := cleanGuestDirs(parseGuestDirList(r.FormValue("anonymous_dirs")))
	for _, dir := range guestDirs {
		if err := os.MkdirAll(filepath.Join(a.root, filepath.FromSlash(dir)), 0755); err != nil {
			http.Redirect(w, r, "/admin?error="+url.QueryEscape("访客目录创建失败: "+err.Error()), http.StatusSeeOther)
			return
		}
	}
	a.configMu.Lock()
	a.user = adminUser
	if pass := r.FormValue("admin_pass"); pass != "" {
		a.pass = pass
	}
	a.normalUser = strings.TrimSpace(r.FormValue("normal_user"))
	if pass := r.FormValue("normal_pass"); pass != "" {
		a.normalPass = pass
	}
	a.guestDirs = guestDirs
	a.maxUpload = limit
	a.maxUploadRaw = nextMaxUpload
	a.allowMkdir = r.FormValue("allow_mkdir") == "1"
	cfg := a.currentConfigLocked()
	a.configMu.Unlock()
	if err := saveConfigFile(a.configPath, cfg); err != nil {
		http.Redirect(w, r, "/admin?error="+url.QueryEscape("配置保存失败: "+err.Error()), http.StatusSeeOther)
		return
	}
	http.SetCookie(w, &http.Cookie{
		Name:     "filehub_session",
		Value:    a.sessionCookieValue("admin"),
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   86400,
	})
	http.Redirect(w, r, "/admin?ok="+url.QueryEscape("配置已保存"), http.StatusSeeOther)
}

func (a *app) adminMeta(w http.ResponseWriter, r *http.Request, s session) {
	if s.role != "admin" {
		http.NotFound(w, r)
		return
	}
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	action := r.FormValue("action")
	rel := cleanRel(r.FormValue("p"))
	a.typeMu.Lock()
	switch action {
	case "remove-hidden":
		delete(a.hidden, rel)
	case "remove-type":
		delete(a.typeKinds, "admin:"+rel)
	case "clear-hidden":
		a.hidden = make(map[string]bool)
	case "clear-types":
		for key := range a.typeKinds {
			if strings.HasPrefix(key, "admin:") {
				delete(a.typeKinds, key)
			}
		}
	default:
		a.typeMu.Unlock()
		http.Redirect(w, r, "/admin?error="+url.QueryEscape("未知元数据操作"), http.StatusSeeOther)
		return
	}
	a.typeMu.Unlock()
	if err := a.saveMeta(); err != nil {
		http.Redirect(w, r, "/admin?error="+url.QueryEscape("元数据保存失败: "+err.Error()), http.StatusSeeOther)
		return
	}
	http.Redirect(w, r, "/admin?ok="+url.QueryEscape("元数据已更新"), http.StatusSeeOther)
}

func (a *app) adminPageData(s session) adminData {
	a.configMu.Lock()
	data := adminData{
		Username:      s.username,
		ConfigPath:    a.configPath,
		ConfigLocked:  a.configPath == "",
		Addr:          a.addr,
		Root:          a.root,
		AdminUser:     a.user,
		NormalUser:    a.normalUser,
		AnonymousDirs: strings.Join(a.guestDirs, "\n"),
		MaxUpload:     a.maxUploadRaw,
		AllowMkdir:    a.allowMkdir,
	}
	a.configMu.Unlock()

	a.typeMu.Lock()
	for rel := range a.hidden {
		data.Hidden = append(data.Hidden, rel)
	}
	sort.Strings(data.Hidden)
	for key, kind := range a.typeKinds {
		rel, ok := strings.CutPrefix(key, "admin:")
		if !ok || rel == "" {
			continue
		}
		data.Types = append(data.Types, typeMeta{Path: rel, Kind: kind, Label: fileLabelForKind(kind)})
	}
	sort.Slice(data.Types, func(i, j int) bool { return data.Types[i].Path < data.Types[j].Path })
	a.typeMu.Unlock()
	return data
}

func (a *app) currentConfigLocked() Config {
	return Config{
		ConfigPath:    a.configPath,
		Addr:          a.addr,
		Root:          a.root,
		User:          a.user,
		Pass:          a.pass,
		NormalUser:    a.normalUser,
		NormalPass:    a.normalPass,
		AnonymousDirs: append([]string(nil), a.guestDirs...),
		MaxUpload:     a.maxUploadRaw,
		AllowMkdir:    a.allowMkdir,
	}
}

func saveConfigFile(path string, cfg Config) error {
	if path == "" {
		return errors.New("missing config path")
	}
	b, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	b = append(b, '\n')
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, b, 0600); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}
