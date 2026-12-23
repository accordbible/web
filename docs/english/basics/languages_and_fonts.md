# Languages, Fonts & Appearance

AccordBible is built for extended, comfortable reading across English, Traditional Chinese, Simplified Chinese, biblical Hebrew/Aramaic, and Koine Greek—with bundled original-language fonts, live theme customization, and Dark Mode adaptation.

---

## User Guide

### UI Language & Accents

Open **Settings → Appearance** to configure language and pronunciation preferences:

- **Language (`ui_language`)**:
  - **English** (`eng`)
  - **繁體中文 — Traditional Chinese** (`tc`)
  - **简体中文 — Simplified Chinese** (`sc`)
  Changing this immediately updates menus, toolbars, tool labels, book abbreviations/names, brand title (`AccordBible` / `同心聖經` / `同心圣经`), documentation links, and localized default commentary lookups.
- **English Accent (`english_accent`)**: `american` (default) or `british`.
- **Chinese Accent (`chinese_accent`)**: `mandarin` (default) or `cantonese`.

---

### Typography & Reading Comfort

In **Settings → Appearance**, sliders preview live while the dialog is open:

| Setting | Key | Range | Default | Step |
|---|---|---|---|---|
| **Font Size (%)** | `font_size` | `50%` – `200%` | `100%` | `5%` |
| **Line Height** | `line_height` | `1.2` – `2.2` | `1.6` | `0.1` |
| **Reading Width** | `max_reading_width` | `Full` (`0`) or `480px` – `1200px` | `Full` (`0`) | `40px` |

- **Reverse Interlinear (`reverse_interlinear`)**: On a translation, renders the original word as a superscript after each tagged word. On `AHGB`, `ARLXX`, and `ARLXX-a`, shows the English gloss the same way.
- **Larger Interlinear (`bigger_interlinear`)**: Renders reverse interlinear words and mapped Septuagint partner words at full inline size after a space instead of superscript.
- **Verse Display Limit (`verses_limit`)**: `1` – `50000` (default `2000`). Limits the maximum verses rendered at once.

---

### Dark Mode & Custom Theme Colors

- **Dark Mode (`dark_mode`)**: Toggle via **Settings → Toggle Features → Dark Mode** or the Command Palette (`Ctrl+K` / `Cmd+K` → `> Dark Mode`). Adapts both UI chrome and Bible/tooltip CSS variables (`--bm-bg-hover`, `--bm-ref-color`, `--bm-gloss-color`, `--bm-partner-color`, `--bm-sn-color`, `--bm-tooltip-bg`, `--bm-tooltip-text`, `--bm-clid-color`, `--bm-ckind-color`, `--bm-pfunc-color`).
- **Custom Theme Colors**: Pickers in **Settings → Appearance**:
  - **Primary** (`primary_color`, default `#827e67`)
  - **Secondary** (`secondary_color`, default `#b8b158`)
  - **Negative** (`negative_color`, default `#ff384f`)
- **Highlight Category Labels (`highlight_labels`)**: Rename any verse highlight color category right inside **Settings → Appearance**. Leave blank to use the localized default label.

---

### Bundled Original-Language Fonts

You do **not** need to install system fonts to read pointed Hebrew or polytonic Greek. AccordBible bundles:

- **Hebrew / Aramaic (`Ezra SIL`)** — Bundled via `sileot.ttf` (plus `sileotsr.ttf` in assets). Full support for niqqud vowel points, cantillation marks, and Right-to-Left (`direction: rtl; unicode-bidi: isolate;`) rendering in `AHGB*` editions and Lexicons.
- **Koine Greek (`KoineGreek`)** — Bundled via `KoineGreek.ttf` for `<kgrk>` elements.
- **Standard Polytonic Greek (`<grk>`, `<gu>`)** — Uses system fallback stack: `'SBL Greek', 'Galatia SIL', 'Gentium Plus', 'Times New Roman', serif`.
- **UI & Prose** — Quasar Roboto / system sans-serif and CJK fallbacks (with `nunito-v16-latin-regular.woff2` also present in `frontend/src/assets/fonts/`).

---

### Platform Differences

- **Web**: Fonts are served as hashed Vite static assets from the web server and cached by your browser. All language/theme settings are persisted in browser `localStorage` (`accordbible_web_settings_v1`).
- **Desktop**: Fonts are embedded directly in the Wails app bundle. Preferences are stored in `~/accordbible/accordbible.json`.
- **Mobile**: Same embedded font rendering; respects iOS safe-area insets (`.bm-ios`).

---

## Developer Reference

### Backend i18n (`internal/i18n/translations.go`)

Translations are embedded at compile time using Go's `//go:embed`:

```go
//go:embed translations_data.json
var translationsJSON []byte

type TranslationBundle struct {
	Eng map[string]string `json:"eng"`
	TC  map[string]string `json:"tc"`
	SC  map[string]string `json:"sc"`
}
```

- `i18n.Get(lang, key string) string` — Returns the localized string for `"tc"`, `"sc"`, or default `"eng"`, falling back to `key` if missing.
- `i18n.Bundle() TranslationBundle` — Returned to the frontend via the `GetTranslations` Go RPC.

### Frontend Translation & Book Naming (`appStore.ts`)

- `store.t(key: string): string` — Looks up `this.translations[this.settings.ui_language || 'eng'][key] || key`.
- `store.bookName(b: number, full = false, bible?: string): string` — Resolves localized book abbreviations/full names from `store.booksData.abbrev[lang][String(b)]`, handling Septuagint Esdras numbering (`b === 77` mapped to `76` when `esdrasAs77[version]` is `true`).
- `store.highlightCategoryLabel(colorKey: string): string` — Checks `settings.highlight_labels[colorKey]` first, then falls back to `store.t(highlightPalette[colorKey].label)`.

### Theme Application (`store.applyTheme()`)

Called on boot, on every `saveSettings()`, and live via a `watch()` in `SettingsDialog.vue`:

- `Dark.set(!!this.settings.dark_mode)`
- `setCssVar('primary', this.settings.primary_color || '#827e67')`
- `setCssVar('secondary', this.settings.secondary_color || '#b8b158')`
- `setCssVar('negative', this.settings.negative_color || '#ff384f')`
- `document.documentElement.style.fontSize = '${size}%'` (clamped `50`–`200`)
- `--bm-line-height` (clamped `1.2`–`2.4`, default `1.6`)
- `--bm-max-reading-width` (`${mw}px` when `>= 400`, otherwise `none`)
- `document.body.classList.toggle('bm-bigger-interlinear', this.settings.bigger_interlinear === true)`

### CSS Font & Semantic Tag Rules ([bible.css](file:///Users/admin/dev/web/frontend/src/assets/css/bible.css))

```css
@font-face {
  font-family: 'Ezra SIL';
  src: url('../fonts/sileot.ttf') format('truetype');
}
@font-face {
  font-family: 'KoineGreek';
  src: url('../fonts/KoineGreek.ttf') format('truetype');
}
```

| HTML Tag(s) | Font Family | Direction |
|---|---|---|
| `heb`, `bdbheb`, `bdbarc`, `hu` | `'Ezra SIL', 'SBL Hebrew', serif` | `rtl` (`unicode-bidi: isolate`) |
| `grk`, `gu` | `'SBL Greek', 'Galatia SIL', 'Gentium Plus', 'Times New Roman', serif` | `ltr` |
| `kgrk` | `'KoineGreek', serif` | `ltr` |
| `ref0` | `'SBL Greek', 'Galatia SIL', 'Gentium Plus', 'Ezra SIL', 'SBL Hebrew', serif` | inline |

### Adding New Translation Keys

1. Add the key and its `eng`, `tc`, and `sc` values to `internal/i18n/translations_data.json`.
2. Reference it in Vue components via `store.t('Your Key')` or in Go via `i18n.Get(lang, "Your Key")`.
3. Rebuild the Go server/app so `//go:embed translations_data.json` picks up the updated JSON.
