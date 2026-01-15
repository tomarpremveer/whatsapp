package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"os"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/joho/godotenv"
	"github.com/premveer/whatsapp-mini/internal/api/ws"
	"github.com/premveer/whatsapp-mini/internal/config"
	"github.com/premveer/whatsapp-mini/internal/database"
	"github.com/premveer/whatsapp-mini/internal/handlers"
	"github.com/premveer/whatsapp-mini/internal/models"
	"github.com/premveer/whatsapp-mini/internal/services"
	"github.com/premveer/whatsapp-mini/internal/store"
	"github.com/rs/cors"
)

// Entry point for the server
// Can be used for additional server initialization

func main() {
	// Load environment variables
	if err := godotenv.Load("../../.env"); err != nil {
		// Try loading from current directory if ../../ fails (in case running from backend root)
		if err := godotenv.Load(); err != nil {
			log.Println("No .env file found")
		}
	}

	// Load configuration
	cfg := config.Load()

	// Initialize database
	db, err := database.New(cfg.Database)
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer db.Close()

	// Initialize router
	r := chi.NewRouter()

	// Middleware
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	// Initialize services
	msgStore := store.NewSQLMessageStore(db.Pool)
	msgService := services.NewSQLMessageService(msgStore)
	wsHandler := ws.NewWsHandler()

	// Register generic chat handler
	wsHandler.Register("chat", func(ctx context.Context, wh *ws.WsHandler, senderID string, payload json.RawMessage) error {
		var msg models.SendMessageInput
		if err := json.Unmarshal(payload, &msg); err != nil {
			return err
		}

		// Ensure senderID matches the authenticated user (security check)
		msg.SenderID = senderID

		log.Printf("Processing chat message from %s to %s", senderID, msg.ReceiverID)

		// Save message
		result, err := msgService.SendMessage(ctx, msg)
		if err != nil {
			log.Printf("Error processing message: %v", err)
			return err
		}

		// Construct response payload
		response := map[string]interface{}{
			"id":              result.MessageId,
			"clientMessageId": result.ClientMessageID,
			"senderId":        msg.SenderID,
			"receiverId":      msg.ReceiverID,
			"content":         msg.Content,
			"createdAt":       result.CreatedAt,
			"conversationId":  msg.ConversationID,
		}

		// Re-wrap in envelope for the client?
		// For now, let's just send the raw response like before,
		// OR better yet, send it as a type "chat_received" or similar.
		// Let's stick closer to previous behavior but maybe enveloped?
		// The frontend currently logs whatever it gets.
		// Let's send a bare payload or enveloped.
		// Ideally: { type: "chat_message", payload: ... }

		// Let's assume the client adapts to whatever we send.
		// We previously sent just the JSON object.
		responseBytes, err := json.Marshal(response)
		if err != nil {
			return err
		}

		// Relay to receiver
		if ok := wh.SendToUser(msg.ReceiverID, responseBytes); ok {
			log.Printf("Relayed to %s", msg.ReceiverID)
		} else {
			log.Printf("Receiver %s not connected or channel full", msg.ReceiverID)
		}

		return nil
	})

	//Register message routes

	handlers.RegisterMessageRoutes(r, msgService)

	// Health check endpoint
	r.Get("/health", healthCheckHandler)
	r.Get("/ws", wsHandler.Handler)

	// Setup CORS
	c := cors.New(cors.Options{
		AllowedOrigins:   []string{"http://localhost:3000"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Content-Type", "Authorization"},
		AllowCredentials: true,
	})

	// Get port from environment or use default
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Server starting on port %s", port)
	// Apply CORS middleware to the router
	handler := c.Handler(r)
	if err := http.ListenAndServe(":"+port, handler); err != nil {
		log.Fatal(err)
	}
}

func healthCheckHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{"status":"ok","message":"Server is running"}`))
}
