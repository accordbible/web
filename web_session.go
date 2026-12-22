package main

import (
	"bytes"
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const (
	driveCookieName  = "accordbible_gdrive"
	oauthStateCookie = "accordbible_oauth_state"
	driveScope       = "https://www.googleapis.com/auth/drive.appdata"
)

type driveCookieToken struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	ExpiryUnix   int64  `json:"expiry_unix"`
}

// WebNoteItem is one Markdown note stored in the user's browser IndexedDB.
type WebNoteItem struct {
	Path      string `json:"path"`
	Content   string `json:"content"`
	UpdatedAt int64  `json:"updated_at"` // Unix milliseconds
	Deleted   bool   `json:"deleted,omitempty"`
}

// WebDriveSyncRequest is sent by the browser to sync its IndexedDB notes with the user's Google Drive.
type WebDriveSyncRequest struct {
	Notes []WebNoteItem `json:"notes"`
}

// WebDriveSyncResponse returns remote updates to apply in the browser's IndexedDB.
type WebDriveSyncResponse struct {
	Uploaded   int           `json:"uploaded"`
	Downloaded int           `json:"downloaded"`
	Updated    []WebNoteItem `json:"updated"`
	Error      string        `json:"error,omitempty"`
}

func (s *WebServer) cookieKey() []byte {
	sum := sha256.Sum256([]byte(s.cfg.SessionSecret))
	return sum[:]
}

func (s *WebServer) sealCookieValue(v any) (string, error) {
	raw, err := json.Marshal(v)
	if err != nil {
		return "", err
	}
	block, err := aes.NewCipher(s.cookieKey())
	if err != nil {
		return "", err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", err
	}
	sealed := gcm.Seal(nonce, nonce, raw, nil)
	return base64.RawURLEncoding.EncodeToString(sealed), nil
}

func (s *WebServer) openCookieValue(enc string, out any) error {
	raw, err := base64.RawURLEncoding.DecodeString(enc)
	if err != nil {
		return err
	}
	block, err := aes.NewCipher(s.cookieKey())
	if err != nil {
		return err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return err
	}
	ns := gcm.NonceSize()
	if len(raw) < ns {
		return fmt.Errorf("invalid cookie")
	}
	plain, err := gcm.Open(nil, raw[:ns], raw[ns:], nil)
	if err != nil {
		return err
	}
	return json.Unmarshal(plain, out)
}

func (s *WebServer) googleRedirectURI(r *http.Request) string {
	if u := strings.TrimSpace(s.cfg.GoogleRedirectURI); u != "" {
		return u
	}
	if u := strings.TrimSpace(s.cfg.PublicURL); u != "" {
		return strings.TrimRight(u, "/") + "/auth/google/callback"
	}
	scheme := "http"
	if r.TLS != nil || strings.EqualFold(r.Header.Get("X-Forwarded-Proto"), "https") {
		scheme = "https"
	}
	return fmt.Sprintf("%s://%s/auth/google/callback", scheme, r.Host)
}

func (s *WebServer) isSecureReq(r *http.Request) bool {
	return r.TLS != nil || strings.EqualFold(r.Header.Get("X-Forwarded-Proto"), "https") || strings.HasPrefix(s.cfg.PublicURL, "https://")
}

func (s *WebServer) readDriveToken(r *http.Request) (*driveCookieToken, bool) {
	c, err := r.Cookie(driveCookieName)
	if err != nil || c.Value == "" {
		return nil, false
	}
	var tok driveCookieToken
	if err := s.openCookieValue(c.Value, &tok); err != nil {
		return nil, false
	}
	if tok.AccessToken == "" && tok.RefreshToken == "" {
		return nil, false
	}
	return &tok, true
}

func (s *WebServer) writeDriveToken(w http.ResponseWriter, r *http.Request, tok driveCookieToken) error {
	val, err := s.sealCookieValue(tok)
	if err != nil {
		return err
	}
	http.SetCookie(w, &http.Cookie{
		Name:     driveCookieName,
		Value:    val,
		Path:     "/",
		MaxAge:   60 * 60 * 24 * 30,
		HttpOnly: true,
		Secure:   s.isSecureReq(r),
		SameSite: http.SameSiteLaxMode,
	})
	return nil
}

func (s *WebServer) handleGoogleStatus(w http.ResponseWriter, r *http.Request) {
	_, connected := s.readDriveToken(r)
	writeJSON(w, http.StatusOK, map[string]any{
		"configured":   s.cfg.GoogleConfigured(),
		"connected":    connected,
		"redirect_uri": s.googleRedirectURI(r),
	})
}

func (s *WebServer) handleGoogleLogin(w http.ResponseWriter, r *http.Request) {
	if !s.cfg.GoogleConfigured() {
		http.Error(w, "Google OAuth is not configured on this server", http.StatusServiceUnavailable)
		return
	}
	buf := make([]byte, 16)
	_, _ = rand.Read(buf)
	state := base64.RawURLEncoding.EncodeToString(buf)
	http.SetCookie(w, &http.Cookie{
		Name:     oauthStateCookie,
		Value:    state,
		Path:     "/",
		MaxAge:   600,
		HttpOnly: true,
		Secure:   s.isSecureReq(r),
		SameSite: http.SameSiteLaxMode,
	})
	redirectURI := s.googleRedirectURI(r)
	log.Printf("Google OAuth login starting (redirect_uri=%s)", redirectURI)
	q := url.Values{
		"client_id":     {s.cfg.GoogleClientID},
		"redirect_uri":  {redirectURI},
		"response_type": {"code"},
		"scope":         {driveScope},
		"access_type":   {"offline"},
		"prompt":        {"consent"},
		"state":         {state},
	}
	http.Redirect(w, r, "https://accounts.google.com/o/oauth2/v2/auth?"+q.Encode(), http.StatusFound)
}

func (s *WebServer) handleGoogleCallback(w http.ResponseWriter, r *http.Request) {
	if !s.cfg.GoogleConfigured() {
		http.Error(w, "Google OAuth is not configured", http.StatusServiceUnavailable)
		return
	}
	if errMsg := r.URL.Query().Get("error"); errMsg != "" {
		http.Error(w, "Google sign-in failed: "+errMsg, http.StatusBadRequest)
		return
	}
	stateCookie, err := r.Cookie(oauthStateCookie)
	if err != nil || stateCookie.Value == "" || stateCookie.Value != r.URL.Query().Get("state") {
		http.Error(w, "Invalid OAuth state", http.StatusBadRequest)
		return
	}
	code := r.URL.Query().Get("code")
	if code == "" {
		http.Error(w, "Missing OAuth code", http.StatusBadRequest)
		return
	}
	form := url.Values{
		"code":          {code},
		"client_id":     {s.cfg.GoogleClientID},
		"client_secret": {s.cfg.GoogleClientSecret},
		"redirect_uri":  {s.googleRedirectURI(r)},
		"grant_type":    {"authorization_code"},
	}
	ctx, cancel := context.WithTimeout(r.Context(), 20*time.Second)
	defer cancel()
	req, _ := http.NewRequestWithContext(ctx, http.MethodPost, "https://oauth2.googleapis.com/token", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		http.Error(w, "Token exchange failed: "+err.Error(), http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()
	var parsed struct {
		AccessToken  string `json:"access_token"`
		RefreshToken string `json:"refresh_token"`
		ExpiresIn    int64  `json:"expires_in"`
		Error        string `json:"error"`
	}
	_ = json.NewDecoder(resp.Body).Decode(&parsed)
	if resp.StatusCode != http.StatusOK || parsed.AccessToken == "" {
		http.Error(w, "Google token exchange rejected: "+parsed.Error, http.StatusBadGateway)
		return
	}
	tok := driveCookieToken{
		AccessToken:  parsed.AccessToken,
		RefreshToken: parsed.RefreshToken,
		ExpiryUnix:   time.Now().Unix() + parsed.ExpiresIn - 30,
	}
	if err := s.writeDriveToken(w, r, tok); err != nil {
		http.Error(w, "Failed to persist encrypted session cookie", http.StatusInternalServerError)
		return
	}
	// Clear state cookie.
	http.SetCookie(w, &http.Cookie{Name: oauthStateCookie, Value: "", Path: "/", MaxAge: -1, HttpOnly: true})
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = io.WriteString(w, `<!doctype html><html><body><p>AccordBible is signed in to Google Drive. You can close this window.</p><script>if(window.opener){window.opener.postMessage({type:'accordbible-gdrive-connected'},'*');window.close();}else{window.location.href='/';}</script></body></html>`)
}

func (s *WebServer) handleGoogleLogout(w http.ResponseWriter, r *http.Request) {
	http.SetCookie(w, &http.Cookie{
		Name:     driveCookieName,
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   s.isSecureReq(r),
		SameSite: http.SameSiteLaxMode,
	})
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *WebServer) ensureFreshAccessToken(ctx context.Context, w http.ResponseWriter, r *http.Request, tok *driveCookieToken) (string, error) {
	if tok.AccessToken != "" && time.Now().Unix() < tok.ExpiryUnix {
		return tok.AccessToken, nil
	}
	if tok.RefreshToken == "" {
		return "", fmt.Errorf("Google Drive session expired; please sign in again")
	}
	form := url.Values{
		"client_id":     {s.cfg.GoogleClientID},
		"client_secret": {s.cfg.GoogleClientSecret},
		"refresh_token": {tok.RefreshToken},
		"grant_type":    {"refresh_token"},
	}
	req, _ := http.NewRequestWithContext(ctx, http.MethodPost, "https://oauth2.googleapis.com/token", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	var parsed struct {
		AccessToken string `json:"access_token"`
		ExpiresIn   int64  `json:"expires_in"`
	}
	_ = json.NewDecoder(resp.Body).Decode(&parsed)
	if resp.StatusCode != http.StatusOK || parsed.AccessToken == "" {
		return "", fmt.Errorf("failed to refresh Google Drive token")
	}
	tok.AccessToken = parsed.AccessToken
	tok.ExpiryUnix = time.Now().Unix() + parsed.ExpiresIn - 30
	_ = s.writeDriveToken(w, r, *tok)
	return tok.AccessToken, nil
}

// handleWebDriveSync performs per-user two-way sync between the browser's IndexedDB notes
// and that user's own Google Drive appDataFolder (zero notes stored on the server).
func (s *WebServer) handleWebDriveSync(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "POST required", http.StatusMethodNotAllowed)
		return
	}
	tok, ok := s.readDriveToken(r)
	if !ok {
		writeJSON(w, http.StatusUnauthorized, WebDriveSyncResponse{Error: "not signed in to Google Drive"})
		return
	}
	var reqBody WebDriveSyncRequest
	if err := json.NewDecoder(io.LimitReader(r.Body, 20<<20)).Decode(&reqBody); err != nil {
		writeJSON(w, http.StatusBadRequest, WebDriveSyncResponse{Error: err.Error()})
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 60*time.Second)
	defer cancel()
	accessToken, err := s.ensureFreshAccessToken(ctx, w, r, tok)
	if err != nil {
		writeJSON(w, http.StatusUnauthorized, WebDriveSyncResponse{Error: err.Error()})
		return
	}

	type driveFile struct {
		ID           string `json:"id"`
		Name         string `json:"name"`
		ModifiedTime string `json:"modifiedTime"`
	}
	listReq, _ := http.NewRequestWithContext(ctx, http.MethodGet,
		"https://www.googleapis.com/drive/v3/files?spaces=appDataFolder&fields=files(id,name,modifiedTime)&pageSize=1000", nil)
	listReq.Header.Set("Authorization", "Bearer "+accessToken)
	listResp, err := http.DefaultClient.Do(listReq)
	if err != nil {
		writeJSON(w, http.StatusBadGateway, WebDriveSyncResponse{Error: err.Error()})
		return
	}
	defer listResp.Body.Close()
	var listData struct {
		Files []driveFile `json:"files"`
	}
	_ = json.NewDecoder(listResp.Body).Decode(&listData)

	remoteByPath := map[string]driveFile{}
	for _, f := range listData.Files {
		remoteByPath[f.Name] = f
	}
	localByPath := map[string]WebNoteItem{}
	for _, n := range reqBody.Notes {
		if strings.TrimSpace(n.Path) != "" {
			localByPath[n.Path] = n
		}
	}

	out := WebDriveSyncResponse{Updated: []WebNoteItem{}}
	// Upload newer local notes.
	for path, local := range localByPath {
		if local.Deleted {
			continue
		}
		rf, exists := remoteByPath[path]
		var remoteMs int64
		if exists {
			if t, err := time.Parse(time.RFC3339, rf.ModifiedTime); err == nil {
				remoteMs = t.UnixMilli()
			}
		}
		if !exists || local.UpdatedAt > remoteMs+2000 {
			if err := uploadDriveAppDataFile(ctx, accessToken, rf.ID, path, local.Content); err == nil {
				out.Uploaded++
			}
		}
	}
	// Download newer remote notes.
	for path, rf := range remoteByPath {
		var remoteMs int64
		if t, err := time.Parse(time.RFC3339, rf.ModifiedTime); err == nil {
			remoteMs = t.UnixMilli()
		}
		local, exists := localByPath[path]
		if !exists || remoteMs > local.UpdatedAt+2000 {
			dlReq, _ := http.NewRequestWithContext(ctx, http.MethodGet,
				"https://www.googleapis.com/drive/v3/files/"+url.PathEscape(rf.ID)+"?alt=media", nil)
			dlReq.Header.Set("Authorization", "Bearer "+accessToken)
			dlResp, err := http.DefaultClient.Do(dlReq)
			if err == nil {
				body, _ := io.ReadAll(io.LimitReader(dlResp.Body, 4<<20))
				dlResp.Body.Close()
				if dlResp.StatusCode == http.StatusOK {
					out.Updated = append(out.Updated, WebNoteItem{
						Path:      path,
						Content:   string(body),
						UpdatedAt: remoteMs,
					})
					out.Downloaded++
				}
			}
		}
	}
	writeJSON(w, http.StatusOK, out)
}

func uploadDriveAppDataFile(ctx context.Context, accessToken, existingID, name, content string) error {
	if existingID != "" {
		req, _ := http.NewRequestWithContext(ctx, http.MethodPatch,
			"https://www.googleapis.com/upload/drive/v3/files/"+url.PathEscape(existingID)+"?uploadType=media",
			strings.NewReader(content))
		req.Header.Set("Authorization", "Bearer "+accessToken)
		req.Header.Set("Content-Type", "text/markdown; charset=utf-8")
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			return err
		}
		resp.Body.Close()
		return nil
	}
	boundary := "accordbible-web-note"
	meta, _ := json.Marshal(map[string]any{
		"name":    name,
		"parents": []string{"appDataFolder"},
	})
	var buf bytes.Buffer
	buf.WriteString("--" + boundary + "\r\nContent-Type: application/json; charset=UTF-8\r\n\r\n")
	buf.Write(meta)
	buf.WriteString("\r\n--" + boundary + "\r\nContent-Type: text/markdown; charset=UTF-8\r\n\r\n")
	buf.WriteString(content)
	buf.WriteString("\r\n--" + boundary + "--\r\n")
	req, _ := http.NewRequestWithContext(ctx, http.MethodPost,
		"https://www.googleapis.com/upload/drive/v3/files?uploadType=multipart", &buf)
	req.Header.Set("Authorization", "Bearer "+accessToken)
	req.Header.Set("Content-Type", "multipart/related; boundary="+boundary)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	resp.Body.Close()
	return nil
}
