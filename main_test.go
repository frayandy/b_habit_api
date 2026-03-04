package main

import (
	"b_habit_api/internal/service"
	"b_habit_api/models"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestGetUUIDHex_ReturnsHexEncodedUUIDString(t *testing.T) {
	id := service.GenerateUUIDHex()

	if len(id) != 72 {
		t.Fatalf("expected UUID hex length 72, got %d", len(id))
	}

	for _, c := range id {
		if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f')) {
			t.Fatalf("expected lower hex characters only, got %q", c)
		}
	}
}

func TestGetHabits_ReturnsDefaultHabit(t *testing.T) {
	r := setupRouter(testDB)
	req := httptest.NewRequest(http.MethodGet, "/habits", nil)
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", w.Code)
	}

	var response []models.Habit
	if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil {
		t.Fatalf("failed to unmarshal response body: %v", err)
	}

	if len(response) != 1 {
		t.Fatalf("expected one habit in response, got %d", len(response))
	}

	if response[0].Name != "Sigarettes" {
		t.Fatalf("expected habit name Sigarettes, got %v", response[0].Name)
	}
}

func TestGetSpends_ReturnsDefaultSpend(t *testing.T) {
	r := setupRouter(testDB)
	req := httptest.NewRequest(http.MethodGet, "/spends", nil)
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", w.Code)
	}

	var response []models.Spend
	if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil {
		t.Fatalf("failed to unmarshal response body: %v", err)
	}

	if len(response) != 1 {
		t.Fatalf("expected one spend in response, got %d", len(response))
	}

	if response[0].HabitID != "1" {
		t.Fatalf("expected spend habit_id 1, got %v", response[0].HabitID)
	}
}

func TestGetUsers_Returns200(t *testing.T) {
	r := setupRouter(testDB)
	req := httptest.NewRequest(http.MethodGet, "/users", nil)
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", w.Code)
	}
}

func TestRegister_WithInvalidJSON_Returns400(t *testing.T) {
	r := setupRouter(testDB)
	req := httptest.NewRequest(http.MethodPost, "/auth/register", strings.NewReader(`{"email":`))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", w.Code)
	}
}

func TestRegister_WithValidBody_Returns201(t *testing.T) {
	r := setupRouter(testDB)
	email := fmt.Sprintf("test_%d@example.com", time.Now().UnixNano())

	req := httptest.NewRequest(
		http.MethodPost,
		"/auth/register",
		strings.NewReader(fmt.Sprintf(`{"first_name":"A","last_name":"B","email":"%s","password":"secret123"}`, email)),
	)
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code != http.StatusCreated {
		t.Fatalf("expected status 201, got %d. body=%s", w.Code, w.Body.String())
	}

	var response map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil {
		t.Fatalf("failed to unmarshal response body: %v", err)
	}
	if response["email"] != email {
		t.Fatalf("expected email %s, got %v", email, response["email"])
	}
}

func TestCreateHabit_WithInvalidJSON_Returns400(t *testing.T) {
	r := setupRouter(testDB)
	req := httptest.NewRequest(http.MethodPost, "/habits", strings.NewReader(`{"name":`))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", w.Code)
	}
}
