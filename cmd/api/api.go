package api

import (
	"encoding/json"
	"log"
	"net/http"
	"time"

	"github.com/Parachurami/internals/store"
	"github.com/Parachurami/internals/users"
	"github.com/Parachurami/utils"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"github.com/jackc/pgx/v5"
)

type application struct {
	con    *pgx.Conn
	config config
	mailer *utils.Mailer
}

func NewApplication(con *pgx.Conn, config config, mailer *utils.Mailer) *application {
	return &application{
		con:    con,
		config: config,
		mailer: mailer,
	}
}

func (app *application) Mount() http.Handler {
	router := chi.NewRouter()
	router.Use(middleware.Logger)
	router.Use(middleware.Recoverer)
	router.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"*"},
		AllowedMethods:   []string{"GET", "POST", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Content-Type"},
		AllowCredentials: false,
		MaxAge:           300,
	}))
	router.Route("/api/v1", func(r chi.Router) {
		r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("content-type", "application/json")
			w.WriteHeader(200)
			json.NewEncoder(w).Encode(map[string]any{
				"status":  "ok",
				"message": "Everything is fine",
			})
		})
		store := store.NewStore(app.con, app.mailer)
		usersService := users.NewService(store)
		usersHandler := users.NewHandler(usersService)
		r.Post("/users", usersHandler.CreateUser)
		r.Post("/verify", usersHandler.VerifyUser)
		r.Get("/users", usersHandler.GetVerifiedUsers)
	})
	return router
}

func (app *application) Run(handler http.Handler) error {
	srv := &http.Server{
		Addr:         app.config.address,
		Handler:      handler,
		ReadTimeout:  time.Minute * 5,
		WriteTimeout: time.Minute * 5,
	}
	log.Printf("Server running on %v\n", app.config.address)
	return srv.ListenAndServe()
}

type config struct {
	address string
	dsn     string
}

func NewConfig(address, dsn string) config {
	return config{
		address: address,
		dsn:     dsn,
	}
}
