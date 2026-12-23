# Reference Books (`Books`)

The **Reference Books** tool gives you an offline reader for SQLite-backed `.book` study books and custom books, complete with searchable book and chapter dropdowns, full-book text search, embedded images and media, cross-book links, and clickable Scripture references.

---

## User Guide

### What It Does
- **Offline Book Library**: Reads `.book` SQLite reference books stored in `~/accordbible/data/books/` and custom books in `~/accordbible/data_custom/books/`.
- **Fast Chapter Navigation**: Searchable dropdowns for both **Book** title and **Chapter** heading, plus **Previous / Next** chapter buttons.
- **In-Book Search**: Search across every chapter of the currently open book and click any snippet hit to jump straight to that chapter.
- **Rich Content**: Renders embedded images (`/dbimage/` from `images.sqlite`), book media (`/bookmedia/`), cross-book links, and clickable Bible references that open directly in the Bible pane.
- **Clipboard Copy**: Copy the plain text of the current chapter in one click.

### Step-by-Step Usage
1. Open **Books** from the **Left Drawer → Search & Reference** or from a Tool Tab `+` menu.
2. Select a book from the first searchable dropdown. (The last opened book is remembered in `favorite_book`.)
3. Use the **Chapter dropdown** or **Previous** (`chevron_left`) / **Next** (`chevron_right`) buttons to move through the book.
4. Type a keyword into **Search this book** and press **Enter** (or click the **Search** icon) to list matching chapters with snippets. Click any hit to open that chapter scrolled to the top.
5. Click the **Copy** icon (`content_copy`) to copy the current chapter's plain text to the clipboard.

### UI Differences Across Platforms
- **Desktop**: Reads local `.book` SQLite databases directly via Go backend; embedded images and media are served over the local asset server.
- **Web**: Same reader UI; images are served from `/dbimage/` and media from `/bookmedia/`.
- **Mobile**: Book and chapter selectors use `bm-one-line` compact layout with flexible min-widths so navigation stays usable on narrow screens. The top toolbar hides in minimal reader mode (`bm-minimal-hide`).

### Tips
- **Install more books**: Open **Settings → Manage Modules → Books** to download additional optional `.book` modules or remove ones you no longer need. See [Manage Modules](tool_manage_modules.md).
- **Short queries**: English/ASCII in-book search requires at least **2 characters**; CJK (non-ASCII) queries work from **1 character**.

---

## Developer Reference

### Architecture & Key Files
| Layer | File | Responsibility |
| :--- | :--- | :--- |
| **UI Component** | `frontend/src/components/tools/ReferenceToolsView.vue` | Renders `tab.title === 'Books'` selectors, search bar, hits list, HTML host (`bm-study-html bm-book`), and copy action |
| **Go RPCs** | `app.go` | `ListReferenceBooks()`, `GetBookChapters(bookName)`, `SearchBook(bookName, query)`, `GetBookContent(bookName, rowID)` |
| **DB Layer** | `internal/db/books_test.go`, `internal/db/book_search_test.go`, `internal/db/booklist_test.go` | Book enumeration, chapter list, search, and content tests |
| **Media Routes** | `web_server.go` | Serves `/dbimage/<rel>` (`images.sqlite`) and `/bookmedia/<rel>` |

### Go RPC Methods (`callGo<T>(...)`)
- `ListReferenceBooks()` → `string[]`
- `GetBookChapters(bookName)` → `{ id: number; title: string }[]`
- `SearchBook(bookName, query)` → `{ id: number; title: string; snippet: string }[]`
- `GetBookContent(bookName, rowID)` → HTML string

### State & Persistence
- `store.settings.favorite_book` — Last selected book title.
- `props.tab.query` — Encoded as `bookName:::chapterTitle` (or `bookName`) so tabs reopen to the exact chapter.
- `bookHost.__bmOpenBook` — Callback attached to the rendered HTML container so internal cross-book links can navigate directly between installed books and chapters.

### Edge Cases & Maintenance Notes
- **Missing linked book**: If an internal link targets a book not in `store.resources.books`, the UI notifies `Book not installed: <name>` instead of failing silently.
- **Scroll reset**: `scrollBookTop()` resets both the `q-scroll-area` vertical scroll offset and calls `scrollIntoView({ block: 'start' })` on `bookHost`.
- **Live catalog refresh**: Opening the Book or Chapter dropdown triggers `refreshBooks()` / `refreshBookChapters()` so newly installed or removed `.book` files appear without restarting.
