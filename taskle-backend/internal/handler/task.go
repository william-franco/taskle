package handler

import (
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/william-franco/taskle-backend/internal/auth"
	"github.com/william-franco/taskle-backend/internal/httputil"
	"github.com/william-franco/taskle-backend/internal/middleware"
	"github.com/william-franco/taskle-backend/internal/model"
)

type taskRequest struct {
	Title   string  `json:"title"`
	Content *string `json:"content"`
}

type taskUpdateRequest struct {
	Title           *string    `json:"title"`
	Content         *string    `json:"content"`
	IsCompleted     *bool      `json:"isCompleted"`
	ClientUpdatedAt *time.Time `json:"clientUpdatedAt"`
}

// Referências de tipo usadas pelas anotações Swagger deste arquivo.
var (
	_ model.Task
	_ model.DeleteTaskResponse
)

// ListTasks godoc
// @Summary   Lista tarefas do usuário
// @Tags      Tasks
// @Produce   json
// @Security  BearerAuth
// @Success   200 {array} model.Task
// @Failure   401
// @Router    /api/v1/tasks [get]
func (h *Handler) ListTasks(w http.ResponseWriter, r *http.Request) {
	userID, ok := auth.UserID(r.Context())
	if !ok {
		middleware.UserUnauthorized(w)
		return
	}
	tasks, err := h.store.ListTasks(r.Context(), userID)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, tasks)
}

// GetTask godoc
// @Summary   Detalhe de uma tarefa
// @Tags      Tasks
// @Produce   json
// @Security  BearerAuth
// @Param     id path int true "ID da tarefa"
// @Success   200 {object} model.Task
// @Failure   404
// @Router    /api/v1/tasks/{id} [get]
func (h *Handler) GetTask(w http.ResponseWriter, r *http.Request) {
	userID, ok := auth.UserID(r.Context())
	if !ok {
		middleware.UserUnauthorized(w)
		return
	}
	taskID, ok := parseID(w, r, "id")
	if !ok {
		return
	}
	task, err := h.store.TaskByID(r.Context(), userID, taskID)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, task)
}

// CreateTask godoc
// @Summary   Cria uma tarefa
// @Tags      Tasks
// @Accept    json
// @Produce   json
// @Security  BearerAuth
// @Param     body body taskRequest true "Tarefa"
// @Success   201 {object} model.Task
// @Failure   400 {object} httputil.ErrorBody
// @Router    /api/v1/tasks [post]
func (h *Handler) CreateTask(w http.ResponseWriter, r *http.Request) {
	userID, ok := auth.UserID(r.Context())
	if !ok {
		middleware.UserUnauthorized(w)
		return
	}
	var req taskRequest
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}
	if isBlank(req.Title) {
		httputil.WriteError(w, http.StatusBadRequest, "Title is required.")
		return
	}
	task, err := h.store.CreateTask(r.Context(), userID, strings.TrimSpace(req.Title), trimPtr(req.Content))
	if err != nil {
		writeStoreError(w, err)
		return
	}
	w.Header().Set("Location", fmt.Sprintf("/api/v1/tasks/%d", task.ID))
	httputil.WriteJSON(w, http.StatusCreated, task)
}

// UpdateTask godoc
// @Summary   Atualiza uma tarefa (last-write-wins para sincronização offline)
// @Tags      Tasks
// @Accept    json
// @Produce   json
// @Security  BearerAuth
// @Param     id path int true "ID da tarefa"
// @Param     body body taskUpdateRequest true "Alterações"
// @Success   200 {object} model.Task
// @Failure   404
// @Router    /api/v1/tasks/{id} [put]
func (h *Handler) UpdateTask(w http.ResponseWriter, r *http.Request) {
	userID, ok := auth.UserID(r.Context())
	if !ok {
		middleware.UserUnauthorized(w)
		return
	}
	taskID, ok := parseID(w, r, "id")
	if !ok {
		return
	}
	var req taskUpdateRequest
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}
	ctx := r.Context()
	task, err := h.store.TaskByID(ctx, userID, taskID)
	if err != nil {
		writeStoreError(w, err)
		return
	}

	// Sincronização offline (last-write-wins): alterações antigas do cliente são ignoradas
	// e a versão do servidor é devolvida.
	if req.ClientUpdatedAt != nil && req.ClientUpdatedAt.UTC().Before(task.UpdatedAt.UTC()) {
		httputil.WriteJSON(w, http.StatusOK, task)
		return
	}

	if req.Title != nil && !isBlank(*req.Title) {
		task.Title = strings.TrimSpace(*req.Title)
	}
	if req.Content != nil {
		task.Content = strings.TrimSpace(*req.Content)
	}
	if req.IsCompleted != nil {
		task.IsCompleted = *req.IsCompleted
	}
	task.UpdatedAt = time.Now().UTC()

	if err := h.store.SaveTask(ctx, task); err != nil {
		writeStoreError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, task)
}

// DeleteTask godoc
// @Summary   Remove uma tarefa
// @Tags      Tasks
// @Produce   json
// @Security  BearerAuth
// @Param     id path int true "ID da tarefa"
// @Success   200 {object} model.DeleteTaskResponse
// @Failure   404
// @Router    /api/v1/tasks/{id} [delete]
func (h *Handler) DeleteTask(w http.ResponseWriter, r *http.Request) {
	userID, ok := auth.UserID(r.Context())
	if !ok {
		middleware.UserUnauthorized(w)
		return
	}
	taskID, ok := parseID(w, r, "id")
	if !ok {
		return
	}
	ctx := r.Context()
	task, err := h.store.TaskByID(ctx, userID, taskID)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	if err := h.store.DeleteTask(ctx, userID, taskID); err != nil {
		writeStoreError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, model.DeleteTaskResponse{
		Title:       "Task excluida",
		Description: fmt.Sprintf("A task %s foi removida permanentemente", task.Title),
	})
}

// trimPtr devolve o texto sem espaços das bordas, ou vazio quando o campo é nulo.
func trimPtr(s *string) string {
	if s == nil {
		return ""
	}
	return strings.TrimSpace(*s)
}
