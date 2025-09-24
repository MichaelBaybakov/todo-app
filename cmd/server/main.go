package main

import (
	"fmt"
	"log"
	"net/http"
	"os"

	dbpkg "github.com/MichaelBaybakov/todo-app/internal/db"
	"github.com/MichaelBaybakov/todo-app/internal/handlers"
	"github.com/go-chi/chi/v5"
)

func main() {
	connStr := os.Getenv("DATABASE_URL")

	if connStr == "" {
		connStr = "user=postgres password=misha dbname=todo sslmode=disable"
	}

	db, err := dbpkg.New(connStr)

	if err != nil {
		log.Fatal("DB connect error: ", err)
	}

	defer db.Close()

	h := handlers.New(db)

	r := chi.NewRouter()

	r.Post("/register", h.Register)
	r.Post("/login", h.Login)

	r.Group(func(r chi.Router) {
		r.Use(h.AuthMiddleware)
		r.Get("/task", h.GetTask)
		r.Post("/task", h.Create)
		r.Put("/task/{id}", h.Update)
		r.Delete("/task/{id}", h.Delete)
	})

	log.Fatal(http.ListenAndServe(":8080", r))
	fmt.Println("Server is connected")
}
