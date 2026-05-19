package main

import (
	"anemone/internal/database"
	"anemone/internal/handler"
	"anemone/internal/repository"
	"anemone/internal/service"
	"anemone/internal/uow"
	"context"
	"log"
	"net/http"
)




func main() {
	dbpool, err := database.NewPrimaryPool(context.Background(), "postgres://postgres:postgres@localhost:5432/postgres")
	if err != nil {
		log.Fatal(err)
	}

	defer dbpool.Close()

	unitOfWork := uow.New(dbpool)

	userRepo := repository.NewUserRepository(dbpool)
	userService := service.NewUserService(userRepo, unitOfWork)

	debugRepo := repository.NewDebugRepository(dbpool)
	debugService := service.NewDebugService(debugRepo)

	h := handler.NewHandler(userService, debugService)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /users/{id}", h.HandleGetUserByID)
	mux.HandleFunc("PATCH /users/{id}", h.HandleRenameUser)
	mux.HandleFunc("GET /debug/session", h.HandleDebugSession)

	http.ListenAndServe(":8000", mux)
}
