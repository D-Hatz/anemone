package handler

import (
	. "anemone/internal/service"
)

type Handler struct {
	userService *UserService
	debugService *DebugService
}


func NewHandler(userService *UserService, debugService *DebugService) *Handler {
	return &Handler{userService: userService, debugService: debugService}
}