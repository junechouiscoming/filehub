package filehub

import (
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

func RunConfig(cfg Config) error {
	if cfg.User == "" {
		return errors.New("missing username: set user in config, -user, or FILEHUB_USER")
	}
	if cfg.PassFile != "" {
		b, err := os.ReadFile(cfg.PassFile)
		if err != nil {
			return fmt.Errorf("read pass file: %w", err)
		}
		cfg.Pass = strings.TrimSpace(string(b))
	}
	if cfg.Pass == "" {
		return errors.New("missing password: set pass in config, -pass, -pass-file, or FILEHUB_PASS")
	}
	if cfg.NormalPassFile != "" {
		b, err := os.ReadFile(cfg.NormalPassFile)
		if err != nil {
			return fmt.Errorf("read normal pass file: %w", err)
		}
		cfg.NormalPass = strings.TrimSpace(string(b))
	}
	if cfg.NormalUser != "" && cfg.NormalPass == "" {
		return errors.New("missing normal password: set normal_pass, -normal-pass, -normal-pass-file, or FILEHUB_NORMAL_PASS")
	}
	limit, err := parseBytes(cfg.MaxUpload)
	if err != nil {
		return fmt.Errorf("invalid max_upload: %w", err)
	}
	absRoot, err := filepath.Abs(cfg.Root)
	if err != nil {
		return fmt.Errorf("resolve root: %w", err)
	}
	if st, err := os.Stat(absRoot); err != nil || !st.IsDir() {
		return fmt.Errorf("root must be an existing directory: %s", absRoot)
	}
	guestDirs := cleanGuestDirs(cfg.AnonymousDirs)
	a := &app{
		addr:         cfg.Addr,
		root:         filepath.Clean(absRoot),
		user:         cfg.User,
		pass:         cfg.Pass,
		normalUser:   cfg.NormalUser,
		normalPass:   cfg.NormalPass,
		guestDirs:    guestDirs,
		configPath:   cfg.ConfigPath,
		cookieKey:    mustRandomKey(),
		maxUpload:    limit,
		maxUploadRaw: cfg.MaxUpload,
		allowMkdir:   cfg.AllowMkdir,
		metaPath:     filepath.Join(filepath.Clean(absRoot), ".filehub-meta.json"),
		newFiles:     make(map[string]timeMarker),
		typeKinds:    make(map[string]string),
		hidden:       make(map[string]bool),
	}
	if err := a.loadMeta(); err != nil {
		return err
	}
	for _, dir := range a.guestDirs {
		if err := os.MkdirAll(filepath.Join(a.root, filepath.FromSlash(dir)), 0755); err != nil {
			return fmt.Errorf("create guest dir: %w", err)
		}
	}

	mux := http.NewServeMux()
	mux.Handle("/assets/", staticHandler())
	mux.HandleFunc("/", a.withSession(a.index))
	mux.HandleFunc("/api/list", a.withSession(a.apiList))
	mux.HandleFunc("/download", a.withSession(a.download))
	mux.HandleFunc("/download/", a.withSession(a.download))
	mux.HandleFunc("/download-token/", a.withSession(a.download))
	mux.HandleFunc("/preview", a.withSession(a.preview))
	mux.HandleFunc("/upload/check", a.withSession(a.checkUpload))
	mux.HandleFunc("/upload", a.withSession(a.upload))
	mux.HandleFunc("/new/clear", a.withSession(a.clearNew))
	mux.HandleFunc("/type", a.withSession(a.setType))
	mux.HandleFunc("/hidden", a.withSession(a.setHidden))
	mux.HandleFunc("/mkdir", a.withSession(a.mkdir))
	mux.HandleFunc("/rename", a.withSession(a.rename))
	mux.HandleFunc("/delete", a.withSession(a.delete))
	mux.HandleFunc("/admin", a.withSession(a.admin))
	mux.HandleFunc("/admin/config", a.withSession(a.adminConfig))
	mux.HandleFunc("/admin/meta", a.withSession(a.adminMeta))
	mux.HandleFunc("/login", a.login)
	mux.HandleFunc("/logout", a.logout)
	mux.HandleFunc("/healthz", a.healthz)

	srv := &http.Server{
		Addr:              cfg.Addr,
		Handler:           logRequests(mux),
		ReadHeaderTimeout: 10 * time.Second,
	}
	log.Printf("filehub listening on %s, root=%s", cfg.Addr, a.root)
	return srv.ListenAndServe()
}

func (a *app) healthz(w http.ResponseWriter, _ *http.Request) {
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("ok\n"))
}

func logRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		log.Printf("%s %s %s %s", r.RemoteAddr, r.Method, r.URL.RequestURI(), time.Since(start).Round(time.Millisecond))
	})
}
