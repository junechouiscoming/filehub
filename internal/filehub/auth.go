package filehub

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"
)

const anonymousUser = "anonymous"

func (a *app) withSession(next func(http.ResponseWriter, *http.Request, session)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if c, err := r.Cookie("filehub_session"); err == nil {
			if role := a.validSessionCookie(c.Value); role != "" {
				username := a.user
				if role == "normal" {
					username = a.normalUser
				}
				next(w, r, session{username: username, root: a.root, role: role})
				return
			}
		}
		if u, p, ok := r.BasicAuth(); ok {
			if sameSecret(u, a.user) && sameSecret(p, a.pass) {
				next(w, r, session{username: u, root: a.root, role: "admin"})
				return
			}
			if a.normalUser != "" && sameSecret(u, a.normalUser) && sameSecret(p, a.normalPass) {
				next(w, r, session{username: u, root: a.root, role: "normal"})
				return
			}
		}
		next(w, r, a.guestSession())
	}
}

func (a *app) guestSession() session {
	return session{username: anonymousUser, root: a.root, role: "guest"}
}

func (a *app) login(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	username := r.FormValue("username")
	password := r.FormValue("password")

	role := ""
	if sameSecret(username, a.user) && sameSecret(password, a.pass) {
		role = "admin"
	} else if a.normalUser != "" && sameSecret(username, a.normalUser) && sameSecret(password, a.normalPass) {
		role = "normal"
	}
	if role == "" {
		if r.Header.Get("X-Requested-With") == "XMLHttpRequest" {
			w.Header().Set("Content-Type", "application/json; charset=utf-8")
			w.WriteHeader(http.StatusUnauthorized)
			_ = json.NewEncoder(w).Encode(map[string]string{"error": "用户名或密码错误"})
			return
		}
		http.Error(w, "invalid username or password", http.StatusUnauthorized)
		return
	}

	http.SetCookie(w, &http.Cookie{
		Name:     "filehub_session",
		Value:    a.sessionCookieValue(role),
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   86400,
	})

	if r.Header.Get("X-Requested-With") == "XMLHttpRequest" {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		_ = json.NewEncoder(w).Encode(map[string]bool{"ok": true})
		return
	}

	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (a *app) logout(w http.ResponseWriter, r *http.Request) {
	http.SetCookie(w, &http.Cookie{
		Name:     "filehub_session",
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   -1,
	})
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func sameSecret(got, want string) bool {
	return subtle.ConstantTimeCompare([]byte(got), []byte(want)) == 1
}

func mustRandomKey() []byte {
	key := make([]byte, 32)
	if _, err := rand.Read(key); err != nil {
		log.Fatalf("generate cookie key: %v", err)
	}
	return key
}

func (a *app) sessionCookieValue(role string) string {
	username := a.user
	if role == "normal" {
		username = a.normalUser
	}
	payload := username + ":" + role
	mac := hmac.New(sha256.New, a.cookieKey)
	_, _ = mac.Write([]byte(payload))
	return base64.RawURLEncoding.EncodeToString([]byte(payload)) + "." + hex.EncodeToString(mac.Sum(nil))
}

func (a *app) validSessionCookie(v string) string {
	payload64, sig, ok := strings.Cut(v, ".")
	if !ok {
		return ""
	}
	payloadBytes, err := base64.RawURLEncoding.DecodeString(payload64)
	if err != nil {
		return ""
	}
	payload := string(payloadBytes)
	username, role, ok := strings.Cut(payload, ":")
	if !ok {
		return ""
	}
	if role == "admin" {
		if username != a.user {
			return ""
		}
	} else if role == "normal" {
		if a.normalUser == "" || username != a.normalUser {
			return ""
		}
	} else {
		return ""
	}
	mac := hmac.New(sha256.New, a.cookieKey)
	_, _ = mac.Write([]byte(payload))
	want := hex.EncodeToString(mac.Sum(nil))
	if !sameSecret(sig, want) {
		return ""
	}
	return role
}

func (a *app) downloadToken(rel, role string) string {
	rel = cleanRel(rel)
	roleByte := downloadRoleByte(role)
	exp := uint64(time.Now().Add(12 * time.Hour).Unix())
	payload := make([]byte, 9, 25)
	payload[0] = roleByte
	binary.BigEndian.PutUint64(payload[1:9], exp)
	mac := hmac.New(sha256.New, a.cookieKey)
	_, _ = mac.Write(downloadTokenMessage(rel, roleByte, exp))
	payload = append(payload, mac.Sum(nil)[:16]...)
	return base64.RawURLEncoding.EncodeToString(payload)
}

func downloadRoleByte(role string) byte {
	switch role {
	case "admin":
		return 'a'
	case "normal":
		return 'n'
	default:
		return 'g'
	}
}

func downloadRoleFromByte(v byte) string {
	switch v {
	case 'a':
		return "admin"
	case 'n':
		return "normal"
	case 'g':
		return "guest"
	default:
		return ""
	}
}

func downloadTokenMessage(rel string, roleByte byte, exp uint64) []byte {
	return []byte(fmt.Sprintf("download|%c|%s|%d", roleByte, cleanRel(rel), exp))
}

func (a *app) downloadTokenForEntry(rel, role string) string {
	if role == "guest" {
		return ""
	}
	return a.downloadToken(rel, role)
}

func (a *app) validDownloadToken(rel, token string) string {
	if token == "" {
		return ""
	}
	raw, err := base64.RawURLEncoding.DecodeString(token)
	if err != nil {
		return ""
	}
	if len(raw) != 25 {
		return ""
	}
	roleByte := raw[0]
	scope := downloadRoleFromByte(roleByte)
	if scope == "" {
		return ""
	}
	exp := binary.BigEndian.Uint64(raw[1:9])
	if time.Now().Unix() > int64(exp) {
		return ""
	}
	mac := hmac.New(sha256.New, a.cookieKey)
	_, _ = mac.Write(downloadTokenMessage(rel, roleByte, exp))
	want := mac.Sum(nil)[:16]
	if subtle.ConstantTimeCompare(raw[9:], want) != 1 {
		return ""
	}
	return scope
}
