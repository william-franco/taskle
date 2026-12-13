// Package model define as entidades e os DTOs de resposta (JSON em camelCase, como no .NET).
package model

import "time"

// User é o usuário autenticado. Password nunca é serializado.
type User struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	Password  string    `json:"-"`
	CreatedAt time.Time `json:"createdAt"`
}

// Task é uma tarefa do usuário.
type Task struct {
	ID          int64     `json:"id"`
	UserID      int64     `json:"-"`
	Title       string    `json:"title"`
	Content     string    `json:"content"`
	IsCompleted bool      `json:"isCompleted"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
}

// DeleteTaskResponse é a resposta de DELETE /tasks/{id}.
type DeleteTaskResponse struct {
	Title       string `json:"title"`
	Description string `json:"description"`
}

// AuthResponse é a resposta de register e login.
type AuthResponse struct {
	AccessToken  string `json:"accessToken"`
	RefreshToken string `json:"refreshToken"`
	User         User   `json:"user"`
}

// TokenResponse é a resposta de refresh.
type TokenResponse struct {
	AccessToken  string `json:"accessToken"`
	RefreshToken string `json:"refreshToken"`
}
