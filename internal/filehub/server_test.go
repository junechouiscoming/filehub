package filehub

import (
	"archive/zip"
	"bytes"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestCleanRel(t *testing.T) {
	tests := map[string]string{
		"":                "",
		".":               "",
		"/":               "",
		"sub/file.txt":    "sub/file.txt",
		"/sub//file.txt":  "sub/file.txt",
		"../secret":       "secret",
		"sub/../../file":  "file",
		`sub\file.txt`:    "sub/file.txt",
		"folder/../other": "other",
	}

	for in, want := range tests {
		if got := cleanRel(in); got != want {
			t.Fatalf("cleanRel(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestResolveStaysInsideRoot(t *testing.T) {
	root := t.TempDir()
	a := &app{root: root}

	if _, err := a.resolve("../outside"); err != nil {
		t.Fatalf("cleaned relative path should stay inside root: %v", err)
	}
	if _, err := a.resolve("/../../outside"); err != nil {
		t.Fatalf("cleaned absolute-like path should stay inside root: %v", err)
	}
}

func TestParseBytes(t *testing.T) {
	tests := map[string]int64{
		"1":    1,
		"1K":   1024,
		"2M":   2 * 1024 * 1024,
		"3GB":  3 * 1024 * 1024 * 1024,
		" 4g ": 4 * 1024 * 1024 * 1024,
	}
	for in, want := range tests {
		got, err := parseBytes(in)
		if err != nil {
			t.Fatalf("parseBytes(%q) unexpected error: %v", in, err)
		}
		if got != want {
			t.Fatalf("parseBytes(%q) = %d, want %d", in, got, want)
		}
	}

	for _, in := range []string{"", "0", "-1", "bad"} {
		if _, err := parseBytes(in); err == nil {
			t.Fatalf("parseBytes(%q) expected error", in)
		}
	}
}

func TestContentDisposition(t *testing.T) {
	got := contentDisposition("report.xlsx")
	want := `attachment; filename="report.xlsx"; filename*=UTF-8''report.xlsx`
	if got != want {
		t.Fatalf("contentDisposition ascii = %q, want %q", got, want)
	}

	got = contentDisposition("报告.xlsx")
	want = `attachment; filename="file.xlsx"; filename*=UTF-8''%E6%8A%A5%E5%91%8A.xlsx`
	if got != want {
		t.Fatalf("contentDisposition unicode = %q, want %q", got, want)
	}
}

func TestDownloadURLIsWgetFriendly(t *testing.T) {
	token := "abc_DEF-123"
	if got := downloadURL("ops-toolbox/k8s/image-tool", "", false); got != "/download/ops-toolbox/k8s/image-tool" {
		t.Fatalf("downloadURL without token = %q", got)
	}
	if got := downloadURL("10_ping_result.txt", token, false); got != "/download-token/"+token+"/10_ping_result.txt" {
		t.Fatalf("downloadURL with token = %q", got)
	}
	if got := downloadURL("bundle", token, true); got != "/download-token/"+token+"/bundle.zip" {
		t.Fatalf("downloadURL directory = %q", got)
	}
	if strings.Contains(downloadURL("a b.txt", token, false), "?") {
		t.Fatal("downloadURL should not use query string")
	}
}

func TestDownloadTokenIsShortAndPathBound(t *testing.T) {
	a := &app{cookieKey: []byte("01234567890123456789012345678901")}
	rel := "ops-toolbox/k8s/a/very/long/path/image-tool"
	token := a.downloadToken(rel, "admin")
	if len(token) > 40 {
		t.Fatalf("download token length = %d, token = %q", len(token), token)
	}
	if got := a.validDownloadToken(rel, token); got != "admin" {
		t.Fatalf("validDownloadToken role = %q", got)
	}
	if got := a.validDownloadToken("ops-toolbox/k8s/other", token); got != "" {
		t.Fatalf("token should be bound to the original path, got role %q", got)
	}
}

func TestSessionCookie(t *testing.T) {
	a := &app{user: "admin", cookieKey: []byte("01234567890123456789012345678901")}
	cookie := a.sessionCookieValue("admin")
	if a.validSessionCookie(cookie) != "admin" {
		t.Fatal("expected generated session cookie to validate")
	}
	if a.validSessionCookie(cookie+"x") != "" {
		t.Fatal("expected modified session cookie to fail")
	}
}

func TestLoginRedirectsToAdminRoot(t *testing.T) {
	a := &app{
		user:      "admin",
		pass:      "secret",
		cookieKey: []byte("01234567890123456789012345678901"),
	}
	req := httptest.NewRequest(http.MethodPost, "/login?p=guest-only", strings.NewReader("username=admin&password=secret"))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec := httptest.NewRecorder()

	a.login(rec, req)

	if rec.Code != http.StatusSeeOther {
		t.Fatalf("login status = %d, want 303", rec.Code)
	}
	if got := rec.Header().Get("Location"); got != "/" {
		t.Fatalf("login redirect = %q, want /", got)
	}
}

func TestSignedDownloadWorksWithoutSessionCookie(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "admin-only.yaml"), []byte("kind: Job\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(root, "guest"), 0755); err != nil {
		t.Fatal(err)
	}

	a := &app{
		root:      root,
		user:      "admin",
		guestDirs: []string{"guest"},
		cookieKey: []byte("01234567890123456789012345678901"),
	}
	token := a.downloadToken("admin-only.yaml", "admin")
	req := httptest.NewRequest(http.MethodGet, downloadURL("admin-only.yaml", token, false), nil)
	rec := httptest.NewRecorder()

	a.withSession(a.download)(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("signed download status = %d, body = %q", rec.Code, rec.Body.String())
	}
	if got := rec.Body.String(); got != "kind: Job\n" {
		t.Fatalf("signed download body = %q", got)
	}
}

func TestAuthenticatedDownloadWorksWithoutToken(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "admin-only.yaml"), []byte("kind: Job\n"), 0644); err != nil {
		t.Fatal(err)
	}
	a := &app{
		root:       root,
		user:       "admin",
		pass:       "secret",
		normalUser: "user",
		normalPass: "user-secret",
		cookieKey:  []byte("01234567890123456789012345678901"),
	}

	req := httptest.NewRequest(http.MethodGet, downloadURL("admin-only.yaml", "", false), nil)
	req.SetBasicAuth("admin", "secret")
	rec := httptest.NewRecorder()
	a.withSession(a.download)(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("basic auth admin download status = %d, body = %q", rec.Code, rec.Body.String())
	}

	req = httptest.NewRequest(http.MethodGet, downloadURL("admin-only.yaml", "", false), nil)
	req.AddCookie(&http.Cookie{Name: "filehub_session", Value: a.sessionCookieValue("normal")})
	rec = httptest.NewRecorder()
	a.withSession(a.download)(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("normal cookie download status = %d, body = %q", rec.Code, rec.Body.String())
	}
}

func TestNoTokenDownloadChallengesGuestBeforeBasicAuthRetry(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "admin-only.yaml"), []byte("kind: Job\n"), 0644); err != nil {
		t.Fatal(err)
	}
	a := &app{
		root:      root,
		user:      "admin",
		pass:      "secret",
		guestDirs: cleanGuestDirs([]string{"anonymous"}),
		cookieKey: []byte("01234567890123456789012345678901"),
	}

	req := httptest.NewRequest(http.MethodGet, downloadURL("admin-only.yaml", "", false), nil)
	rec := httptest.NewRecorder()
	a.withSession(a.download)(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("guest no-token download status = %d, want 401", rec.Code)
	}
	if got := rec.Header().Get("WWW-Authenticate"); !strings.Contains(got, "Basic") {
		t.Fatalf("WWW-Authenticate = %q, want Basic challenge", got)
	}
}

func TestOldQueryDownloadURLIsNotSupported(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "file.txt"), []byte("hello\n"), 0644); err != nil {
		t.Fatal(err)
	}
	a := &app{
		root:      root,
		user:      "admin",
		cookieKey: []byte("01234567890123456789012345678901"),
	}
	token := a.downloadToken("file.txt", "admin")
	req := httptest.NewRequest(http.MethodGet, "/download?p=file.txt&t="+token, nil)
	rec := httptest.NewRecorder()

	a.withSession(a.download)(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("old query download status = %d, want 404", rec.Code)
	}
}

func TestSignedGuestDownloadUsesGuestRoot(t *testing.T) {
	root := t.TempDir()
	if err := os.Mkdir(filepath.Join(root, "guest"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "guest", "guest-file.yaml"), []byte("kind: Guest\n"), 0644); err != nil {
		t.Fatal(err)
	}

	a := &app{
		root:      root,
		user:      "admin",
		guestDirs: []string{"guest"},
		cookieKey: []byte("01234567890123456789012345678901"),
	}
	token := a.downloadToken("guest/guest-file.yaml", "guest")
	req := httptest.NewRequest(http.MethodGet, downloadURL("guest/guest-file.yaml", token, false), nil)
	rec := httptest.NewRecorder()

	a.withSession(a.download)(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("signed guest download status = %d, body = %q", rec.Code, rec.Body.String())
	}
	if got := rec.Body.String(); got != "kind: Guest\n" {
		t.Fatalf("signed guest download body = %q", got)
	}
}

func TestGuestDownloadWithoutTokenStaysInGuestRoot(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "admin-only.yaml"), []byte("kind: Job\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(root, "guest"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "guest", "public.yaml"), []byte("kind: Guest\n"), 0644); err != nil {
		t.Fatal(err)
	}

	a := &app{
		root:      root,
		user:      "admin",
		guestDirs: []string{"guest"},
		cookieKey: []byte("01234567890123456789012345678901"),
	}
	req := httptest.NewRequest(http.MethodGet, downloadURL("guest/public.yaml", "", false), nil)
	rec := httptest.NewRecorder()

	a.withSession(a.download)(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("guest download without token status = %d, body = %q", rec.Code, rec.Body.String())
	}
	if got := rec.Body.String(); got != "kind: Guest\n" {
		t.Fatalf("guest download without token body = %q", got)
	}

	req = httptest.NewRequest(http.MethodGet, downloadURL("admin-only.yaml", "", false), nil)
	rec = httptest.NewRecorder()
	a.withSession(a.download)(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("guest download outside guest root status = %d, want 401", rec.Code)
	}
}

func TestDirectoryDownloadKeepsOuterDirectory(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "bundle", "nested"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "bundle", "nested", "file.txt"), []byte("hello\n"), 0644); err != nil {
		t.Fatal(err)
	}

	a := &app{
		root:      root,
		user:      "admin",
		cookieKey: []byte("01234567890123456789012345678901"),
	}
	token := a.downloadToken("bundle", "admin")
	req := httptest.NewRequest(http.MethodGet, downloadURL("bundle", token, true), nil)
	req.AddCookie(&http.Cookie{Name: "filehub_session", Value: a.sessionCookieValue("admin")})
	rec := httptest.NewRecorder()

	a.withSession(a.download)(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("directory download status = %d, body = %q", rec.Code, rec.Body.String())
	}
	zr, err := zip.NewReader(bytes.NewReader(rec.Body.Bytes()), int64(rec.Body.Len()))
	if err != nil {
		t.Fatal(err)
	}
	names := make(map[string]bool)
	for _, f := range zr.File {
		names[f.Name] = true
	}
	if !names["bundle/"] || !names["bundle/nested/"] || !names["bundle/nested/file.txt"] {
		t.Fatalf("zip names missing outer directory: %+v", names)
	}
}

func TestUploadRequiresOverwriteForExistingName(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "same.txt"), []byte("old"), 0644); err != nil {
		t.Fatal(err)
	}
	a := &app{
		root:      root,
		user:      "admin",
		cookieKey: []byte("01234567890123456789012345678901"),
		maxUpload: 1 << 20,
	}

	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)
	part, err := writer.CreateFormFile("files", "same.txt")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := part.Write([]byte("new")); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodPost, "/upload?dir=", body)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	req.Header.Set("X-Requested-With", "XMLHttpRequest")
	req.AddCookie(&http.Cookie{Name: "filehub_session", Value: a.sessionCookieValue("admin")})
	rec := httptest.NewRecorder()

	a.withSession(a.upload)(rec, req)

	if rec.Code != http.StatusConflict {
		t.Fatalf("upload existing status = %d, want 409", rec.Code)
	}
	if got, _ := os.ReadFile(filepath.Join(root, "same.txt")); string(got) != "old" {
		t.Fatalf("file overwritten without confirmation: %q", got)
	}
}

func TestNewMarksAreScopedAndSharedInMemory(t *testing.T) {
	a := &app{guestDirs: []string{"guest"}}
	a.markNew("root-file.txt")
	if !a.isNew(session{root: "/tmp"}, "root-file.txt") {
		t.Fatal("admin new mark should be visible to another admin session")
	}
	if a.isNew(session{root: "/tmp", role: "guest"}, "root-file.txt") {
		t.Fatal("admin root new mark should not appear in guest scope")
	}
	a.markNew("guest/shared.txt")
	if !a.isNew(session{root: "/tmp", role: "guest"}, "guest/shared.txt") {
		t.Fatal("admin upload under guest dir should appear in guest scope")
	}
}

func TestDirectoryShowsNewWhenDescendantIsNew(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "parent", "child"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "parent", "child", "file.txt"), []byte("hello"), 0644); err != nil {
		t.Fatal(err)
	}
	a := &app{
		root:     root,
		newFiles: make(map[string]timeMarker),
	}
	a.markNew("parent/child/file.txt")

	entries, err := a.listEntriesFor(session{root: root, role: "admin"}, "", root, "")
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 || entries[0].Rel != "parent" {
		t.Fatalf("entries = %#v, want parent directory", entries)
	}
	if !entries[0].IsNew {
		t.Fatal("parent directory should show new when a descendant file is new")
	}
}

func TestGuestDirectoryShowsNewWhenDescendantIsNew(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "anonymous", "ops-toolbox", "k8s"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "anonymous", "ops-toolbox", "k8s", "image-tool"), []byte("hello"), 0644); err != nil {
		t.Fatal(err)
	}
	a := &app{
		root:      root,
		guestDirs: cleanGuestDirs([]string{"anonymous/ops-toolbox"}),
		newFiles:  make(map[string]timeMarker),
	}
	a.markNew("anonymous/ops-toolbox/k8s/image-tool")

	entries := a.listGuestRootEntries("")
	if len(entries) != 1 || entries[0].Rel != "ops-toolbox" {
		t.Fatalf("guest root entries = %#v, want ops-toolbox directory", entries)
	}
	if !entries[0].IsNew {
		t.Fatal("guest virtual directory should show new when a descendant file is new")
	}
}

func TestGuestClearNewVirtualPathClearsDirectoryBadge(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "anonymous", "ops-toolbox", "k8s"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "anonymous", "ops-toolbox", "k8s", "image-tool"), []byte("hello"), 0644); err != nil {
		t.Fatal(err)
	}
	a := &app{
		root:      root,
		guestDirs: cleanGuestDirs([]string{"anonymous/ops-toolbox"}),
		newFiles:  make(map[string]timeMarker),
	}
	a.markNew("anonymous/ops-toolbox/k8s/image-tool")
	a.clearNewMark(a.guestSession(), "ops-toolbox/k8s/image-tool")

	entries := a.listGuestRootEntries("")
	if len(entries) != 1 || entries[0].Rel != "ops-toolbox" {
		t.Fatalf("guest root entries = %#v, want ops-toolbox directory", entries)
	}
	if entries[0].IsNew {
		t.Fatal("guest virtual directory should stop showing new after descendant virtual path is cleared")
	}
}

func TestRenameFile(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "old.txt"), []byte("hello"), 0644); err != nil {
		t.Fatal(err)
	}
	a := &app{
		root:      root,
		user:      "admin",
		cookieKey: []byte("01234567890123456789012345678901"),
		newFiles:  make(map[string]timeMarker),
	}

	req := httptest.NewRequest(http.MethodPost, "/rename", strings.NewReader("p=old.txt&name=new.txt"))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.AddCookie(&http.Cookie{Name: "filehub_session", Value: a.sessionCookieValue("admin")})
	rec := httptest.NewRecorder()

	a.withSession(a.rename)(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("rename status = %d, body = %q", rec.Code, rec.Body.String())
	}
	if _, err := os.Stat(filepath.Join(root, "old.txt")); !os.IsNotExist(err) {
		t.Fatalf("old path still exists or unexpected stat error: %v", err)
	}
	if got, err := os.ReadFile(filepath.Join(root, "new.txt")); err != nil || string(got) != "hello" {
		t.Fatalf("new path content = %q, err = %v", got, err)
	}
}

func TestGuestCannotRename(t *testing.T) {
	root := t.TempDir()
	if err := os.Mkdir(filepath.Join(root, "guest"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "guest", "old.txt"), []byte("hello"), 0644); err != nil {
		t.Fatal(err)
	}
	a := &app{
		root:      root,
		user:      "admin",
		guestDirs: []string{"guest"},
		cookieKey: []byte("01234567890123456789012345678901"),
	}

	req := httptest.NewRequest(http.MethodPost, "/rename", strings.NewReader("p=old.txt&name=new.txt"))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec := httptest.NewRecorder()

	a.withSession(a.rename)(rec, req)

	if rec.Code != http.StatusForbidden {
		t.Fatalf("guest rename status = %d, want 403", rec.Code)
	}
}

func TestSetTypeOverride(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "job.txt"), []byte("echo hi\n"), 0644); err != nil {
		t.Fatal(err)
	}
	a := &app{
		root:      root,
		user:      "admin",
		cookieKey: []byte("01234567890123456789012345678901"),
		metaPath:  filepath.Join(root, ".filehub-meta.json"),
		typeKinds: make(map[string]string),
	}

	req := httptest.NewRequest(http.MethodPost, "/type", strings.NewReader("p=job.txt&kind=bash"))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.AddCookie(&http.Cookie{Name: "filehub_session", Value: a.sessionCookieValue("admin")})
	rec := httptest.NewRecorder()

	a.withSession(a.setType)(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("set type status = %d, body = %q", rec.Code, rec.Body.String())
	}
	if got := a.typeOverride(session{root: root}, "job.txt"); got != "bash" {
		t.Fatalf("type override = %q, want bash", got)
	}
	b, err := os.ReadFile(filepath.Join(root, ".filehub-meta.json"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(b), `"job.txt": "bash"`) {
		t.Fatalf("metadata did not persist override: %s", b)
	}
	reloaded := &app{metaPath: filepath.Join(root, ".filehub-meta.json")}
	if err := reloaded.loadMeta(); err != nil {
		t.Fatal(err)
	}
	if got := reloaded.typeOverride(session{root: root}, "job.txt"); got != "bash" {
		t.Fatalf("reloaded type override = %q, want bash", got)
	}
}

func TestGuestCannotSetType(t *testing.T) {
	a := &app{}
	req := httptest.NewRequest(http.MethodPost, "/type", strings.NewReader("p=file.txt&kind=bash"))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec := httptest.NewRecorder()

	a.withSession(a.setType)(rec, req)

	if rec.Code != http.StatusForbidden {
		t.Fatalf("guest set type status = %d, want 403", rec.Code)
	}
}

func TestCannotSetDirectoryType(t *testing.T) {
	root := t.TempDir()
	if err := os.Mkdir(filepath.Join(root, "folder"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "file.txt"), []byte("hello"), 0644); err != nil {
		t.Fatal(err)
	}
	a := &app{
		root:      root,
		user:      "admin",
		cookieKey: []byte("01234567890123456789012345678901"),
		metaPath:  filepath.Join(root, ".filehub-meta.json"),
		typeKinds: make(map[string]string),
	}

	req := httptest.NewRequest(http.MethodPost, "/type", strings.NewReader("p=folder&kind=file"))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.AddCookie(&http.Cookie{Name: "filehub_session", Value: a.sessionCookieValue("admin")})
	rec := httptest.NewRecorder()
	a.withSession(a.setType)(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("directory set type status = %d, want 400", rec.Code)
	}

	req = httptest.NewRequest(http.MethodPost, "/type", strings.NewReader("p=file.txt&kind=dir"))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.AddCookie(&http.Cookie{Name: "filehub_session", Value: a.sessionCookieValue("admin")})
	rec = httptest.NewRecorder()
	a.withSession(a.setType)(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("file set dir type status = %d, want 400", rec.Code)
	}
}

func TestHiddenFilesAreFilteredAndDownloadDenied(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "public.txt"), []byte("public"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "secret.txt"), []byte("secret"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, ".filehub-meta.json"), []byte("{}"), 0644); err != nil {
		t.Fatal(err)
	}
	a := &app{
		root:       root,
		user:       "admin",
		normalUser: "user",
		cookieKey:  []byte("01234567890123456789012345678901"),
		metaPath:   filepath.Join(root, ".filehub-meta.json"),
		hidden:     map[string]bool{"secret.txt": true},
		typeKinds:  make(map[string]string),
	}

	req := httptest.NewRequest(http.MethodGet, "/api/list", nil)
	rec := httptest.NewRecorder()
	a.apiList(rec, req, session{username: "user", root: root, role: "normal"})
	if rec.Code != http.StatusOK {
		t.Fatalf("list status = %d, body = %q", rec.Code, rec.Body.String())
	}
	body := rec.Body.String()
	if strings.Contains(body, "secret.txt") || strings.Contains(body, ".filehub-meta.json") {
		t.Fatalf("normal list leaked hidden files: %s", body)
	}
	if !strings.Contains(body, "public.txt") {
		t.Fatalf("normal list missing public file: %s", body)
	}

	req = httptest.NewRequest(http.MethodGet, downloadURL("secret.txt", "", false), nil)
	rec = httptest.NewRecorder()
	a.download(rec, req, session{username: "user", root: root, role: "normal"})
	if rec.Code != http.StatusForbidden {
		t.Fatalf("hidden download status = %d, want 403", rec.Code)
	}
}

func TestSetHiddenPersists(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "secret.txt"), []byte("secret"), 0644); err != nil {
		t.Fatal(err)
	}
	a := &app{
		root:      root,
		user:      "admin",
		cookieKey: []byte("01234567890123456789012345678901"),
		metaPath:  filepath.Join(root, ".filehub-meta.json"),
		hidden:    make(map[string]bool),
		typeKinds: make(map[string]string),
	}
	req := httptest.NewRequest(http.MethodPost, "/hidden", strings.NewReader("p=secret.txt&hidden=1"))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.AddCookie(&http.Cookie{Name: "filehub_session", Value: a.sessionCookieValue("admin")})
	rec := httptest.NewRecorder()

	a.withSession(a.setHidden)(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("set hidden status = %d, body = %q", rec.Code, rec.Body.String())
	}
	b, err := os.ReadFile(filepath.Join(root, ".filehub-meta.json"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(b), `"hidden":`) || !strings.Contains(string(b), `"secret.txt"`) {
		t.Fatalf("metadata did not persist hidden flag: %s", b)
	}
}

func TestListURL(t *testing.T) {
	got := listURL("sub dir", "xlsx", "mtime", "desc")
	want := "/?dir=desc&p=sub+dir&q=xlsx&sort=mtime"
	if got != want {
		t.Fatalf("listURL = %q, want %q", got, want)
	}
	if got := listURL("", "", "name", "asc"); got != "/" {
		t.Fatalf("default listURL = %q, want /", got)
	}
}

func TestLoadConfig(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	if err := os.WriteFile(path, []byte(`{
		"addr": ":9090",
		"root": "/data/share",
		"user": "alice",
		"pass": "secret",
		"anonymous_dirs": ["public", "anonymous/apps"],
		"max_upload": "1G",
		"allow_mkdir": false
	}`), 0644); err != nil {
		t.Fatal(err)
	}

	cfg, err := LoadConfig(path)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Addr != ":9090" || cfg.Root != "/data/share" || cfg.User != "alice" || cfg.Pass != "secret" {
		t.Fatalf("unexpected config: %+v", cfg)
	}
	if !reflect.DeepEqual(cfg.AnonymousDirs, []string{"public", "anonymous/apps"}) || cfg.AllowMkdir {
		t.Fatalf("unexpected guest/allow_mkdir config: %+v", cfg)
	}
}

func TestParseGuestDirListTrimsWindowsNewlines(t *testing.T) {
	got := cleanGuestDirs(parseGuestDirList("guest\r\nguest-new\r\nlogs, data，tmp\r\nanonymous/apps"))
	want := []string{"guest", "guest-new", "logs", "data", "tmp", "anonymous/apps"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("guest dirs = %#v, want %#v", got, want)
	}
}

func TestGuestDirsSupportNestedRelativeDirs(t *testing.T) {
	a := &app{guestDirs: cleanGuestDirs([]string{"anonymous/apps"})}
	if !a.inGuestDirs("anonymous/apps") {
		t.Fatal("nested guest dir should expose configured directory")
	}
	if !a.inGuestDirs("anonymous/apps/readme.md") {
		t.Fatal("nested guest dir should include descendants")
	}
	if a.inGuestDirs("anonymous/appstore/readme.md") {
		t.Fatal("nested guest dir should not match sibling prefix")
	}
	if a.visibleTo(a.guestSession(), "anonymous") {
		t.Fatal("guest should not see real parent directory")
	}
	actual, ok := a.guestActualRel("apps/readme.md")
	if !ok || actual != "anonymous/apps/readme.md" {
		t.Fatalf("guest virtual path maps to %q ok=%v, want anonymous/apps/readme.md", actual, ok)
	}
}

func TestGuestRootShowsVirtualConfiguredDirs(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "anonymous", "apps"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(root, "anonymous", "files"), 0755); err != nil {
		t.Fatal(err)
	}
	a := &app{
		root:      root,
		guestDirs: cleanGuestDirs([]string{"anonymous/apps", "anonymous/files"}),
		cookieKey: []byte("01234567890123456789012345678901"),
	}
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	data, _, err := a.buildPageData(req, a.guestSession())
	if err != nil {
		t.Fatal(err)
	}
	got := make([]string, 0, len(data.Entries))
	for _, e := range data.Entries {
		got = append(got, e.Rel)
	}
	want := []string{"apps", "files"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("guest root entries = %#v, want %#v", got, want)
	}
}

func TestGuestEntriesDoNotIncludeDownloadToken(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "anonymous", "apps"), 0755); err != nil {
		t.Fatal(err)
	}
	a := &app{
		root:      root,
		guestDirs: cleanGuestDirs([]string{"anonymous/apps"}),
		cookieKey: []byte("01234567890123456789012345678901"),
	}

	entries := a.listGuestRootEntries("")

	if len(entries) != 1 {
		t.Fatalf("guest entries = %d, want 1", len(entries))
	}
	if entries[0].DownloadToken != "" {
		t.Fatalf("guest download token = %q, want empty", entries[0].DownloadToken)
	}
	if got := downloadURL(entries[0].Rel, entries[0].DownloadToken, entries[0].IsDir); got != "/download/apps.zip" {
		t.Fatalf("guest download url = %q, want /download/apps.zip", got)
	}
}

func TestGuestRealAnonymousPathRedirectsHome(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "anonymous", "ops-toolbox", "k8s"), 0755); err != nil {
		t.Fatal(err)
	}
	a := &app{
		root:      root,
		guestDirs: cleanGuestDirs([]string{"anonymous/ops-toolbox"}),
	}
	req := httptest.NewRequest(http.MethodGet, "/?p=anonymous%2Fops-toolbox%2Fk8s", nil)
	rec := httptest.NewRecorder()

	a.index(rec, req, a.guestSession())

	if rec.Code != http.StatusSeeOther {
		t.Fatalf("guest real anonymous path status = %d, want 303", rec.Code)
	}
	if got := rec.Header().Get("Location"); got != "/" {
		t.Fatalf("redirect location = %q, want /", got)
	}
}

func TestGuestListUsesAdminTypeOverrideForActualPath(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "anonymous", "ops-toolbox", "k8s"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "anonymous", "ops-toolbox", "k8s", "image-tool"), []byte("echo hi\n"), 0644); err != nil {
		t.Fatal(err)
	}
	a := &app{
		root:      root,
		guestDirs: cleanGuestDirs([]string{"anonymous/ops-toolbox"}),
		typeKinds: map[string]string{"admin:anonymous/ops-toolbox/k8s/image-tool": "bash"},
	}

	entries, err := a.listEntriesFor(a.guestSession(), "ops-toolbox/k8s", filepath.Join(root, "anonymous", "ops-toolbox", "k8s"), "")
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 {
		t.Fatalf("guest entries = %d, want 1", len(entries))
	}
	if entries[0].Kind != "bash" || entries[0].Label != "Bash" {
		t.Fatalf("guest type override = kind %q label %q, want Bash", entries[0].Kind, entries[0].Label)
	}
}

func TestPreviewContent(t *testing.T) {
	lang, content, ok := previewContent("config.json", []byte(`{"b":1,"a":[2]}`))
	if !ok || lang != "json" || !strings.Contains(content, "\n  \"b\": 1") {
		t.Fatalf("json preview = lang:%q ok:%v content:%q", lang, ok, content)
	}

	lang, content, ok = previewContent("main.go", []byte("package main\nfunc main(){println(\"x\")}\n"))
	if !ok || lang != "go" || !strings.Contains(content, "func main()") {
		t.Fatalf("go preview = lang:%q ok:%v content:%q", lang, ok, content)
	}

	lang, content, ok = previewContent("script.sh", []byte("echo hi\n"))
	if !ok || lang != "bash" || content != "echo hi\n" {
		t.Fatalf("bash preview = lang:%q ok:%v content:%q", lang, ok, content)
	}

	lang, content, ok = previewContent("README.md", []byte("# Title\n"))
	if !ok || lang != "markdown" || content != "# Title\n" {
		t.Fatalf("markdown preview = lang:%q ok:%v content:%q", lang, ok, content)
	}

	lang, content, ok = previewContent("error.log", []byte("failed\n"))
	if !ok || lang != "log" || content != "failed\n" {
		t.Fatalf("log preview = lang:%q ok:%v content:%q", lang, ok, content)
	}
}

func TestPreviewUsesTypeOverride(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "script.txt"), []byte("print('hi')\n"), 0644); err != nil {
		t.Fatal(err)
	}
	a := &app{
		root:      root,
		user:      "admin",
		cookieKey: []byte("01234567890123456789012345678901"),
		typeKinds: map[string]string{"admin:script.txt": "python"},
	}
	req := httptest.NewRequest(http.MethodGet, "/preview?p=script.txt", nil)
	req.AddCookie(&http.Cookie{Name: "filehub_session", Value: a.sessionCookieValue("admin")})
	rec := httptest.NewRecorder()

	a.withSession(a.preview)(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("preview status = %d, body = %q", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), `"language":"python"`) {
		t.Fatalf("preview did not use override: %s", rec.Body.String())
	}
}
