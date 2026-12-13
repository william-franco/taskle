// Package store executa as consultas SQL do Taskle.
package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/william-franco/taskle-backend/internal/model"
)

// ErrNotFound indica registro inexistente ou fora do escopo do usuário.
var ErrNotFound = errors.New("não encontrado")

// ErrConflict indica violação de unicidade (email).
var ErrConflict = errors.New("conflito")

// timeLayout é de largura fixa e UTC, para que a comparação textual no SQLite respeite a ordem cronológica.
const timeLayout = "2006-01-02T15:04:05.000Z"

// Store encapsula o acesso ao SQLite.
type Store struct {
	db *sql.DB
}

// New cria o store a partir de uma conexão aberta.
func New(db *sql.DB) *Store {
	return &Store{db: db}
}

// RefreshRecord é um refresh token ativo com o usuário dono.
type RefreshRecord struct {
	ID     int64
	UserID int64
}

// ---------- Usuários e tokens ----------

// CreateUser insere um usuário. Retorna ErrConflict se o email já existir.
func (s *Store) CreateUser(ctx context.Context, name, email, passwordHash string) (model.User, error) {
	now := time.Now().UTC()
	res, err := s.db.ExecContext(ctx,
		`INSERT INTO Users (Name, Email, Password, CreatedAt, UpdatedAt) VALUES (?, ?, ?, ?, ?)`,
		name, email, passwordHash, fmtTime(now), fmtTime(now))
	if err != nil {
		if isUnique(err) {
			return model.User{}, ErrConflict
		}
		return model.User{}, fmt.Errorf("inserir usuário: %w", err)
	}
	id, _ := res.LastInsertId()
	return model.User{ID: id, Name: name, Email: email, Password: passwordHash, CreatedAt: now}, nil
}

// UserByEmail busca o usuário pelo email (já normalizado).
func (s *Store) UserByEmail(ctx context.Context, email string) (model.User, error) {
	return s.queryUser(ctx, `SELECT Id, Name, Email, Password, CreatedAt FROM Users WHERE Email = ?`, email)
}

// UserByID busca o usuário pelo ID.
func (s *Store) UserByID(ctx context.Context, id int64) (model.User, error) {
	return s.queryUser(ctx, `SELECT Id, Name, Email, Password, CreatedAt FROM Users WHERE Id = ?`, id)
}

func (s *Store) queryUser(ctx context.Context, query string, arg any) (model.User, error) {
	var u model.User
	var created string
	err := s.db.QueryRowContext(ctx, query, arg).Scan(&u.ID, &u.Name, &u.Email, &u.Password, &created)
	if errors.Is(err, sql.ErrNoRows) {
		return model.User{}, ErrNotFound
	}
	if err != nil {
		return model.User{}, fmt.Errorf("consultar usuário: %w", err)
	}
	u.CreatedAt = parseTime(created)
	return u, nil
}

// SaveRefreshToken persiste um refresh token.
func (s *Store) SaveRefreshToken(ctx context.Context, userID int64, token string, expiresAt time.Time) error {
	_, err := s.db.ExecContext(ctx,
		`INSERT INTO RefreshTokens (UserId, Token, ExpiresAt, RevokedAt) VALUES (?, ?, ?, NULL)`,
		userID, token, fmtTime(expiresAt))
	if err != nil {
		return fmt.Errorf("salvar refresh token: %w", err)
	}
	return nil
}

// ActiveRefreshToken retorna o refresh token se existir, não estiver revogado e não tiver expirado.
func (s *Store) ActiveRefreshToken(ctx context.Context, token string) (RefreshRecord, error) {
	var rec RefreshRecord
	var expires string
	err := s.db.QueryRowContext(ctx,
		`SELECT Id, UserId, ExpiresAt FROM RefreshTokens WHERE Token = ? AND RevokedAt IS NULL`,
		token).Scan(&rec.ID, &rec.UserID, &expires)
	if errors.Is(err, sql.ErrNoRows) {
		return RefreshRecord{}, ErrNotFound
	}
	if err != nil {
		return RefreshRecord{}, fmt.Errorf("consultar refresh token: %w", err)
	}
	if !parseTime(expires).After(time.Now().UTC()) {
		return RefreshRecord{}, ErrNotFound
	}
	return rec, nil
}

// RevokeRefreshToken marca o refresh token como revogado (logout ou rotação).
func (s *Store) RevokeRefreshToken(ctx context.Context, token string) error {
	_, err := s.db.ExecContext(ctx,
		`UPDATE RefreshTokens SET RevokedAt = ? WHERE Token = ? AND RevokedAt IS NULL`,
		fmtTime(time.Now().UTC()), token)
	if err != nil {
		return fmt.Errorf("revogar refresh token: %w", err)
	}
	return nil
}

// ---------- Tarefas ----------

const taskColumns = `Id, UserId, Title, Content, IsCompleted, CreatedAt, UpdatedAt`

// ListTasks lista as tarefas do usuário da mais recente para a mais antiga.
func (s *Store) ListTasks(ctx context.Context, userID int64) ([]model.Task, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT `+taskColumns+` FROM Tasks WHERE UserId = ? ORDER BY CreatedAt DESC`, userID)
	if err != nil {
		return nil, fmt.Errorf("listar tarefas: %w", err)
	}
	defer rows.Close()

	tasks := []model.Task{}
	for rows.Next() {
		t, err := scanTask(rows)
		if err != nil {
			return nil, err
		}
		tasks = append(tasks, t)
	}
	return tasks, rows.Err()
}

// TaskByID retorna uma tarefa do usuário.
func (s *Store) TaskByID(ctx context.Context, userID, taskID int64) (model.Task, error) {
	t, err := scanTask(s.db.QueryRowContext(ctx,
		`SELECT `+taskColumns+` FROM Tasks WHERE Id = ? AND UserId = ?`, taskID, userID))
	if errors.Is(err, sql.ErrNoRows) {
		return model.Task{}, ErrNotFound
	}
	return t, err
}

// CreateTask insere uma tarefa não concluída.
func (s *Store) CreateTask(ctx context.Context, userID int64, title, content string) (model.Task, error) {
	now := time.Now().UTC()
	res, err := s.db.ExecContext(ctx,
		`INSERT INTO Tasks (UserId, Title, Content, IsCompleted, CreatedAt, UpdatedAt) VALUES (?, ?, ?, 0, ?, ?)`,
		userID, title, content, fmtTime(now), fmtTime(now))
	if err != nil {
		return model.Task{}, fmt.Errorf("inserir tarefa: %w", err)
	}
	id, _ := res.LastInsertId()
	return model.Task{ID: id, UserID: userID, Title: title, Content: content, CreatedAt: now, UpdatedAt: now}, nil
}

// SaveTask persiste título, conteúdo, conclusão e UpdatedAt de uma tarefa do usuário.
func (s *Store) SaveTask(ctx context.Context, t model.Task) error {
	res, err := s.db.ExecContext(ctx,
		`UPDATE Tasks SET Title = ?, Content = ?, IsCompleted = ?, UpdatedAt = ? WHERE Id = ? AND UserId = ?`,
		t.Title, t.Content, t.IsCompleted, fmtTime(t.UpdatedAt), t.ID, t.UserID)
	if err != nil {
		return fmt.Errorf("atualizar tarefa: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}

// DeleteTask remove uma tarefa do usuário.
func (s *Store) DeleteTask(ctx context.Context, userID, taskID int64) error {
	res, err := s.db.ExecContext(ctx, `DELETE FROM Tasks WHERE Id = ? AND UserId = ?`, taskID, userID)
	if err != nil {
		return fmt.Errorf("remover tarefa: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}

// ---------- Helpers ----------

type scanner interface {
	Scan(dest ...any) error
}

func scanTask(s scanner) (model.Task, error) {
	var t model.Task
	var completed int
	var created, updated string
	if err := s.Scan(&t.ID, &t.UserID, &t.Title, &t.Content, &completed, &created, &updated); err != nil {
		return model.Task{}, err
	}
	t.IsCompleted = completed != 0
	t.CreatedAt = parseTime(created)
	t.UpdatedAt = parseTime(updated)
	return t, nil
}

func fmtTime(t time.Time) string {
	return t.UTC().Format(timeLayout)
}

func parseTime(s string) time.Time {
	t, err := time.Parse(timeLayout, s)
	if err != nil {
		return time.Time{}
	}
	return t
}

func isUnique(err error) bool {
	return err != nil && strings.Contains(err.Error(), "UNIQUE constraint failed")
}
