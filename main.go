package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/accordbible/web/internal/db"
	"github.com/accordbible/web/internal/install"
)

func main() {
	var (
		configFlag         = flag.String("config", "", "Path to accordbibleweb.json (defaults to ~/accordbible/accordbibleweb.json)")
		hostFlag           = flag.String("host", "", "Bind host override (default 0.0.0.0)")
		portFlag           = flag.Int("port", 0, "Bind port override (default 33377)")
		dataDirFlag        = flag.String("data-dir", "", "AccordBible data root override (default ~/accordbible)")
		skipSync           = flag.Bool("skip-sync", false, "Skip startup data sync (for fast local dev restarts)")
		skipAudioSync      = flag.Bool("skip-audio-sync", false, "Skip startup audio & podcast sync")
		setupOnly          = flag.Bool("setup-only", false, "Sync all data (and audio unless --skip-audio-sync) and exit without starting the server")
		audioEnglishAccent = flag.String("audio-english-accent", "", "Preferred English audio accent: american or british (default american)")
		audioChineseAccent = flag.String("audio-chinese-accent", "", "Preferred Chinese audio accent: mandarin or cantonese (default mandarin)")
		audioModules       = flag.String("audio-modules", "", "Comma-separated allowlist of audio modules to sync (e.g. AHB,AGNT,NET,Podcast); empty syncs all")
	)
	flag.Parse()

	webCfg, cfgPath, err := loadWebConfig(*configFlag)
	if err != nil {
		log.Fatalf("load config: %v", err)
	}
	if *hostFlag != "" {
		webCfg.Host = *hostFlag
	}
	if *portFlag > 0 {
		webCfg.Port = *portFlag
	}
	if *dataDirFlag != "" {
		webCfg.DataRoot = *dataDirFlag
	}
	if *skipSync {
		webCfg.SyncOnStart = false
	}
	if *skipAudioSync {
		webCfg.SyncAudio = false
	}
	if strings.TrimSpace(*audioEnglishAccent) != "" {
		webCfg.AudioEnglishAccent = normalizeEnglishAccent(*audioEnglishAccent)
	}
	if strings.TrimSpace(*audioChineseAccent) != "" {
		webCfg.AudioChineseAccent = normalizeChineseAccent(*audioChineseAccent)
	}
	if strings.TrimSpace(*audioModules) != "" {
		webCfg.AudioModules = parseCSVList(*audioModules)
	}

	log.Printf("AccordBible Web starting (config: %s, data: %s)", cfgPath, webCfg.DataRoot)

	app := NewAppWithBaseDir(webCfg.DataRoot)
	app.ctx = context.Background()

	if *setupOnly {
		runStartupSync(app, webCfg)
		db.CloseAll()
		log.Printf("Setup complete (--setup-only); exiting without starting HTTP server.")
		return
	}

	// Always ensure all available data (and updates) are downloaded before launching the server.
	if webCfg.SyncOnStart {
		runStartupSync(app, webCfg)
	} else {
		log.Printf("Startup data sync skipped (--skip-sync / ACCORDBIBLE_SKIP_SYNC)")
	}

	app.cfg.ScanResources()
	log.Printf("Pre-warming original-language morphology index...")
	app.WarmOriginalLookup()

	srv := NewWebServer(webCfg, app)
	addr := fmt.Sprintf("%s:%d", webCfg.Host, webCfg.Port)
	httpSrv := &http.Server{
		Addr:              addr,
		Handler:           srv.Handler(),
		ReadHeaderTimeout: 15 * time.Second,
	}

	go func() {
		log.Printf("AccordBible Web listening on http://%s", addr)
		if webCfg.IsLocalOpenMode() {
			log.Printf("  Access mode: LOCAL OPEN (custom_access_token and developer_access_token are both empty -> full data_custom & agent access)")
		} else {
			if webCfg.CustomToken != "" {
				log.Printf("  Custom access token: ENABLED (data_custom + agents=%v)", webCfg.CustomAccessAgents)
			}
			if webCfg.AgentToken != "" {
				log.Printf("  Developer access token: ENABLED (data_custom + agents=%v)", webCfg.DeveloperAccessAgents)
			}
		}
		if webCfg.GoogleConfigured() {
			log.Printf("  Per-user Google Drive notes sync: ENABLED")
		}
		if err := httpSrv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server error: %v", err)
		}
	}()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	<-sigCh
	log.Printf("Shutting down AccordBible Web...")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = httpSrv.Shutdown(ctx)
	db.CloseAll()
}

// runStartupSync downloads all missing or updated AccordBible libraries (and optionally audio/podcasts)
// before the HTTP listener starts serving requests.
func runStartupSync(app *App, webCfg WebConfig) {
	ctx := context.Background()
	log.Printf("Syncing all AccordBible libraries from accordbible/data (SelectiveMode=false)...")
	lastStage := ""
	report := install.Prepare(ctx, install.Request{
		UserDir:       app.cfg.UserDir,
		DataDir:       app.cfg.DataDir,
		CustomDir:     app.cfg.CustomDir,
		CustomToken:   webCfg.DeveloperDataToken,
		SelectiveMode: false,
		BeforeReplace: func() { db.CloseAll() },
		Progress: func(p install.Progress) {
			if p.Phase != "" && p.Phase != lastStage {
				lastStage = p.Phase
				log.Printf("  [sync] %s: %s", p.Phase, p.Name)
			}
		},
	})
	log.Printf("Library sync finished: changed=%d seeded=%d skipped=%d errors=%d",
		report.Changed, report.Seeded, report.Skipped, len(report.Errors))
	for _, e := range report.Errors {
		log.Printf("  [sync warning] %s", e)
	}

	if webCfg.SyncAudio {
		log.Printf("Syncing audio & podcast catalogs (english=%s, chinese=%s, modules=%v)...",
			webCfg.AudioEnglishAccent, webCfg.AudioChineseAccent, webCfg.AudioModules)
		choices := install.AudioChoicesWithCustom(ctx, app.cfg.DataDir, app.cfg.CustomDir, webCfg.DeveloperDataToken)
		selected := selectAudioChoicesForSync(choices, webCfg)
		for _, ch := range selected {
			label, _ := ch["label"].(string)
			installed, _ := ch["installed"].(bool)
			if strings.TrimSpace(label) == "" || installed {
				continue
			}
			log.Printf("  [audio sync] %s", label)
			ar := install.Prepare(ctx, install.Request{
				UserDir:     app.cfg.UserDir,
				DataDir:     app.cfg.DataDir,
				CustomDir:   app.cfg.CustomDir,
				CustomToken: webCfg.DeveloperDataToken,
				AudioLabel:  label,
			})
			for _, e := range ar.Errors {
				log.Printf("  [audio warning] %s: %s", label, e)
			}
		}
	}
}

// selectAudioChoicesForSync filters catalog entries by webCfg.AudioModules (if set)
// and deduplicates variants sharing the same module folder (e.g. American vs British,
// Mandarin vs Cantonese, fast/normal vs slow) so each module is downloaded once.
func selectAudioChoicesForSync(choices []map[string]any, webCfg WebConfig) []map[string]any {
	allowAll := true
	allowed := map[string]bool{}
	for _, m := range webCfg.AudioModules {
		s := strings.ToLower(strings.TrimSpace(m))
		if s == "" {
			continue
		}
		if s == "*" || s == "all" {
			allowAll = true
			allowed = nil
			break
		}
		allowAll = false
		allowed[s] = true
	}

	engPref := normalizeEnglishAccent(webCfg.AudioEnglishAccent)
	chiPref := normalizeChineseAccent(webCfg.AudioChineseAccent)

	type group struct {
		key   string
		items []map[string]any
	}
	var groups []group
	groupIdx := map[string]int{}

	for _, ch := range choices {
		label, _ := ch["label"].(string)
		mod, _ := ch["module"].(string)
		isCustom, _ := ch["custom"].(bool)
		if strings.TrimSpace(label) == "" || strings.TrimSpace(mod) == "" {
			continue
		}
		if !allowAll && !allowed[strings.ToLower(strings.TrimSpace(mod))] {
			continue
		}
		key := fmt.Sprintf("%t|%s", isCustom, strings.ToLower(strings.TrimSpace(mod)))
		idx, ok := groupIdx[key]
		if !ok {
			idx = len(groups)
			groupIdx[key] = idx
			groups = append(groups, group{key: key})
		}
		groups[idx].items = append(groups[idx].items, ch)
	}

	out := make([]map[string]any, 0, len(groups))
	for _, g := range groups {
		if len(g.items) == 1 {
			out = append(out, g.items[0])
			continue
		}
		best := g.items[0]
		bestScore := -1
		for _, ch := range g.items {
			lbl := strings.ToLower(fmt.Sprint(ch["label"]))
			score := 0
			if engPref == "american" && strings.Contains(lbl, "american") {
				score += 10
			} else if engPref == "british" && strings.Contains(lbl, "british") {
				score += 10
			}
			if chiPref == "mandarin" && (strings.Contains(lbl, "mandarin") || strings.Contains(lbl, "putonghua")) {
				score += 10
			} else if chiPref == "cantonese" && strings.Contains(lbl, "cantonese") {
				score += 10
			}
			// Always prefer normal/fast speed on the server; visitors adjust playback
			// speed client-side (0.5x-2x) in their own browser.
			if strings.Contains(lbl, "fast") || strings.Contains(lbl, "normal") {
				score += 5
			}
			if score > bestScore {
				bestScore = score
				best = ch
			}
		}
		out = append(out, best)
	}
	return out
}
