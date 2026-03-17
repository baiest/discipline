package ws

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/coder/websocket"

	"github.com/baiest/discipline/internal/api/client"
	"github.com/baiest/discipline/internal/repository"
)

// HandleUpgrade returns an HTTP handler that upgrades GET /ws?token=<jwt> to WebSocket.
// It validates the JWT via the auth service, resolves the bot user ID from auth_user_id,
// and registers the client in the hub.
func HandleUpgrade(hub *Hub, authClient client.AuthClient, userRepo repository.UserRepository) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		token := r.URL.Query().Get("token")
		if token == "" {
			writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "missing token"})
			return
		}

		claims, err := authClient.ValidateToken(r.Context(), token)
		if err != nil {
			writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "invalid token"})
			return
		}

		// Resolve auth user ID → bot user ID.
		botUser, err := userRepo.FindByAuthUserID(r.Context(), claims.UserID)
		if err != nil || botUser == nil {
			writeJSON(w, http.StatusForbidden, map[string]string{"error": "user not linked"})
			return
		}

		conn, err := websocket.Accept(w, r, &websocket.AcceptOptions{
			InsecureSkipVerify: true, // Allow any origin for mobile app.
		})
		if err != nil {
			log.Printf("[ws] accept: %v", err)
			return
		}

		c := NewClient(hub, botUser.ID, conn)
		hub.Register(botUser.ID, c)
		log.Printf("[ws] client connected: bot_user=%d auth_user=%d", botUser.ID, claims.UserID)

		// Run blocks until the connection closes.
		c.Run(r.Context())
	}
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}
