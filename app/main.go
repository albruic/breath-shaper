// Breath Shaper - MIDI middleware for wind controllers (e.g. Odisei Travel Clarinet).
//
//	wind controller -> Breath Shaper -> virtual MIDI port -> DAW
//
// The window is a local web page (http://127.0.0.1:47290) opened in an app window
// of Edge or Chrome; the MIDI work is done by this program.
package main

import (
	"embed"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"net"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"syscall"
	"time"
)

const Version = "2.2.0-test4"

//go:embed ui
var uiFiles embed.FS

type App struct {
	mu       sync.Mutex // guards sess, running, status
	proc     *Processor
	backend  Backend
	sess     Session
	running  bool
	status   string
	settFile string
	saveMu   sync.Mutex
}

func settingsPath() string {
	dir, err := os.UserConfigDir()
	if err != nil {
		dir = "."
	}
	return filepath.Join(dir, "Breath Shaper", "settings.json")
}

func (a *App) load() Settings {
	s := DefaultSettings()
	if b, err := os.ReadFile(a.settFile); err == nil {
		json.Unmarshal(b, &s)
	}
	s.Sanitize()
	return s
}

func (a *App) save() {
	a.saveMu.Lock()
	defer a.saveMu.Unlock()
	s := a.proc.Settings()
	os.MkdirAll(filepath.Dir(a.settFile), 0o755)
	b, _ := json.MarshalIndent(s, "", "  ")
	tmp := a.settFile + ".tmp"
	if os.WriteFile(tmp, b, 0o644) == nil {
		os.Rename(tmp, a.settFile)
	}
}

func (a *App) start() error {
	a.stop()
	s := a.proc.Settings()
	if s.InPort == "" || s.OutPort == "" {
		return errors.New("choose an input and an output port")
	}
	if s.InPort == s.OutPort {
		return errors.New("input and output must be different ports")
	}
	var sess Session
	sess, err := a.backend.Open(s.InPort, s.OutPort, a.proc.Handle)
	a.mu.Lock()
	defer a.mu.Unlock()
	if err != nil {
		a.status = err.Error()
		return err
	}
	a.sess = sess
	a.proc.SetOutput(sess.Send)
	a.running = true
	a.status = fmt.Sprintf("%s -> %s", s.InPort, s.OutPort)
	fmt.Println("Running:", a.status)
	return nil
}

func (a *App) stop() {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.sess != nil {
		a.proc.SetOutput(nil)
		a.sess.Close()
		a.sess = nil
	}
	a.running = false
	a.status = "Stopped"
}

func (a *App) state() map[string]any {
	ins, outs, err := a.backend.Ports()
	a.mu.Lock()
	running, status := a.running, a.status
	link := ""
	if s, ok := a.sess.(interface{ Link() string }); ok {
		link = s.Link()
	}
	a.mu.Unlock()
	st := map[string]any{
		"version": Version, "os": runtime.GOOS,
		"settings": a.proc.Settings(),
		"inputs":   nonNil(ins), "outputs": nonNil(outs),
		"running": running, "status": status,
	}
	if err != nil {
		st["portError"] = err.Error()
	}
	if b, ok := a.backend.(interface{ Bluetooth() string }); ok {
		// Windows: the program looks for Bluetooth instruments itself. The page knows these
		// answers from the Android version.
		st["bluetooth"], st["bt"], st["status_key"], st["status_arg"] = true, b.Bluetooth(), "", ""
		if link != "" {
			st["running"], st["status_key"], st["status_arg"] = false, link, a.proc.Settings().InPort
		}
	}
	if b, ok := a.backend.(interface{ Virtual() (string, string) }); ok {
		// Windows: can the program create its own port, and otherwise why not?
		st["virtual"], st["virtualDetail"] = b.Virtual()
	}
	return st
}

// quit ends the program properly: notes off, then our own port taken away.
func (a *App) quit() {
	a.stop()
	if b, ok := a.backend.(interface{ Quit() }); ok {
		b.Quit()
	}
	os.Exit(0)
}

func nonNil(s []string) []string {
	if s == nil {
		return []string{}
	}
	return s
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	json.NewEncoder(w).Encode(v)
}

// guard refuses requests from other web sites (DNS rebinding, cross-site POST).
func guard(port int, h http.Handler) http.Handler {
	okHosts := map[string]bool{
		fmt.Sprintf("127.0.0.1:%d", port): true,
		fmt.Sprintf("localhost:%d", port): true,
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !okHosts[r.Host] {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		if r.Method != http.MethodGet && r.Header.Get("X-Breath-Shaper") != "1" {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		h.ServeHTTP(w, r)
	})
}

func (a *App) routes() http.Handler {
	mux := http.NewServeMux()
	sub, _ := fs.Sub(uiFiles, "ui")
	mux.Handle("/", http.FileServer(http.FS(sub)))
	mux.HandleFunc("/api/state", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, a.state())
	})
	mux.HandleFunc("/api/settings", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "POST only", http.StatusMethodNotAllowed)
			return
		}
		body := map[string]json.RawMessage{}
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<16)).Decode(&body); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		delete(body, "in_port") // ports change only through /api/start
		delete(body, "out_port")
		presets, change := body["presets"]
		delete(body, "presets") // a fresh copy below: other copies of the settings share the old one
		patch, _ := json.Marshal(body)
		s := a.proc.Update(func(s *Settings) {
			json.Unmarshal(patch, s)
			if change && len(presets) > 0 && presets[0] == '[' {
				s.Presets = presets
			}
		})
		a.save()
		writeJSON(w, s)
	})
	mux.HandleFunc("/api/start", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			In  string `json:"in"`
			Out string `json:"out"`
		}
		if r.Method != http.MethodPost || json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<16)).Decode(&req) != nil {
			http.Error(w, "bad request", http.StatusBadRequest)
			return
		}
		a.proc.Update(func(s *Settings) { s.InPort, s.OutPort = req.In, req.Out })
		a.save()
		a.start()
		writeJSON(w, a.state())
	})
	mux.HandleFunc("/api/stop", func(w http.ResponseWriter, r *http.Request) {
		a.stop()
		writeJSON(w, a.state())
	})
	mux.HandleFunc("/api/bluetooth", func(w http.ResponseWriter, r *http.Request) {
		if b, ok := a.backend.(interface{ SearchBluetooth() }); ok && r.Method == http.MethodPost {
			b.SearchBluetooth()
		}
		writeJSON(w, a.state())
	})
	mux.HandleFunc("/api/quit", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, map[string]bool{"ok": true})
		go func() { time.Sleep(200 * time.Millisecond); a.quit() }()
	})
	mux.HandleFunc("/api/monitor", func(w http.ResponseWriter, r *http.Request) {
		fl, ok := w.(http.Flusher)
		if !ok {
			http.Error(w, "streaming unsupported", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "text/event-stream")
		w.Header().Set("Cache-Control", "no-store")
		t := time.NewTicker(33 * time.Millisecond)
		defer t.Stop()
		var last Monitor
		first := true
		for {
			select {
			case <-r.Context().Done():
				return
			case <-t.C:
			}
			m := a.proc.Monitor()
			if m == last && !first {
				continue
			}
			last, first = m, false
			b, _ := json.Marshal(m)
			fmt.Fprintf(w, "data: %s\n\n", b)
			fl.Flush()
		}
	})
	return mux
}

// openWindow opens the page in an app window (Edge/Chrome) or the default browser.
func openWindow(url string) {
	app := "--app=" + url
	size := "--window-size=1000,900"
	var candidates []string
	switch runtime.GOOS {
	case "windows":
		for _, env := range []string{"ProgramFiles(x86)", "ProgramFiles", "LocalAppData"} {
			if d := os.Getenv(env); d != "" {
				candidates = append(candidates,
					filepath.Join(d, `Microsoft\Edge\Application\msedge.exe`),
					filepath.Join(d, `Google\Chrome\Application\chrome.exe`))
			}
		}
	case "darwin":
		candidates = []string{"/Applications/Google Chrome.app/Contents/MacOS/Google Chrome",
			"/Applications/Microsoft Edge.app/Contents/MacOS/Microsoft Edge"}
	default:
		for _, n := range []string{"google-chrome", "chromium", "chromium-browser", "microsoft-edge", "brave-browser"} {
			if p, err := exec.LookPath(n); err == nil {
				candidates = append(candidates, p)
			}
		}
	}
	for _, c := range candidates {
		if _, err := os.Stat(c); err == nil {
			if exec.Command(c, app, size).Start() == nil {
				return
			}
		}
	}
	switch runtime.GOOS {
	case "windows":
		exec.Command("rundll32", "url.dll,FileProtocolHandler", url).Start()
	case "darwin":
		exec.Command("open", url).Start()
	default:
		exec.Command("xdg-open", url).Start()
	}
}

func main() {
	port := flag.Int("port", 47290, "local port of the window")
	noWindow := flag.Bool("no-window", false, "do not open the window")
	demo := flag.Bool("demo", false, "simulate a wind controller (no MIDI needed)")
	flag.Parse()
	url := fmt.Sprintf("http://127.0.0.1:%d/", *port)

	fmt.Printf("Breath Shaper %s\n", Version)
	ln, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", *port))
	if err != nil {
		// Probably already running: just show its window.
		fmt.Println("Breath Shaper is already running - opening its window.")
		if !*noWindow {
			openWindow(url)
		}
		time.Sleep(1500 * time.Millisecond)
		return
	}

	a := &App{settFile: settingsPath(), status: "Stopped"}
	if *demo {
		a.backend = demoBackend{}
		a.settFile = filepath.Join(os.TempDir(), "breath-shaper-demo.json")
	} else {
		a.backend = newSystemBackend()
	}
	a.proc = NewProcessor(a.load())

	// Closing the text window ends the program properly too.
	closed := make(chan os.Signal, 1)
	signal.Notify(closed, os.Interrupt, syscall.SIGTERM)
	go func() { <-closed; a.quit() }()

	// Smoothing and the attack wait run on their own clock.
	go func() {
		t := time.NewTicker(2 * time.Millisecond)
		last := time.Now()
		for now := range t.C {
			a.proc.Step(now.Sub(last).Seconds())
			last = now
		}
	}()

	s := a.proc.Settings()
	if *demo {
		a.proc.Update(func(s *Settings) { s.InPort, s.OutPort = "Demo wind controller", "Demo output" })
		s = a.proc.Settings()
	}
	if s.InPort != "" && s.OutPort != "" {
		if err := a.start(); err != nil {
			fmt.Println("Could not start with the saved ports:", err)
		}
	}

	fmt.Println("Window:", url)
	fmt.Println("Keep this window open while you play. Close it to stop Breath Shaper.")
	fmt.Println("Settings file:", a.settFile)
	if !*noWindow {
		go func() { time.Sleep(300 * time.Millisecond); openWindow(url) }()
	}
	srv := &http.Server{Handler: guard(*port, a.routes()), ReadHeaderTimeout: 5 * time.Second}
	if err := srv.Serve(ln); err != nil && !strings.Contains(err.Error(), "closed") {
		fmt.Println("Error:", err)
		time.Sleep(5 * time.Second)
	}
}
