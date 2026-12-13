package router_test

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/william-franco/taskle-backend/internal/auth"
	"github.com/william-franco/taskle-backend/internal/config"
	"github.com/william-franco/taskle-backend/internal/database"
	"github.com/william-franco/taskle-backend/internal/handler"
	"github.com/william-franco/taskle-backend/internal/router"
	"github.com/william-franco/taskle-backend/internal/store"
)

func newServer(t *testing.T) *httptest.Server {
	t.Helper()
	db, err := database.Open(":memory:")
	if err != nil {
		t.Fatalf("abrir banco: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if err := database.Migrate(context.Background(), db); err != nil {
		t.Fatalf("migrar: %v", err)
	}
	cfg := config.Config{AppEnv: "development", JWTIssuer: "taskle", JWTAudience: "taskle"}
	tokens := auth.NewTokens("test-secret", cfg.JWTIssuer, cfg.JWTAudience, 60, 7)
	h := router.New(cfg, slog.New(slog.NewTextHandler(io.Discard, nil)), handler.New(store.New(db), tokens), tokens)
	srv := httptest.NewServer(h)
	t.Cleanup(srv.Close)
	return srv
}

func do(t *testing.T, srv *httptest.Server, method, path, token string, body any) (*http.Response, []byte) {
	t.Helper()
	var reader io.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		reader = bytes.NewReader(b)
	}
	req, _ := http.NewRequest(method, srv.URL+path, reader)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("%s %s: %v", method, path, err)
	}
	defer resp.Body.Close()
	data, _ := io.ReadAll(resp.Body)
	return resp, data
}

func TestFluxoCompletoTaskle(t *testing.T) {
	srv := newServer(t)

	resp, body := do(t, srv, http.MethodPost, "/api/v1/auth/register", "",
		map[string]string{"name": "Ana", "email": "ana@test.local", "password": "Pass123!"})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("register: %d %s", resp.StatusCode, body)
	}
	var reg struct {
		AccessToken string `json:"accessToken"`
	}
	_ = json.Unmarshal(body, &reg)
	token := reg.AccessToken

	if resp, _ := do(t, srv, http.MethodGet, "/api/v1/tasks", "", nil); resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("tarefas sem token deveria ser 401, veio %d", resp.StatusCode)
	}
	if resp, _ := do(t, srv, http.MethodPost, "/api/v1/tasks", token, map[string]string{"title": " "}); resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("título vazio deveria ser 400")
	}

	resp, body = do(t, srv, http.MethodPost, "/api/v1/tasks", token, map[string]string{"title": "Comprar pão", "content": "Integral"})
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("criar tarefa: %d %s", resp.StatusCode, body)
	}
	var task struct {
		ID          int64  `json:"id"`
		IsCompleted bool   `json:"isCompleted"`
		UpdatedAt   string `json:"updatedAt"`
	}
	_ = json.Unmarshal(body, &task)
	if task.IsCompleted {
		t.Fatal("tarefa nova não deveria estar concluída")
	}

	done := true
	resp, body = do(t, srv, http.MethodPut, "/api/v1/tasks/"+itoa(task.ID), token, map[string]any{"isCompleted": done})
	if resp.StatusCode != http.StatusOK || !bytes.Contains(body, []byte(`"isCompleted":true`)) {
		t.Fatalf("concluir tarefa: %d %s", resp.StatusCode, body)
	}

	// Last-write-wins: cliente com versão antiga não sobrescreve o servidor.
	stale := time.Now().UTC().Add(-time.Hour)
	resp, body = do(t, srv, http.MethodPut, "/api/v1/tasks/"+itoa(task.ID), token,
		map[string]any{"title": "Antigo", "isCompleted": false, "clientUpdatedAt": stale})
	if resp.StatusCode != http.StatusOK || bytes.Contains(body, []byte(`"Antigo"`)) || !bytes.Contains(body, []byte(`"isCompleted":true`)) {
		t.Fatalf("alteração antiga deveria ser ignorada: %d %s", resp.StatusCode, body)
	}

	resp, body = do(t, srv, http.MethodGet, "/api/v1/tasks/"+itoa(task.ID), token, nil)
	if resp.StatusCode != http.StatusOK || !bytes.Contains(body, []byte("Comprar pão")) {
		t.Fatalf("detalhe da tarefa: %d %s", resp.StatusCode, body)
	}

	resp, body = do(t, srv, http.MethodDelete, "/api/v1/tasks/"+itoa(task.ID), token, nil)
	if resp.StatusCode != http.StatusOK || !bytes.Contains(body, []byte("foi removida permanentemente")) {
		t.Fatalf("remover tarefa: %d %s", resp.StatusCode, body)
	}
	if resp, _ := do(t, srv, http.MethodGet, "/api/v1/tasks/"+itoa(task.ID), token, nil); resp.StatusCode != http.StatusNotFound {
		t.Fatalf("tarefa removida deveria ser 404")
	}
}

func itoa(n int64) string {
	b, _ := json.Marshal(n)
	return string(b)
}
