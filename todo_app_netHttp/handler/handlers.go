package handler

import (
	"encoding/json"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/singhprabhash/helpers"
)

type Todo struct {
	ID        int       `json:"id"`
	Title     string    `json:"title"`
	Done      bool      `json:"done"`
	CreatedAt time.Time `json:"created_at"`
}

type Store struct {
	mu      sync.Mutex
	todos   []Todo
	counter int
}

var db = &Store{}

func (s *Store) getAll() []Todo {
	s.mu.Lock()
	defer s.mu.Unlock()

	result := make([]Todo, len(s.todos))

	copy(result, s.todos)

	return result
}

func (s *Store) add(title string) Todo {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.counter++
	t := Todo{ID: s.counter, Title: title, Done: false, CreatedAt: time.Now()}

	s.todos = append(s.todos, t)

	return t
}

func (s *Store) toggle(id int) (Todo, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	for i, t := range s.todos {
		if t.ID == id {
			s.todos[i].Done = !s.todos[i].Done
			return s.todos[i], true
		}
	}

	return Todo{}, false
}

func (s *Store) delete(id int) bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	for i, t := range s.todos {
		if t.ID == id {
			s.todos = append(s.todos[:i], s.todos[i+1:]...)

			return true
		}
	}

	return false
}

func createTodo(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Title string `json:"title"`
	}

	err := json.NewDecoder(r.Body).Decode(&body)

	if err != nil {
		helpers.RespondError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}

	body.Title = strings.TrimSpace(body.Title)
	if body.Title == "" {
		helpers.RespondError(w, http.StatusBadRequest, "title must not be empty")
		return
	}

	created := db.add(body.Title)
	helpers.RespondJson(w, http.StatusCreated, created)
}

// GET /todos        → list all todos
// POST /todos       → create a new todo

func TodosHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {

	case http.MethodGet:
		helpers.RespondJson(w, http.StatusOK, db.getAll())

	case http.MethodPost:
		createTodo(w, r)

	default:
		helpers.RespondError(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

// PUT    /todos/{id}   → toggle done/undone
// DELETE /todos/{id}   → delete a todo

func TodoHandler(w http.ResponseWriter, r *http.Request) {
	id, err := helpers.IdFromPath(r.URL.Path)
	if err != nil {
		helpers.RespondError(w, http.StatusBadRequest, "invalid id")
		return
	}

	switch r.Method {

	case http.MethodPut:
		updated, ok := db.toggle(id)
		if !ok {
			helpers.RespondError(w, http.StatusNotFound, "todo not found")
			return
		}
		helpers.RespondJson(w, http.StatusOK, updated)

	case http.MethodDelete:
		if !db.delete(id) {
			helpers.RespondError(w, http.StatusNotFound, "todo not found")
			return
		}
		w.WriteHeader(http.StatusNoContent)

	default:
		helpers.RespondError(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}
