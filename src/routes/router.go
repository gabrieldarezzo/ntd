package routes

import (
	"io/fs"
	"net/http"

	"github.com/gabrieldarezzo/ntd/src/controllers"
	"github.com/gabrieldarezzo/ntd/src/middleware"
)

// NewRouter wires all routes to their respective handlers.
// Single Responsibility: only defines the URL → handler mapping.
func NewRouter(
	messageCtrl *controllers.MessageController,
	logCtrl *controllers.LogController,
	categoryCtrl *controllers.CategoryController,
	staticFiles fs.FS,
) http.Handler {
	mux := http.NewServeMux()

	// JSON API
	mux.HandleFunc("POST /messages", messageCtrl.SendMessage)
	mux.HandleFunc("GET /logs", logCtrl.GetLogs)
	mux.HandleFunc("GET /categories", categoryCtrl.GetCategories)
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})

	// Static frontend — serves index.html (and any future assets)
	mux.Handle("GET /", http.FileServer(http.FS(staticFiles)))

	return middleware.Recover(middleware.RequestLogger(mux))
}
