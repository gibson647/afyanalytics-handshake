package httpclient

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"time"

	"github.com/mambo-dev/afya-handshake/database"
	"github.com/mambo-dev/afya-handshake/internal/config"
	"github.com/mambo-dev/afya-handshake/internal/handshake"
	"github.com/mambo-dev/afya-handshake/internal/store"
)

type Handler struct {
	cfg    config.Config
	store  *store.Store
	client *handshake.Client
}

type completeHandshakeInput struct {
	HandshakeToken string `json:"handshake_token"`
}

type latestHandshakeResponse struct {
	ID            int64  `json:"id"`
	PlatformKey   string `json:"platform_key"`
	ExpiresAt     string `json:"expires_at"`
	Status        string `json:"status"`
	AuthExpiresAt string `json:"auth_expires_at,omitempty"`
	CreatedAt     string `json:"created_at"`
	UpdatedAt     string `json:"updated_at"`
}

func NewHandler(cfg config.Config, store *store.Store, client *handshake.Client) *Handler {
	return &Handler{
		cfg:    cfg,
		store:  store,
		client: client,
	}
}

func (h *Handler) Health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"ok": true,
	})
}

func (h *Handler) InitiateHandshake(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 20*time.Second)
	defer cancel()

	resp, err := h.initiateAndStoreHandshake(ctx)
	if err != nil {
		status := http.StatusBadGateway
		if isHandshakeRequestError(err) {
			status = http.StatusBadRequest
		}

		log.Printf("handshake initiate failed: error=%v", err)
		writeJSON(w, status, map[string]any{
			"ok":    false,
			"error": err.Error(),
		})
		return
	}

	log.Printf(
		"handshake initiated successfully: handshake_token=%s expires_at=%s",
		resp.Data.HandshakeToken,
		resp.Data.ExpiresAt,
	)
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":      true,
		"message": resp.Message,
		"data":    resp.Data,
	})
}

func (h *Handler) CompleteHandshake(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 20*time.Second)
	defer cancel()

	var input completeHandshakeInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{
			"ok":    false,
			"error": "invalid request body",
		})
		return
	}

	if input.HandshakeToken == "" {
		writeJSON(w, http.StatusBadRequest, map[string]any{
			"ok":    false,
			"error": "handshake_token is required",
		})
		return
	}

	session, err := h.store.Queries.GetHandshakeSessionByToken(ctx, input.HandshakeToken)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			log.Printf("handshake completion failed: handshake_token=%s error=unknown handshake token", input.HandshakeToken)
			writeJSON(w, http.StatusNotFound, map[string]any{
				"ok":    false,
				"error": "handshake session not found",
			})
			return
		}

		log.Printf("handshake completion failed while loading session: handshake_token=%s error=%v", input.HandshakeToken, err)
		writeJSON(w, http.StatusNotFound, map[string]any{
			"ok":    false,
			"error": "failed to load handshake session",
		})
		return
	}

	expiresAt, err := time.Parse(time.RFC3339, session.ExpiresAt)
	if err != nil {
		log.Printf("handshake completion failed: handshake_token=%s error=invalid stored expiry time", session.HandshakeToken)
		writeJSON(w, http.StatusInternalServerError, map[string]any{
			"ok":    false,
			"error": "invalid stored expiry time",
		})
		return
	}

	if time.Now().After(expiresAt) {
		_ = h.store.Queries.MarkHandshakeSessionStatus(ctx, database.MarkHandshakeSessionStatusParams{
			Status:         "expired",
			HandshakeToken: session.HandshakeToken,
		})

		log.Printf(
			"handshake token expired, initiating replacement: handshake_token=%s expires_at=%s",
			session.HandshakeToken,
			session.ExpiresAt,
		)

		resp, err := h.initiateAndStoreHandshake(ctx)
		if err != nil {
			status := http.StatusBadGateway
			if isHandshakeRequestError(err) {
				status = http.StatusBadRequest
			}

			log.Printf("replacement handshake initiation failed: expired_handshake_token=%s error=%v", session.HandshakeToken, err)
			writeJSON(w, status, map[string]any{
				"ok":    false,
				"error": err.Error(),
			})
			return
		}

		log.Printf(
			"replacement handshake initiated: handshake_token=%s expires_at=%s",
			resp.Data.HandshakeToken,
			resp.Data.ExpiresAt,
		)

		session, err = h.store.Queries.GetHandshakeSessionByToken(ctx, resp.Data.HandshakeToken)
		if err != nil {
			log.Printf("replacement handshake lookup failed: handshake_token=%s error=%v", resp.Data.HandshakeToken, err)
			writeJSON(w, http.StatusInternalServerError, map[string]any{
				"ok":    false,
				"error": "failed to load replacement handshake session",
			})
			return
		}
	}

	resp, err := h.client.CompleteHandshake(ctx, handshake.CompleteHandshakeRequest{
		HandshakeToken: session.HandshakeToken,
		PlatformKey:    h.cfg.PlatformKey,
	})
	if err != nil {
		status := http.StatusBadGateway
		if isHandshakeRequestError(err) {
			status = http.StatusBadRequest
		}

		log.Printf("handshake completion failed: handshake_token=%s error=%v", session.HandshakeToken, err)
		writeJSON(w, status, map[string]any{
			"ok":    false,
			"error": err.Error(),
		})
		return
	}

	err = h.store.Queries.CompleteHandshakeSession(ctx, database.CompleteHandshakeSessionParams{
		Status:         "completed",
		AccessToken:    sql.NullString{String: resp.Data.AccessToken, Valid: resp.Data.AccessToken != ""},
		RefreshToken:   sql.NullString{String: resp.Data.RefreshToken, Valid: resp.Data.RefreshToken != ""},
		AuthExpiresAt:  sql.NullString{String: resp.Data.ExpiresAt, Valid: resp.Data.ExpiresAt != ""},
		HandshakeToken: session.HandshakeToken,
	})
	if err != nil {
		log.Printf("handshake completion failed while storing session: handshake_token=%s error=%v", session.HandshakeToken, err)
		writeJSON(w, http.StatusInternalServerError, map[string]any{
			"ok":    false,
			"error": err.Error(),
		})
		return
	}

	log.Printf(
		"handshake completed successfully: handshake_token=%s auth_expires_at=%s",
		session.HandshakeToken,
		resp.Data.ExpiresAt,
	)
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":      true,
		"message": resp.Message,
		"data":    resp.Data,
	})
}

func (h *Handler) GetLatestHandshake(w http.ResponseWriter, r *http.Request) {
	session, err := h.store.Queries.GetLatestHandshakeSession(r.Context())
	if err != nil {
		writeJSON(w, http.StatusNotFound, map[string]any{
			"ok":    false,
			"error": "no handshake session found",
		})
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"ok": true,
		"data": latestHandshakeResponse{
			ID:            session.ID,
			PlatformKey:   session.PlatformKey,
			ExpiresAt:     session.ExpiresAt,
			Status:        session.Status,
			AuthExpiresAt: nullStringValue(session.AuthExpiresAt),
			CreatedAt:     session.CreatedAt,
			UpdatedAt:     session.UpdatedAt,
		},
	})
}

func nullStringValue(v sql.NullString) string {
	if !v.Valid {
		return ""
	}

	return v.String
}

func isHandshakeRequestError(err error) bool {
	var requestErr *handshake.RequestError
	return errors.As(err, &requestErr)
}

func (h *Handler) initiateAndStoreHandshake(ctx context.Context) (*handshake.InitiateHandshakeResponse, error) {
	resp, err := h.client.InitiateHandshake(ctx, handshake.InitiateHandshakeRequest{
		PlatformName:   h.cfg.PlatformName,
		PlatformKey:    h.cfg.PlatformKey,
		PlatformSecret: h.cfg.PlatformSecret,
		CallbackURL:    h.cfg.CallbackURL,
	})
	if err != nil {
		return nil, err
	}

	err = h.store.Queries.CreateHandshakeSession(ctx, database.CreateHandshakeSessionParams{
		HandshakeToken: resp.Data.HandshakeToken,
		PlatformKey:    h.cfg.PlatformKey,
		ExpiresAt:      resp.Data.ExpiresAt,
		Status:         "initiated",
	})
	if err != nil {
		return nil, err
	}

	return resp, nil
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
