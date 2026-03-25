package main

import (
	"log"
	"net/http"
	"os"
	"portfolio-backend/handlers"
	"portfolio-backend/store"
)

// corsMiddleware handles CORS headers
func corsMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS, PUT, DELETE")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}

		next(w, r)
	}
}

func main() {
	store.InitDB()

	// API Endpoints for Frontend Data Fetching
	http.HandleFunc("/api/profile", corsMiddleware(handlers.GetProfile))
	http.HandleFunc("/api/projects", corsMiddleware(handlers.GetProjects))
	http.HandleFunc("/api/skills", corsMiddleware(handlers.GetSkills))

	// CMS Dashboard Endpoints
	http.HandleFunc("/admin", handlers.AdminDashboard)
	http.HandleFunc("/admin/profile/update", handlers.UpdateProfile)
	http.HandleFunc("/admin/projects/add", handlers.AddProject)
	http.HandleFunc("/admin/projects/delete", handlers.DeleteProject)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Starting backend server on port %s...\n", port)
	log.Printf("CMS Dashboard available at http://localhost:%s/admin\n", port)

	if err := http.ListenAndServe(":"+port, nil); err != nil {
		log.Fatalf("Server error: %s", err)
	}
}
