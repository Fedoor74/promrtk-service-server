package routes

import (
	"database/sql"
	"encoding/json"
	"net/http"

	"service/internal/handlers"
	"service/internal/middleware"

	"github.com/go-chi/chi/v5"
)

func SetupRoutes(db *sql.DB) *chi.Mux {
	r := chi.NewRouter()

	r.Use(middleware.Logger)

	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
	})

	h := &handlers.Handler{DB: db}
	robotHandler := &handlers.RobotHandler{DB: db}

	r.Post("/register", h.RegisterHandler)
	r.Post("/login", h.LoginHandler)

	// Пути требующие логина
	r.Group(func(r chi.Router) {
		r.Use(middleware.AuthMiddleware)

		// Роботы
		r.Get("/robots", robotHandler.GetRobots)
		r.Get("/robots/{id}", robotHandler.GetRobotByID)
		r.Post("/robots", robotHandler.CreateRobot)
		r.Patch("/robots/{id}", robotHandler.UpdateRobot)
		r.Delete("/robots/{id}", robotHandler.DeleteRobot)
	})

	return r
}
