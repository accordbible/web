# Building & Testing (AccordBible Web)

## 1. Prerequisites

- **Go 1.26+** (module targets Go 1.26; pure Go with `CGO_ENABLED=0`)
- **Node.js 22+** and **npm** (for building the Vue 3 + Quasar SPA in `frontend/`)
- *(Optional)* **Docker** & **Docker Compose** for containerized builds
- *(Optional)* **Xcode / `lipo`** on macOS to combine `darwin-arm64` and `darwin-amd64` into a universal binary

---

## 2. Local Development Run

```bash
# 1. Build the Vue 3 + Quasar frontend bundle (embedded into the Go binary via //go:embed)
cd frontend
npm ci
npm run build
cd ..

# 2. Run the Go web server (default http://0.0.0.0:33377)
go run .

# Fast local restart skipping startup data/audio downloads
go run . --skip-sync
```

Open `http://127.0.0.1:33377` in your browser. For configuration flags and environment variables, see [Deployment & Configuration](deployment_and_config.md).

---

## 3. Running Tests

```bash
# Run all Go unit & integration tests (no cache)
go test ./... -count=1

# Run targeted package tests
go test . -count=1
go test ./internal/ai ./internal/api ./internal/deeplink ./internal/config -count=1

# Frontend type-check & production build
cd frontend && npm run build
```

Notable Go test suites in the repository include:
- Root: `web_server_test.go`, `workspace_files_test.go`, `playlist_test.go`, `map_places_test.go`, `map_tiles_test.go`
- `internal/ai/`: `agents_test.go`, `retriever_test.go`
- `internal/api/`: `query_engine_test.go`, `chronology_test.go`
- `internal/config/`: `bible_code_test.go`, `books_test.go`
- `internal/deeplink/`: `deeplink_test.go`
- `internal/db/`: search, commentary, discourse, LXX mapping, morphology, original lookup, reverse interlinear, study HTML, vocabulary, word study, wordnet, and cross-reference tests
- `internal/install/`: `install_test.go`, `modules_test.go`, `delete_audio_test.go`
- `internal/notes/`: `backup_test.go`, `drive_test.go`
- `internal/parser/`: `verse_parser_test.go`, `chapter_md_test.go`, `notes_html_test.go`, `present_verse_test.go`, `reading_test.go`, `word_diff_test.go`

---

## 4. Cross-Platform Release Builds (`scripts/build_all.sh`)

`scripts/build_all.sh` builds the frontend once (unless `--skip-frontend` is passed) and compiles static `CGO_ENABLED=0 -trimpath -ldflags="-w -s"` binaries into `dist/`:

```bash
./scripts/build_all.sh

# Reuse an existing frontend/dist build
./scripts/build_all.sh --skip-frontend
```

Generated artifacts in `dist/`:
- `accordbible-web-linux-amd64`
- `accordbible-web-linux-arm64`
- `accordbible-web-windows-amd64.exe`
- `accordbible-web-windows-arm64.exe`
- `accordbible-web-darwin-arm64`
- `accordbible-web-darwin-amd64`
- `accordbible-web-darwin-universal` *(created automatically when `lipo` is available)*

---

## 5. Docker Build

```bash
docker compose up -d --build
```

The `Dockerfile` uses a 3-stage build (`node:22-alpine` → `golang:1.26-alpine` → `alpine:3.21`) and produces a minimal image with `CGO_ENABLED=0` and a built-in `/health` check.
