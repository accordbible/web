# Custom Resources (`~/accordbible/data_custom/`)

AccordBible automatically creates and scans `~/accordbible/data_custom/` on startup so you can add your own Bible translations, commentaries, reference books, clause databases, and audio files alongside the built-in library.

---

## Supported Custom Folders

Place your custom files in the matching subdirectory under `~/accordbible/data_custom/`:

| Subdirectory | File / Format | Purpose |
|---|---|---|
| `~/accordbible/data_custom/bibles/` | `*.bible` (SQLite) | Custom Bible translations |
| `~/accordbible/data_custom/commentaries/` | `*.commentary` (SQLite) | Custom commentaries |
| `~/accordbible/data_custom/books/` | `*.book` (SQLite) + media | Custom reference books and `/bookmedia/` assets |
| `~/accordbible/data_custom/clauses/` | `*.clause` (SQLite) | Custom clause/discourse modules |
| `~/accordbible/data_custom/audio/` | Audio folders (`mp3`, etc.) | Custom Bible audio recordings |

---

## Discovering New Resources

After copying files into `~/accordbible/data_custom/`:
- Click **Settings → Rescan resources** (or restart AccordBible).
- Custom resources appear automatically in the Bible, Commentary, Book, and Audio selectors, and can also be queried via `.resources` in Quick Search or the Local HTTP API.
