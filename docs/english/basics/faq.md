# FAQ & Troubleshooting

## Installation & Startup

### macOS says "AccordBible.app cannot be opened because the developer cannot be verified"
If you downloaded an unsigned or ad-hoc signed build, macOS Gatekeeper may block it on first launch. Right-click (or Control-click) `AccordBible.app` in Finder, choose **Open**, and click **Open** in the confirmation dialog (or run `xattr -cr /Applications/AccordBible.app` in Terminal).

### Does AccordBible work offline?
Yes. Once the initial library download to `~/accordbible/data/` completes, all Bible reading, original-language tooltips, 30+ commentaries, cross-references, morphology, lexicons, dictionaries, maps, notes, and pure-Go exports work 100% offline. If GitHub is unreachable on launch, the app starts normally using your local files.

### I already have `~/accordbible/data/` from AccordBible Web or UniqueBible. Will it re-download everything?
No. On first launch, AccordBible scans your existing `~/accordbible/data/` files and records them in `~/accordbible/.installed_manifest.json` without re-downloading.

---

## Search & AI

### Why does Semantic Search say Ollama is unavailable?
Semantic search requires [Ollama](https://ollama.com/download) running locally with the `paraphrase-multilingual` embedding model installed:
```bash
ollama pull paraphrase-multilingual
```
Make sure the Ollama service is running in the background before running a Semantic Search.

### Why is an AI CLI (`agy`, `claude`, `grok`, `codex`) disabled in AccordBible Agents?
AccordBible only enables CLIs that are installed and executable on your system (`PATH`, `~/.local/bin`, `~/.grok/bin`, `/opt/homebrew/bin`, `/usr/local/bin`, or `~/.nvm`). Install and sign in to the CLI in your terminal, then restart AccordBible (or reopen the Agents tab). See [AccordBible Agents](../agents/README.md#supported-local-clis) for download links and sign-in details.

---

## Notes & Sync

### Where are my notes stored?
All verse, chapter, and book notes plus your global `notepad.md` and topic notes (`~/accordbible/notes/topics/*.md`) are stored as plain Markdown files inside `~/accordbible/notes/` and sync with Google Drive automatically (after saving, on startup, and every minute in the background) as well as manually.

### What happens if there is a Google Drive sync conflict?
AccordBible never silently overwrites conflicting edits. If both local and remote versions of a note changed since the last sync, a conflict copy is saved in `~/accordbible/notes/conflicts/` so you can review and merge both versions safely. For step-by-step instructions on creating your Google Client ID and Client Secret, see [Notes, Notepad & Google Drive Sync](../tools/tool_notes_notepad.md#google-drive-two-way-sync).

---

## Custom Resources

### How do I add my own `.bible`, `.commentary`, or `.book` files?
Place them in the appropriate subfolder under `~/accordbible/data_custom/` (for example, `~/accordbible/data_custom/bibles/` or `~/accordbible/data_custom/commentaries/`), then click **Settings → Rescan resources** (or restart the app). See [Custom Resources](../integrations/custom_resources.md).
