package analytics

import (
	"embed"
	"encoding/json"
	"fmt"
	"io/fs"
	"log"
	"net/http"

	"github.com/gorilla/websocket"
)

//go:embed static
var staticFiles embed.FS

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool { return true },
}

// ServeDashboard starts the dashboard HTTP server.
func ServeDashboard(port int, collector *Collector, hub *Hub, cacheOfflineToggle func(bool), cacheIsOffline func() bool) {
	mux := http.NewServeMux()

	// Serve static files
	staticSub, _ := fs.Sub(staticFiles, "static")
	mux.Handle("/", http.FileServer(http.FS(staticSub)))

	// API: Get summary
	mux.HandleFunc("/api/summary", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Access-Control-Allow-Origin", "*")
		json.NewEncoder(w).Encode(collector.GetSummary())
	})

	// API: Get offline mode status
	mux.HandleFunc("/api/offline", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Access-Control-Allow-Origin", "*")

		if r.Method == http.MethodPost {
			var body struct {
				Enabled bool `json:"enabled"`
			}
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
			cacheOfflineToggle(body.Enabled)
			json.NewEncoder(w).Encode(map[string]bool{"offline": body.Enabled})
			return
		}

		json.NewEncoder(w).Encode(map[string]bool{"offline": cacheIsOffline()})
	})

	// WebSocket: live feed
	mux.HandleFunc("/ws", func(w http.ResponseWriter, r *http.Request) {
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			log.Printf("[dashboard] ws upgrade error: %v", err)
			return
		}
		hub.Register(conn)

		// Read loop (keep connection alive, handle disconnect)
		for {
			_, _, err := conn.ReadMessage()
			if err != nil {
				hub.Unregister(conn)
				break
			}
		}
	})

	addr := fmt.Sprintf(":%d", port)
	log.Printf("[dashboard] serving on http://localhost%s", addr)
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatalf("[dashboard] server error: %v", err)
	}
}
