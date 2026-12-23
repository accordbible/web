# Google Drive Notes Sync Setup & Troubleshooting (AccordBible Web)

This guide explains how to set up **new** Google OAuth 2.0 credentials for **AccordBible Web** Google Drive notes sync and how to **diagnose and fix blocked Google Auth URLs or existing keys**.

> **Important (Web vs. Desktop/Mobile):**
> On **AccordBible Web**, Google OAuth credentials (`google_client_id` and `google_client_secret`) are configured **once on the server** — visitors never enter client credentials.
> The OAuth client type **must be `Web application`**, and the redirect URI uses `/auth/google/callback` (default port `33377` locally, or `https://your-domain/auth/google/callback` in production). Do **not** use the Desktop/Mobile `Desktop app` type or port `33355`.

---

## How AccordBible Web Google Drive Sync Works

- **Works without Google Drive sync:** Even if Google Drive sync is **not configured** on the server (or you choose not to sign in), **notes remain fully enabled** and are saved locally in your browser's `IndexedDB` (`accordbible_notes_v1`). Google Drive sync is strictly optional for cross-device backup and syncing.
  - Without sync, notes stay tied to that specific browser, device, and site origin (clearing browser site data deletes them).
  - You can still manually back up or move notes between Desktop, Mobile, and Web anytime using **Export Notes Zip** (`accordbible_notes.zip`) / **Import Notes Archive** (`.zip`, `.json`, `.md`).
- **Zero server storage:** The server never stores user notes.
- **Full Desktop, Mobile & Web parity:** All three platforms share the exact same Google Drive `appDataFolder` wire format, so a note created, edited, or deleted on any platform syncs identically to the others:
  - Verse / Chapter / Book notes: `<b>_<c>_<v>.json` (`{"verse_id":"<b>_<c>_<v>","content":"..."}`) ↔ local `<b>_<c>_<v>.md`
  - Notepad: `topic_notepad.json` (`{"topic":"notepad","content":"..."}`) ↔ local `notepad.md`
  - Topic notes: `topic_<slug>.json` (`{"topic":"<slug>","content":"..."}`) ↔ local `topics/<slug>.md`
  - Verse index: `bible_index.json`
  - **3-way SHA-256 hash sync:** Propagates edits and deletions bidirectionally; on simultaneous offline edits, the later timestamp wins and the losing copy is preserved locally under `conflicts/<id>-<YYYYMMDD-HHMMSS>.md` (excluded from Drive upload, included in `.zip` exports).
- **Automatic sync triggers (Web, matching Desktop & Mobile):**
  - On page load (1.5s after startup when connected)
  - 2 seconds (debounced) after saving, creating, renaming, deleting, or importing notes
  - Every 1 minute in the background while the tab is visible
  - When returning focus to the browser tab (`visibilitychange`)
  - Anytime manually via **Sync Now** in Settings or the cloud button in Notes / AI Chat
- Each visitor signs in with **their own Google account** using the single non-sensitive scope:
  ```text
  https://www.googleapis.com/auth/drive.appdata
  ```
- Server endpoints (`web_session.go`):
  | Endpoint | Purpose |
  | :--- | :--- |
  | `GET /auth/google/status` | Returns JSON `{ configured, connected, redirect_uri }` — use this first when debugging. |
  | `GET /auth/google/login` | Sets a short-lived CSRF cookie (`accordbible_oauth_state`) and redirects to `https://accounts.google.com/o/oauth2/v2/auth`. |
  | `GET /auth/google/callback` *(alias: `/auth`)* | Exchanges the authorization code for tokens and seals them into an AES-256-GCM encrypted `HttpOnly; SameSite=Lax` cookie (`accordbible_gdrive`). |
  | `POST /auth/google/logout` | Clears the `accordbible_gdrive` cookie. |
  | `POST /api/notes/drive/sync` | Performs paginated 3-way hash sync between the visitor's `IndexedDB` notes (+ `localStorage` hash baseline) and their Google Drive `appDataFolder`, returning `{ uploaded, downloaded, removed, conflicts, updated[], deleted[], conflict_copies[], state, last_sync }`. |

- **How the server chooses `redirect_uri` (in priority order):**
  1. `google_redirect_uri` in `accordbibleweb.json` (or `GOOGLE_REDIRECT_URI` env var)
  2. `public_url` + `/auth/google/callback` (or `ACCORDBIBLE_PUBLIC_URL` env var)
  3. Auto-detected from request scheme (`https` if TLS or `X-Forwarded-Proto: https`, else `http`) + `Host` header + `/auth/google/callback`

---

## Part 1: New Setup (Step-by-Step in Google Cloud Console)

### Step 1: Create or Select a Google Cloud Project

1. Open [Google Cloud Console — Create Project](https://console.cloud.google.com/projectcreate) (or select an existing project from the top project picker at [console.cloud.google.com](https://console.cloud.google.com/)).
2. Enter a project name (e.g., `AccordBible Web Notes`) and click **Create**.
3. Make sure this project is selected in the top bar for **all** remaining steps below.

### Step 2: Enable the Google Drive API

1. Open [Google Drive API in API Library](https://console.cloud.google.com/apis/library/drive.googleapis.com).
   - *(Manual path: **APIs & Services → Library → search "Google Drive API"**.)*
2. Verify the correct project is selected at the top.
3. Click **Enable** (or confirm it already shows **Manage**).

### Step 3: Configure Google Auth Platform (OAuth Consent Screen)

> Google renamed **OAuth consent screen** to **Google Auth Platform**. Both menu paths lead to the same settings.

1. Open [Google Auth Platform — Overview](https://console.cloud.google.com/auth/overview) *(or [OAuth consent screen](https://console.cloud.google.com/apis/credentials/consent))*.
2. Click **Get started** if this is a brand-new project:
   - **App Information (Branding):**
     - **App name:** `AccordBible Notes` (or your instance name).
     - **User support email:** your email address.
   - **Audience:**
     - Choose **External** (unless you only want users inside your single Google Workspace organization, in which case choose **Internal**).
   - **Contact Information:** your developer email address.
   - Finish and click **Create**.
3. **Add the Drive `appDataFolder` scope (Data Access):**
   - Open [Google Auth Platform — Data Access](https://console.cloud.google.com/auth/scopes).
   - Click **Add or remove scopes**.
   - Search for or manually add:
     ```text
     https://www.googleapis.com/auth/drive.appdata
     ```
   - Click **Update**, then **Save**.
4. **Configure who can sign in (Audience):**
   - Open [Google Auth Platform — Audience](https://console.cloud.google.com/auth/audience).
   - **If Publishing status is `Testing`:**
     - Click **+ Add users** under **Test users** and add the exact Gmail / Google Workspace email addresses that need to sign in (up to 100 test users).
     - *Note:* In `Testing` mode, Google expires refresh tokens after **7 days**, so users must reconnect weekly.
   - **If you want anyone with a Google account to sign in (and avoid 7-day token expiry):**
     - Click **Publish app** to move the status to **In production**.
     - Because `drive.appdata` is a **non-sensitive** scope, Google does not require the heavy restricted-scope security audit for basic personal/self-hosted use. Users may still see an unverified-app warning screen (**Advanced → Go to `<App Name>` (unsafe)**) until you complete optional brand verification.

### Step 4: Create a Web Application OAuth 2.0 Client ID

1. Open [Google Auth Platform — Clients](https://console.cloud.google.com/auth/clients) *(or [APIs & Services → Credentials](https://console.cloud.google.com/apis/credentials))*.
2. Click **+ Create client** (or **+ Create Credentials → OAuth client ID**).
3. Set **Application type** to **`Web application`**. *(Do **not** choose Desktop app.)*
4. Give it a name (e.g., `AccordBible Web`).
5. Under **Authorized JavaScript origins**, add your site's origin(s) *(no trailing slash, no path)*:
   - Production: `https://accordbible.example.com`
   - Local testing: `http://localhost:33377`
6. Under **Authorized redirect URIs**, add the **exact** callback URL(s) your server will send:
   - Production:
     ```text
     https://accordbible.example.com/auth/google/callback
     ```
   - Local testing:
     ```text
     http://localhost:33377/auth/google/callback
     ```
   *(You may register both production and local URLs on the same client ID if you test locally with the same credentials.)*
7. Click **Create**.
8. Copy and save the **Client ID** (ends in `.apps.googleusercontent.com`) and **Client secret** (usually starts with `GOCSPX-`).

### Step 5: Configure AccordBible Web

Edit `~/accordbible/accordbibleweb.json` (or the path passed to `--config`):

```json
{
  "public_url": "https://accordbible.example.com",
  "google_client_id": "YOUR_CLIENT_ID.apps.googleusercontent.com",
  "google_client_secret": "GOCSPX-YOUR_CLIENT_SECRET",
  "google_redirect_uri": "https://accordbible.example.com/auth/google/callback"
}
```

Or provide the equivalent environment variables (e.g., Docker Compose / systemd):

```bash
ACCORDBIBLE_PUBLIC_URL="https://accordbible.example.com"
GOOGLE_CLIENT_ID="YOUR_CLIENT_ID.apps.googleusercontent.com"
GOOGLE_CLIENT_SECRET="GOCSPX-YOUR_CLIENT_SECRET"
GOOGLE_REDIRECT_URI="https://accordbible.example.com/auth/google/callback"
```

> **Note:** Setting `google_redirect_uri` explicitly is strongly recommended in production behind Nginx, Caddy, or Cloudflare so there is never a scheme (`http` vs `https`) or host mismatch.

Restart the server after updating config:

```bash
sudo systemctl restart accordbible-web
# or for Docker Compose:
docker compose up -d
```

### Step 6: Verify Configuration

Check what your running server is actually sending to Google:

```bash
curl -s https://accordbible.example.com/auth/google/status
```

Expected response:

```json
{
  "configured": true,
  "connected": false,
  "redirect_uri": "https://accordbible.example.com/auth/google/callback"
}
```

Confirm that:
1. `"configured"` is `true`.
2. `"redirect_uri"` matches an entry in **Google Cloud Console → Authorized redirect URIs** **character for character** (same scheme, hostname, port, path, and no trailing slash).

---

## Part 2: Troubleshooting Existing Keys & Blocked Auth URLs

### Quick Diagnostic Table

| Error Shown by Google or AccordBible | Most Likely Cause | Where to Go in Google Cloud Console |
| :--- | :--- | :--- |
| **`Error 400: redirect_uri_mismatch`** | Redirect URI sent by server does not exactly match registered URI | [Clients](https://console.cloud.google.com/auth/clients) → edit client → **Authorized redirect URIs** |
| **`Access blocked: ... has not completed the Google verification process` (`Error 403: access_denied`)** | App is in **Testing** mode and your Google email is not in **Test users** | [Audience](https://console.cloud.google.com/auth/audience) → add **Test users** or click **Publish app** |
| **`This app is blocked`** / **`Error 403: org_internal`** | App set to **Internal**, Workspace admin blocks unverified apps, or wrong scope | [Audience](https://console.cloud.google.com/auth/audience) (switch to **External**) and [Data Access](https://console.cloud.google.com/auth/scopes) |
| **`Error 400: invalid_client`** / **`The OAuth client was not found`** | Wrong Client ID, extra whitespace, deleted client, or wrong GCP project | [Clients](https://console.cloud.google.com/auth/clients) |
| **`Error 400: unauthorized_client`** | Wrong **Application type** (e.g., `Desktop app` used instead of `Web application`) | [Clients](https://console.cloud.google.com/auth/clients) → create a new `Web application` client |
| **`Google token exchange rejected: invalid_client`** | Client secret is wrong, revoked, or rotated | [Clients](https://console.cloud.google.com/auth/clients) → edit client → **Client secrets** |
| **`Google token exchange rejected: redirect_uri_mismatch`** | Redirect URI changed between login and callback (often reverse proxy header mismatch) | Set `google_redirect_uri` explicitly in `accordbibleweb.json` |
| **`Invalid OAuth state`** | Browser cookie blocked, `http` vs `https` mismatch, or `localhost` vs `127.0.0.1` mismatch | Server config + reverse proxy headers (not Google Console) |
| **`failed to refresh Google Drive token`** / disconnects every 7 days | App is in **Testing** mode (7-day refresh token expiry) or user revoked access | [Audience](https://console.cloud.google.com/auth/audience) → **Publish app** |
| **`Google OAuth is not configured on this server`** | `google_client_id` or `google_client_secret` is empty in server config/env | Check `~/accordbible/accordbibleweb.json` and env vars |
| **Connects, but sync fails with API error** | **Google Drive API** is disabled on the project | [Drive API Library](https://console.cloud.google.com/apis/library/drive.googleapis.com) → **Enable** |

---

### Detailed Fixes for Each Error

#### 1. `Error 400: redirect_uri_mismatch` (Most Common)

1. Run `GET /auth/google/status` on your server (or check the server log for `Google OAuth login starting (redirect_uri=...)`).
2. Copy the **exact** `redirect_uri` value returned by your server.
3. Open [Google Auth Platform — Clients](https://console.cloud.google.com/auth/clients) and click your **Web application** client.
4. Under **Authorized redirect URIs**, make sure that exact URL is listed. Common mismatches to check:
   - `http://` vs `https://`
   - Trailing slash (`/callback/` vs `/callback`)
   - `/auth` vs `/auth/google/callback` *(AccordBible Web accepts both on the server, but Google requires an exact match to whatever `/auth/google/login` sends.)*
   - Wrong port (e.g., `:33355` instead of `:33377`, or including `:443` explicitly)
   - `www.example.com` vs `example.com`
   - `127.0.0.1` vs `localhost`
5. Click **Save**. *(Google usually applies changes within a few seconds to 5 minutes.)*

#### 2. `Error 403: access_denied` ("Access blocked: app has not completed the Google verification process")

1. Open [Google Auth Platform — Audience](https://console.cloud.google.com/auth/audience).
2. Look at **Publishing status**:
   - **Option A — Keep in `Testing`:** Under **Test users**, click **+ Add users**, enter the exact Gmail/Google account you are signing in with, and click **Save**.
   - **Option B — Open to any Google account:** Click **Publish app** and confirm. Refresh tokens will no longer expire every 7 days.
3. Try clicking **Connect Google Drive** again in AccordBible Web.

#### 3. "Google hasn't verified this app" Warning Screen

When an app is **In production** (or not yet verified by Google), Google shows a warning screen with **Back to safety**.
- To proceed as a user: click **Advanced** → **Go to `<Your App Name>` (unsafe)** → **Continue**.
- To remove the warning for all public visitors: complete brand verification under [Google Auth Platform — Verification Center](https://console.cloud.google.com/auth/verification) (requires a verified domain and a public Privacy Policy URL).

#### 4. `This app is blocked` or `Error 403: org_internal`

- **`org_internal`:** Your Audience is set to **Internal** (Google Workspace only). Go to [Google Auth Platform — Audience](https://console.cloud.google.com/auth/audience) and switch **User type** to **External**.
- **Blocked by Google Workspace Admin:** If you are signing in with a work or school Google account, your organization's Workspace administrator must trust your app's Client ID in **Google Admin Console → Security → Access and data control → API controls → App Access Control**.
- **Blocked due to extra scopes:** Go to [Google Auth Platform — Data Access](https://console.cloud.google.com/auth/scopes) and remove any unnecessary sensitive or restricted scopes — AccordBible Web **only** needs:
  ```text
  https://www.googleapis.com/auth/drive.appdata
  ```

#### 5. `Invalid OAuth state` (Callback Fails After Google Redirects Back)

This happens when the browser does not send back the `accordbible_oauth_state` cookie:

- **Host mismatch:** Always open the app on the **same hostname** as your `google_redirect_uri` (do not open `http://127.0.0.1:33377` if your redirect URI is `http://localhost:33377/auth/google/callback`).
- **`Secure` cookie on HTTP:** If `public_url` starts with `https://`, AccordBible marks cookies as `Secure`. Accessing the same server directly over plain `http://` will prevent the browser from storing or sending the cookie.
- **Pop-up blockers / strict tracking protection:** If the sign-in pop-up fails or closes unexpectedly, allow pop-ups and cookies for your AccordBible Web domain.

#### 6. Existing Key Worked Before, Then Stopped

1. **7-day token expiry (`Testing` mode):** Move the app to **In production** in [Audience](https://console.cloud.google.com/auth/audience) and reconnect once.
2. **`session_secret` changed on the server:** Changing or regenerating `session_secret` in `accordbibleweb.json` prevents decrypting existing `accordbible_gdrive` cookies. Visitors simply click **Disconnect** / **Connect Google Drive** to sign in again.
3. **Secret deleted or rotated in Google Console:** Open [Clients](https://console.cloud.google.com/auth/clients) → your client → **Client secrets**. Copy an active secret or add a new secret, update `google_client_secret` on the server, and restart.
4. **Google Drive API disabled or project changed:** Confirm the project owning the Client ID also has [Google Drive API](https://console.cloud.google.com/apis/library/drive.googleapis.com) enabled.

#### 7. Rotating / Replacing an Existing Client Secret Safely

1. Open [Google Auth Platform — Clients](https://console.cloud.google.com/auth/clients) and click your client.
2. Click **+ Add secret** (do **not** delete the old secret yet).
3. Update `google_client_secret` in `~/accordbible/accordbibleweb.json` (or `GOOGLE_CLIENT_SECRET` env var).
4. Restart `accordbible-web` and verify `Connect Google Drive` + `SyncNotesNow` work end-to-end.
5. Only after confirming it works, disable/delete the old secret in Google Cloud Console.

---

## Part 3: Reverse Proxy Configuration (Nginx, Caddy, Cloudflare)

If AccordBible Web sits behind a TLS-terminating reverse proxy, forward the real `Host` and `X-Forwarded-Proto` headers **and** set `public_url` / `google_redirect_uri` in `accordbibleweb.json`.

### Nginx Example

```nginx
location / {
    proxy_pass http://127.0.0.1:33377;
    proxy_set_header Host $host;
    proxy_set_header X-Forwarded-Proto $scheme;
    proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
    proxy_http_version 1.1;
    proxy_set_header Upgrade $http_upgrade;
    proxy_set_header Connection "upgrade";
}
```

### Caddy Example

Caddy automatically sets `X-Forwarded-Proto` and preserves `Host`:

```caddyfile
accordbible.example.com {
    reverse_proxy 127.0.0.1:33377
}
```

---

## Part 4: Quick End-to-End Checklist

- [ ] Correct Google Cloud project selected in the top bar
- [ ] **Google Drive API** enabled ([Library link](https://console.cloud.google.com/apis/library/drive.googleapis.com))
- [ ] Scope `https://www.googleapis.com/auth/drive.appdata` added in [Data Access](https://console.cloud.google.com/auth/scopes)
- [ ] Publishing status is **In production**, OR your email is added under **Test users** in [Audience](https://console.cloud.google.com/auth/audience)
- [ ] OAuth client **Application type** is **`Web application`** ([Clients link](https://console.cloud.google.com/auth/clients))
- [ ] **Authorized redirect URIs** contains the exact string returned by `GET /auth/google/status`
- [ ] `google_client_id`, `google_client_secret`, and `google_redirect_uri` saved on the server with no stray spaces or quotes
- [ ] `accordbible-web` restarted after config changes
- [ ] `curl -s https://your-domain/auth/google/status` returns `"configured": true`
