package main

import (
	"context"
	"encoding/json"
	"fmt"
	"testing"
	"time"
)

type memDriveFile struct {
	id       string
	name     string
	content  string
	modified time.Time
}

type memDriveAPI struct {
	nextID int
	files  map[string]*memDriveFile
}

func newMemDriveAPI() *memDriveAPI {
	return &memDriveAPI{files: map[string]*memDriveFile{}}
}

func (m *memDriveAPI) seed(name, content string, mod time.Time) string {
	m.nextID++
	id := fmt.Sprintf("f%d", m.nextID)
	m.files[id] = &memDriveFile{id: id, name: name, content: content, modified: mod}
	return id
}

func (m *memDriveAPI) findByName(name string) *memDriveFile {
	for _, f := range m.files {
		if f.name == name {
			return f
		}
	}
	return nil
}

func (m *memDriveAPI) List(_ context.Context) ([]driveAppDataFile, error) {
	out := make([]driveAppDataFile, 0, len(m.files))
	for _, f := range m.files {
		out = append(out, driveAppDataFile{ID: f.id, Name: f.name, ModifiedTime: f.modified})
	}
	return out, nil
}

func (m *memDriveAPI) Get(_ context.Context, id string) (string, error) {
	f, ok := m.files[id]
	if !ok {
		return "", fmt.Errorf("not found: %s", id)
	}
	return f.content, nil
}

func (m *memDriveAPI) Put(_ context.Context, existingID, name, content string) (string, error) {
	if existingID != "" {
		if f, ok := m.files[existingID]; ok {
			f.name = name
			f.content = content
			f.modified = time.Now().UTC()
			return f.id, nil
		}
	}
	return m.seed(name, content, time.Now().UTC()), nil
}

func (m *memDriveAPI) Delete(_ context.Context, id string) error {
	delete(m.files, id)
	return nil
}

func TestWebDriveSyncCanonicalFormatAndBidirectional(t *testing.T) {
	ctx := context.Background()
	api := newMemDriveAPI()
	now := time.Now().UTC()

	// Step 1: Web uploads verse note, notepad, and topic note.
	req := WebDriveSyncRequest{
		Notes: []WebNoteItem{
			{Path: "43_3_16.md", Content: "For God so loved the world", UpdatedAt: now.UnixMilli()},
			{Path: "notepad.md", Content: "My scratchpad", UpdatedAt: now.UnixMilli()},
			{Path: "topics/faith.md", Content: "# Faith\nHebrews 11", UpdatedAt: now.UnixMilli()},
		},
	}
	res, err := syncDriveNotesWithAPI(ctx, req, api)
	if err != nil {
		t.Fatalf("sync 1 failed: %v", err)
	}
	if res.Uploaded != 3 {
		t.Fatalf("expected 3 uploaded, got %d", res.Uploaded)
	}

	// Verify exact Desktop/Mobile Drive filenames & JSON payloads.
	vFile := api.findByName("43_3_16.json")
	if vFile == nil {
		t.Fatalf("expected canonical 43_3_16.json on Drive")
	}
	var vObj map[string]string
	if err := json.Unmarshal([]byte(vFile.content), &vObj); err != nil {
		t.Fatalf("invalid json in 43_3_16.json: %v", err)
	}
	if vObj["verse_id"] != "43_3_16" || vObj["content"] != "For God so loved the world" {
		t.Fatalf("unexpected 43_3_16.json payload: %#v", vObj)
	}

	npFile := api.findByName("topic_notepad.json")
	if npFile == nil {
		t.Fatalf("expected canonical topic_notepad.json on Drive")
	}
	var npObj map[string]string
	_ = json.Unmarshal([]byte(npFile.content), &npObj)
	if npObj["topic"] != "notepad" || npObj["content"] != "My scratchpad" {
		t.Fatalf("unexpected topic_notepad.json payload: %#v", npObj)
	}

	tFile := api.findByName("topic_faith.json")
	if tFile == nil {
		t.Fatalf("expected canonical topic_faith.json on Drive")
	}
	var tObj map[string]string
	_ = json.Unmarshal([]byte(tFile.content), &tObj)
	if tObj["topic"] != "faith" || tObj["content"] != "# Faith\nHebrews 11" {
		t.Fatalf("unexpected topic_faith.json payload: %#v", tObj)
	}

	idxFile := api.findByName("bible_index.json")
	if idxFile == nil {
		t.Fatalf("expected bible_index.json on Drive")
	}
	var idx map[string]bool
	_ = json.Unmarshal([]byte(idxFile.content), &idx)
	if !idx["43_3_16"] {
		t.Fatalf("expected 43_3_16 in bible_index.json, got %#v", idx)
	}

	// Step 2: Desktop/Mobile creates a new note (1_1_1.json) and deletes 43_3_16.json.
	api.seed("1_1_1.json", `{"verse_id":"1_1_1","content":"In the beginning"}`, now.Add(time.Minute))
	_ = api.Delete(ctx, vFile.id)

	// Step 3: Web syncs again with its previous state baseline -> downloads 1_1_1.md, deletes 43_3_16.md.
	res2, err := syncDriveNotesWithAPI(ctx, WebDriveSyncRequest{
		Notes: req.Notes,
		State: res.State,
	}, api)
	if err != nil {
		t.Fatalf("sync 2 failed: %v", err)
	}
	if len(res2.Updated) != 1 || res2.Updated[0].Path != "1_1_1.md" || res2.Updated[0].Content != "In the beginning" {
		t.Fatalf("expected 1_1_1.md download, got %#v", res2.Updated)
	}
	if len(res2.Deleted) != 1 || res2.Deleted[0] != "43_3_16.md" {
		t.Fatalf("expected 43_3_16.md deletion, got %#v", res2.Deleted)
	}

	// Step 4: Web deletes notepad.md locally -> Drive removes topic_notepad.json.
	res3, err := syncDriveNotesWithAPI(ctx, WebDriveSyncRequest{
		Notes: []WebNoteItem{
			{Path: "1_1_1.md", Content: "In the beginning", UpdatedAt: now.Add(time.Minute).UnixMilli()},
			{Path: "topics/faith.md", Content: "# Faith\nHebrews 11", UpdatedAt: now.UnixMilli()},
		},
		State: res2.State,
	}, api)
	if err != nil {
		t.Fatalf("sync 3 failed: %v", err)
	}
	if api.findByName("topic_notepad.json") != nil {
		t.Fatalf("expected topic_notepad.json to be deleted from Drive")
	}
	if res3.Removed != 1 {
		t.Fatalf("expected 1 removed, got %d", res3.Removed)
	}
}

func TestWebDriveSyncMigratesLegacyWebMarkdown(t *testing.T) {
	ctx := context.Background()
	api := newMemDriveAPI()
	now := time.Now().UTC()

	legacyID := api.seed("v_43_3_16.md", "Legacy John 3:16 note", now)
	res, err := syncDriveNotesWithAPI(ctx, WebDriveSyncRequest{
		Notes: []WebNoteItem{
			{Path: "v_43_3_16.md", Content: "Legacy John 3:16 note", UpdatedAt: now.UnixMilli()},
		},
	}, api)
	if err != nil {
		t.Fatalf("legacy migration sync failed: %v", err)
	}
	if api.findByName("43_3_16.json") == nil {
		t.Fatalf("expected legacy file migrated to 43_3_16.json")
	}
	if _, stillExists := api.files[legacyID]; stillExists {
		t.Fatalf("expected legacy v_43_3_16.md removed from Drive")
	}
	if res.State["43_3_16"] == "" {
		t.Fatalf("expected canonical hash state for 43_3_16")
	}
}

func TestWebDriveSyncSavesConflictCopy(t *testing.T) {
	ctx := context.Background()
	api := newMemDriveAPI()
	baseTime := time.Now().UTC().Add(-2 * time.Minute)

	// Initial synced note.
	api.seed("43_3_16.json", `{"verse_id":"43_3_16","content":"Original"}`, baseTime)
	initial, err := syncDriveNotesWithAPI(ctx, WebDriveSyncRequest{
		Notes: []WebNoteItem{{Path: "43_3_16.md", Content: "Original", UpdatedAt: baseTime.UnixMilli()}},
	}, api)
	if err != nil {
		t.Fatalf("initial sync failed: %v", err)
	}

	// Both sides edit offline; remote is newer so local losing copy should be preserved in conflicts/.
	remoteFile := api.findByName("43_3_16.json")
	remoteFile.content = `{"verse_id":"43_3_16","content":"Remote newer edit"}`
	remoteFile.modified = baseTime.Add(2 * time.Minute)

	res, err := syncDriveNotesWithAPI(ctx, WebDriveSyncRequest{
		Notes: []WebNoteItem{{Path: "43_3_16.md", Content: "Local older edit", UpdatedAt: baseTime.Add(time.Minute).UnixMilli()}},
		State: initial.State,
	}, api)
	if err != nil {
		t.Fatalf("conflict sync failed: %v", err)
	}
	if res.Conflicts != 1 {
		t.Fatalf("expected 1 conflict, got %d", res.Conflicts)
	}
	if len(res.ConflictCopies) != 1 || res.ConflictCopies[0].Content != "Local older edit" {
		t.Fatalf("expected losing local copy saved in conflicts/, got %#v", res.ConflictCopies)
	}
	if len(res.Updated) != 1 || res.Updated[0].Content != "Remote newer edit" {
		t.Fatalf("expected remote newer copy downloaded, got %#v", res.Updated)
	}
}
