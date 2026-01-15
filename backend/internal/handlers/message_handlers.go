package handlers

import (
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/premveer/whatsapp-mini/internal/services"
)

type MessageHandler struct {
	msgService *services.MessageService
}

func NewMessageHandler(msgService *services.MessageService) MessageHandler {
	return MessageHandler{
		msgService: msgService,
	}
}

func (h *MessageHandler) GetConversationMessages(w http.ResponseWriter, r *http.Request) {
	conversationID := chi.URLParam(r, "id")
	if conversationID == "" {
		RespondWithError(w, services.ErrNoConversationID)
		return
	}

	// Parse limit (optional)
	limitStr := r.URL.Query().Get("limit")
	var limit int
	if limitStr != "" {
		var err error
		limit, err = strconv.Atoi(limitStr)
		if err != nil {
			RespondWithError(w, errors.New("Invalid value provided for limit"))
			return
		}
	}

	// Parse before cursor (optional)
	beforeStr := r.URL.Query().Get("before")
	var before time.Time
	if beforeStr != "" {
		var err error
		before, err = time.Parse(time.RFC3339, beforeStr)
		if err != nil {
			RespondWithError(w, errors.New("Invalid value provided for before"))
			return
		}
	}

	messages, err := h.msgService.GetConversationMessages(r.Context(), conversationID, limit, before)
	if err != nil {
		RespondWithError(w, err)
		return
	}

	RespondWithJSON(w, http.StatusOK, map[string]interface{}{
		"message": "Messages fetched successfully",
		"data":    messages,
	})
}

func RegisterMessageRoutes(router chi.Router, msgService *services.MessageService) {
	handler := NewMessageHandler(msgService)
	_ = handler // Suppress unused variable error

	// Register routes
	router.Get("/conversations/{id}/messages", handler.GetConversationMessages)
}
