package main

import (
	"bytes"
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"regexp"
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
	Notes []WebNoteItem     `json:"notes"`
	State map[string]string `json:"state,omitempty"`
}

// WebDriveSyncResponse returns remote updates and new 3-way hash state to apply in the browser.
type WebDriveSyncResponse struct {
	Uploaded       int               `json:"uploaded"`
	Downloaded     int               `json:"downloaded"`
	Removed        int               `json:"removed"`
	Conflicts      int               `json:"conflicts"`
	Updated        []WebNoteItem     `json:"updated"`
	Deleted        []string          `json:"deleted,omitempty"`
	ConflictCopies []WebNoteItem     `json:"conflict_copies,omitempty"`
	State          map[string]string `json:"state,omitempty"`
	LastSync       string            `json:"last_sync,omitempty"`
	Error          string            `json:"error,omitempty"`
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
// and that user's own Google Drive appDataFolder using the exact same JSON wire format
// as Desktop and Mobile (internal/notes/drive.go). Zero notes are stored on the server.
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

	api := &httpDriveAppDataAPI{accessToken: accessToken, client: http.DefaultClient}
	out, err := syncDriveNotesWithAPI(ctx, reqBody, api)
	if err != nil {
		out.Error = err.Error()
		writeJSON(w, http.StatusBadGateway, out)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

type driveAppDataFile struct {
	ID           string
	Name         string
	ModifiedTime time.Time
}

type driveAppDataAPI interface {
	List(ctx context.Context) ([]driveAppDataFile, error)
	Get(ctx context.Context, id string) (string, error)
	Put(ctx context.Context, existingID, name, content string) (string, error)
	Delete(ctx context.Context, id string) error
}

type httpDriveAppDataAPI struct {
	accessToken string
	client      *http.Client
}

func (g *httpDriveAppDataAPI) List(ctx context.Context) ([]driveAppDataFile, error) {
	var out []driveAppDataFile
	page := ""
	for {
		q := url.Values{}
		q.Set("spaces", "appDataFolder")
		q.Set("pageSize", "100")
		q.Set("q", "trashed=false")
		q.Set("fields", "nextPageToken,files(id,name,modifiedTime)")
		if page != "" {
			q.Set("pageToken", page)
		}
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://www.googleapis.com/drive/v3/files?"+q.Encode(), nil)
		if err != nil {
			return nil, err
		}
		req.Header.Set("Authorization", "Bearer "+g.accessToken)
		resp, err := g.client.Do(req)
		if err != nil {
			return nil, err
		}
		raw, _ := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
		resp.Body.Close()
		if resp.StatusCode >= 300 {
			return nil, fmt.Errorf("could not list Drive notes: %s", strings.TrimSpace(string(raw)))
		}
		var payload struct {
			Next  string `json:"nextPageToken"`
			Files []struct {
				ID           string `json:"id"`
				Name         string `json:"name"`
				ModifiedTime string `json:"modifiedTime"`
			} `json:"files"`
		}
		if err := json.Unmarshal(raw, &payload); err != nil {
			return nil, err
		}
		for _, f := range payload.Files {
			mod, _ := time.Parse(time.RFC3339, f.ModifiedTime)
			out = append(out, driveAppDataFile{ID: f.ID, Name: f.Name, ModifiedTime: mod})
		}
		if payload.Next == "" {
			break
		}
		page = payload.Next
	}
	return out, nil
}

func (g *httpDriveAppDataAPI) Get(ctx context.Context, id string) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet,
		"https://www.googleapis.com/drive/v3/files/"+url.PathEscape(id)+"?alt=media", nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("Authorization", "Bearer "+g.accessToken)
	resp, err := g.client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if resp.StatusCode >= 300 {
		return "", fmt.Errorf("could not read a Drive note: %s", strings.TrimSpace(string(raw)))
	}
	return string(raw), nil
}

func (g *httpDriveAppDataAPI) Put(ctx context.Context, existingID, name, body string) (string, error) {
	meta := map[string]any{"name": name}
	endpoint := "https://www.googleapis.com/upload/drive/v3/files?uploadType=multipart"
	method := http.MethodPost
	if existingID == "" {
		meta["parents"] = []string{"appDataFolder"}
	} else {
		endpoint = "https://www.googleapis.com/upload/drive/v3/files/" + url.PathEscape(existingID) + "?uploadType=multipart"
		method = http.MethodPatch
	}
	metaJSON, _ := json.Marshal(meta)
	boundary := "accordbible-note"
	var buf bytes.Buffer
	fmt.Fprintf(&buf, "--%s\r\nContent-Type: application/json; charset=UTF-8\r\n\r\n%s\r\n", boundary, metaJSON)
	fmt.Fprintf(&buf, "--%s\r\nContent-Type: application/json\r\n\r\n%s\r\n--%s--", boundary, body, boundary)
	req, err := http.NewRequestWithContext(ctx, method, endpoint, &buf)
	if err != nil {
		return "", err
	}
	req.Header.Set("Authorization", "Bearer "+g.accessToken)
	req.Header.Set("Content-Type", "multipart/related; boundary="+boundary)
	resp, err := g.client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode >= 300 {
		return "", fmt.Errorf("could not save a note to Drive: %s", strings.TrimSpace(string(raw)))
	}
	var saved struct {
		ID string `json:"id"`
	}
	_ = json.Unmarshal(raw, &saved)
	if saved.ID == "" {
		saved.ID = existingID
	}
	return saved.ID, nil
}

func (g *httpDriveAppDataAPI) Delete(ctx context.Context, id string) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodDelete,
		"https://www.googleapis.com/drive/v3/files/"+url.PathEscape(id), nil)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+g.accessToken)
	resp, err := g.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 && resp.StatusCode != http.StatusNotFound {
		raw, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		return fmt.Errorf("could not remove a Drive note: %s", strings.TrimSpace(string(raw)))
	}
	return nil
}

var (
	webBCVNoteRe    = regexp.MustCompile(`^\d+_\d+_\d+$`)
	webLegacyVerse  = regexp.MustCompile(`^v_(\d+_\d+_\d+)\.md$`)
	webLegacyChap   = regexp.MustCompile(`^c_(\d+_\d+)\.md$`)
	webLegacyBook   = regexp.MustCompile(`^b_(\d+)\.md$`)
)

// canonicalNoteID converts either a Desktop/Mobile Drive filename, a legacy Web .md
// filename, or a local IndexedDB path into the canonical note ID shared by all platforms:
// - Verse/Chapter/Book: "<b>_<c>_<v>" (e.g. "43_3_16", "43_3_0", "43_0_0")
// - Notepad: "notepad"
// - Topic: "topic:<slug>"
func canonicalNoteID(name string) (string, bool) {
	name = strings.TrimSpace(name)
	if name == "" || name == "bible_index.json" {
		return "", false
	}
	// Canonical Drive JSON format (Desktop & Mobile).
	if strings.HasSuffix(name, ".json") {
		base := strings.TrimSuffix(name, ".json")
		if webBCVNoteRe.MatchString(base) {
			return base, true
		}
		if strings.HasPrefix(base, "topic_") {
			slug := strings.TrimSpace(strings.TrimPrefix(base, "topic_"))
			if slug == "" || strings.EqualFold(slug, "notepad") {
				return "notepad", true
			}
			if isValidTopicSlug(slug) {
				return "topic:" + slug, true
			}
		}
		return "", false
	}
	// Legacy Web .md paths / Drive files.
	if m := webLegacyVerse.FindStringSubmatch(name); m != nil {
		return m[1], true
	}
	if m := webLegacyChap.FindStringSubmatch(name); m != nil {
		return m[1] + "_0", true
	}
	if m := webLegacyBook.FindStringSubmatch(name); m != nil {
		return m[1] + "_0_0", true
	}
	// Local canonical .md paths (shared with Desktop/Mobile notes/ directory).
	if strings.EqualFold(name, "notepad.md") || strings.EqualFold(name, "notepad") {
		return "notepad", true
	}
	if strings.HasPrefix(name, "topics/") && strings.HasSuffix(strings.ToLower(name), ".md") {
		slug := strings.TrimSpace(name[len("topics/") : len(name)-3])
		if strings.EqualFold(slug, "notepad") {
			return "notepad", true
		}
		if isValidTopicSlug(slug) {
			return "topic:" + slug, true
		}
		return "", false
	}
	if strings.HasSuffix(strings.ToLower(name), ".md") {
		base := name[:len(name)-3]
		if webBCVNoteRe.MatchString(base) {
			return base, true
		}
	}
	if webBCVNoteRe.MatchString(name) {
		return name, true
	}
	return "", false
}

func isValidTopicSlug(slug string) bool {
	if slug == "" || strings.Contains(slug, "/") || strings.Contains(slug, "\\") || strings.Contains(slug, "..") || strings.HasPrefix(slug, ".") {
		return false
	}
	for _, r := range slug {
		if r < 32 || r == ':' || r == '*' || r == '?' || r == '"' || r == '<' || r == '>' || r == '|' {
			return false
		}
	}
	return true
}

func driveRemoteFileName(id string) string {
	if id == "notepad" {
		return "topic_notepad.json"
	}
	if strings.HasPrefix(id, "topic:") {
		return "topic_" + strings.TrimPrefix(id, "topic:") + ".json"
	}
	return id + ".json"
}

func localNotePathForID(id string) string {
	if id == "notepad" {
		return "notepad.md"
	}
	if strings.HasPrefix(id, "topic:") {
		return "topics/" + strings.TrimPrefix(id, "topic:") + ".md"
	}
	return id + ".md"
}

func encodeDriveNotePayload(id, content string) string {
	if id == "notepad" {
		b, _ := json.Marshal(map[string]string{"topic": "notepad", "content": content})
		return string(b)
	}
	if strings.HasPrefix(id, "topic:") {
		b, _ := json.Marshal(map[string]string{"topic": strings.TrimPrefix(id, "topic:"), "content": content})
		return string(b)
	}
	b, _ := json.Marshal(map[string]string{"verse_id": id, "content": content})
	return string(b)
}

func decodeDriveNotePayload(raw string) string {
	var obj map[string]string
	if json.Unmarshal([]byte(raw), &obj) == nil {
		if content, ok := obj["content"]; ok {
			return content
		}
	}
	return raw
}

func sha256Hex(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:])
}

func conflictCopyPath(id string, now time.Time) string {
	safeID := strings.NewReplacer(":", "_", "/", "_", "\\", "_").Replace(id)
	return fmt.Sprintf("conflicts/%s-%s.md", safeID, now.UTC().Format("20060102-150405"))
}

func syncDriveNotesWithAPI(ctx context.Context, reqBody WebDriveSyncRequest, api driveAppDataAPI) (WebDriveSyncResponse, error) {
	out := WebDriveSyncResponse{
		Updated:        []WebNoteItem{},
		Deleted:        []string{},
		ConflictCopies: []WebNoteItem{},
		State:          map[string]string{},
	}
	remote, err := api.List(ctx)
	if err != nil {
		return out, err
	}

	prevState := reqBody.State
	if prevState == nil {
		prevState = map[string]string{}
	}

	var indexFile driveAppDataFile
	haveIndex := false
	remoteByID := map[string]driveAppDataFile{}
	remoteIsCanonical := map[string]bool{}
	for _, f := range remote {
		if f.Name == "bible_index.json" {
			indexFile = f
			haveIndex = true
			continue
		}
		id, ok := canonicalNoteID(f.Name)
		if !ok {
			continue
		}
		isCanon := strings.HasSuffix(f.Name, ".json")
		existing, exists := remoteByID[id]
		if !exists || (isCanon && !remoteIsCanonical[id]) || (isCanon == remoteIsCanonical[id] && f.ModifiedTime.After(existing.ModifiedTime)) {
			remoteByID[id] = f
			remoteIsCanonical[id] = isCanon
		}
	}

	localByID := map[string]WebNoteItem{}
	for _, n := range reqBody.Notes {
		id, ok := canonicalNoteID(n.Path)
		if !ok || n.Deleted || strings.TrimSpace(n.Content) == "" {
			continue
		}
		prev, exists := localByID[id]
		if !exists || n.UpdatedAt >= prev.UpdatedAt {
			localByID[id] = n
		}
	}

	ids := map[string]bool{}
	for id := range localByID {
		ids[id] = true
	}
	for id := range remoteByID {
		ids[id] = true
	}
	for id := range prevState {
		ids[id] = true
	}

	nextState := map[string]string{}
	bibleIndex := map[string]bool{}

	for id := range ids {
		loc, haveLocal := localByID[id]
		rem, haveRemote := remoteByID[id]
		remoteContent := ""
		if haveRemote {
			raw, err := api.Get(ctx, rem.ID)
			if err != nil {
				return out, err
			}
			remoteContent = decodeDriveNotePayload(raw)
		}

		localHash := ""
		if haveLocal {
			localHash = sha256Hex(loc.Content)
		}
		remoteHash := ""
		if haveRemote {
			remoteHash = sha256Hex(remoteContent)
		}
		lastHash := prevState[id]

		// Identical content on both sides.
		if localHash == remoteHash {
			// If remote was stored under a legacy Web .md name, migrate it to canonical JSON.
			if haveRemote && !remoteIsCanonical[id] {
				if _, err := api.Put(ctx, "", driveRemoteFileName(id), encodeDriveNotePayload(id, loc.Content)); err == nil {
					_ = api.Delete(ctx, rem.ID)
					out.Uploaded++
				}
			}
			if localHash != "" {
				nextState[id] = localHash
				if webBCVNoteRe.MatchString(id) {
					bibleIndex[id] = true
				}
			}
			continue
		}

		localChanged := localHash != lastHash
		remoteChanged := remoteHash != lastHash

		switch {
		case remoteChanged && !localChanged:
			if !haveRemote {
				out.Deleted = append(out.Deleted, localNotePathForID(id))
				out.Removed++
			} else {
				modMs := rem.ModifiedTime.UnixMilli()
				if modMs <= 0 {
					modMs = time.Now().UnixMilli()
				}
				out.Updated = append(out.Updated, WebNoteItem{
					Path:      localNotePathForID(id),
					Content:   remoteContent,
					UpdatedAt: modMs,
				})
				out.Downloaded++
				nextState[id] = remoteHash
				if webBCVNoteRe.MatchString(id) {
					bibleIndex[id] = true
				}
			}
		case localChanged && !remoteChanged:
			if !haveLocal {
				if haveRemote {
					if err := api.Delete(ctx, rem.ID); err != nil {
						return out, err
					}
					out.Removed++
				}
			} else {
				targetID := ""
				if haveRemote && remoteIsCanonical[id] {
					targetID = rem.ID
				}
				if _, err := api.Put(ctx, targetID, driveRemoteFileName(id), encodeDriveNotePayload(id, loc.Content)); err != nil {
					return out, err
				}
				if haveRemote && !remoteIsCanonical[id] {
					_ = api.Delete(ctx, rem.ID)
				}
				out.Uploaded++
				nextState[id] = localHash
				if webBCVNoteRe.MatchString(id) {
					bibleIndex[id] = true
				}
			}
		default:
			// Both sides changed (or initial sync with differing content).
			if !haveLocal && haveRemote {
				if lastHash != "" {
					// Deleted locally while edited remotely: preserve remote copy in conflicts/ and delete remote (matches drive.go).
					now := time.Now().UTC()
					if strings.TrimSpace(remoteContent) != "" {
						out.ConflictCopies = append(out.ConflictCopies, WebNoteItem{
							Path:      conflictCopyPath(id, now),
							Content:   remoteContent,
							UpdatedAt: now.UnixMilli(),
						})
						out.Conflicts++
					}
					if err := api.Delete(ctx, rem.ID); err != nil {
						return out, err
					}
					out.Removed++
				} else {
					modMs := rem.ModifiedTime.UnixMilli()
					if modMs <= 0 {
						modMs = time.Now().UnixMilli()
					}
					out.Updated = append(out.Updated, WebNoteItem{
						Path:      localNotePathForID(id),
						Content:   remoteContent,
						UpdatedAt: modMs,
					})
					out.Downloaded++
					nextState[id] = remoteHash
					if webBCVNoteRe.MatchString(id) {
						bibleIndex[id] = true
					}
				}
			} else if haveLocal && !haveRemote {
				if _, err := api.Put(ctx, "", driveRemoteFileName(id), encodeDriveNotePayload(id, loc.Content)); err != nil {
					return out, err
				}
				out.Uploaded++
				nextState[id] = localHash
				if webBCVNoteRe.MatchString(id) {
					bibleIndex[id] = true
				}
			} else {
				now := time.Now().UTC()
				out.Conflicts++
				localWins := loc.UpdatedAt >= rem.ModifiedTime.UnixMilli()
				if localWins {
					if strings.TrimSpace(remoteContent) != "" {
						out.ConflictCopies = append(out.ConflictCopies, WebNoteItem{
							Path:      conflictCopyPath(id, now),
							Content:   remoteContent,
							UpdatedAt: now.UnixMilli(),
						})
					}
					targetID := ""
					if haveRemote && remoteIsCanonical[id] {
						targetID = rem.ID
					}
					if _, err := api.Put(ctx, targetID, driveRemoteFileName(id), encodeDriveNotePayload(id, loc.Content)); err != nil {
						return out, err
					}
					if haveRemote && !remoteIsCanonical[id] {
						_ = api.Delete(ctx, rem.ID)
					}
					out.Uploaded++
					nextState[id] = localHash
				} else {
					if strings.TrimSpace(loc.Content) != "" {
						out.ConflictCopies = append(out.ConflictCopies, WebNoteItem{
							Path:      conflictCopyPath(id, now),
							Content:   loc.Content,
							UpdatedAt: now.UnixMilli(),
						})
					}
					modMs := rem.ModifiedTime.UnixMilli()
					if modMs <= 0 {
						modMs = time.Now().UnixMilli()
					}
					out.Updated = append(out.Updated, WebNoteItem{
						Path:      localNotePathForID(id),
						Content:   remoteContent,
						UpdatedAt: modMs,
					})
					out.Downloaded++
					nextState[id] = remoteHash
				}
				if webBCVNoteRe.MatchString(id) {
					bibleIndex[id] = true
				}
			}
		}
	}

	// Keep bible_index.json updated on Drive so Desktop/Mobile stay consistent.
	if out.Uploaded > 0 || out.Removed > 0 || !haveIndex {
		indexBody, _ := json.Marshal(bibleIndex)
		idxID := ""
		if haveIndex {
			idxID = indexFile.ID
		}
		if _, err := api.Put(ctx, idxID, "bible_index.json", string(indexBody)); err != nil {
			return out, err
		}
	}

	out.State = nextState
	out.LastSync = time.Now().UTC().Format(time.RFC3339)
	return out, nil
}
