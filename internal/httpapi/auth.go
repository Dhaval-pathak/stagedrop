package httpapi

import (
	"crypto/hmac"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"
)

const adminSessionTTL = 24 * time.Hour

type adminLoginRequest struct {
	Password string `json:"password"`
}

func verifyAdminPassword(configured, provided string) bool {
	if configured == "" || provided == "" || len(configured) != len(provided) {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(configured), []byte(provided)) == 1
}

func signAdminExp(secret, expStr string) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte("stagedrop-admin:" + expStr))
	return hex.EncodeToString(mac.Sum(nil))
}

func issueAdminToken(secret string, ttl time.Duration) (string, time.Time, error) {
	expAt := time.Now().Add(ttl).UTC()
	expStr := strconv.FormatInt(expAt.Unix(), 10)
	sig := signAdminExp(secret, expStr)
	return expStr + "." + sig, expAt, nil
}

func verifyAdminToken(secret, token string) bool {
	if secret == "" || token == "" {
		return false
	}
	expStr, sigHex, ok := strings.Cut(strings.TrimSpace(token), ".")
	if !ok || expStr == "" || sigHex == "" {
		return false
	}
	expUnix, err := strconv.ParseInt(expStr, 10, 64)
	if err != nil || time.Now().UTC().Unix() > expUnix {
		return false
	}
	expectedSig, err := hex.DecodeString(signAdminExp(secret, expStr))
	if err != nil {
		return false
	}
	gotSig, err := hex.DecodeString(sigHex)
	if err != nil {
		return false
	}
	return hmac.Equal(expectedSig, gotSig)
}

func extractBearerToken(r *http.Request) string {
	auth := strings.TrimSpace(r.Header.Get("Authorization"))
	if len(auth) > 7 && strings.EqualFold(auth[:7], "Bearer ") {
		return strings.TrimSpace(auth[7:])
	}
	return ""
}

func (s *Server) requireAdmin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !verifyAdminToken(s.adminPassword, extractBearerToken(r)) {
			writeError(w, http.StatusUnauthorized, "Admin authentication required")
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (s *Server) handleAdminLogin(w http.ResponseWriter, r *http.Request) {
	if s.adminPassword == "" {
		writeError(w, http.StatusUnauthorized, "Admin password is not configured in environment")
		return
	}
	var req adminLoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "Invalid JSON payload")
		return
	}
	if !verifyAdminPassword(s.adminPassword, req.Password) {
		writeError(w, http.StatusUnauthorized, "Invalid admin password")
		return
	}
	token, expAt, err := issueAdminToken(s.adminPassword, adminSessionTTL)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Failed issuing admin session")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"token":     token,
		"expiresAt": expAt,
		"role":      "admin",
	})
}

func (s *Server) handleAdminSession(w http.ResponseWriter, r *http.Request) {
	authed := verifyAdminToken(s.adminPassword, extractBearerToken(r))
	writeJSON(w, http.StatusOK, map[string]any{
		"authenticated": authed,
	})
}

func (s *Server) handleAdminLogout(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}
