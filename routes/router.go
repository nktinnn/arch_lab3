package routes

import (
	"arch_lab3/controllers"
	"database/sql"
	"net/http"
)

func SetupRoutes(mux *http.ServeMux, database *sql.DB) {
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	mux.HandleFunc("GET /readyz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("./static"))))
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		http.ServeFile(w, r, "./templates/index.html")
	})

	mux.HandleFunc("POST /api/sync", controllers.SyncDataHandler(database))
	mux.HandleFunc("GET /api/report", controllers.GetReportHandler(database))
}
