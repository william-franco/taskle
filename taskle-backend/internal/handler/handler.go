// Package handler implementa os endpoints HTTP do Taskle.
package handler

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	"github.com/william-franco/taskle-backend/internal/auth"
	"github.com/william-franco/taskle-backend/internal/httputil"
	"github.com/william-franco/taskle-backend/internal/store"
)

// Handler agrupa as dependências dos endpoints.
type Handler struct {
	store  *store.Store
	tokens *auth.Tokens
}

// New cria os handlers.
func New(s *store.Store, tokens *auth.Tokens) *Handler {
	return &Handler{store: s, tokens: tokens}
}

// Health godoc
// @Summary   Health check
// @Tags      Health
// @Produce   json
// @Success   200 {object} map[string]string
// @Router    /health [get]
func (h *Handler) Health(w http.ResponseWriter, _ *http.Request) {
	httputil.WriteJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

// writeStoreError converte erros do store em respostas HTTP padronizadas.
func writeStoreError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, store.ErrNotFound):
		w.WriteHeader(http.StatusNotFound)
	case errors.Is(err, store.ErrConflict):
		httputil.WriteError(w, http.StatusConflict, "Conflict.")
	default:
		httputil.WriteError(w, http.StatusInternalServerError, "Internal server error.")
	}
}

// parseID lê um parâmetro numérico da rota. Valor inválido responde 404 (como a rota .NET com :int).
func parseID(w http.ResponseWriter, r *http.Request, name string) (int64, bool) {
	id, err := strconv.ParseInt(chi.URLParam(r, name), 10, 64)
	if err != nil {
		w.WriteHeader(http.StatusNotFound)
		return 0, false
	}
	return id, true
}
