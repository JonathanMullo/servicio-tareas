// Servicio web de gestión de tareas (To-Do) en Go usando gorilla/mux.
//
// Endpoints:
//
//	POST   /tasks                     -> Crear una tarea
//	GET    /tasks                     -> Obtener todas las tareas
//	GET    /tasks/{id}                -> Obtener una tarea por ID
//	PUT    /tasks/{id}                -> Actualizar una tarea por ID
//	DELETE /tasks/{id}                -> Eliminar una tarea por ID
//	GET    /tasks/search?title=texto  -> Buscar tareas por título (reto)
//	GET    /tasks/filter?done=true    -> Filtrar tareas por estado (reto)
package main

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"
	"strings"
	"sync"

	"github.com/gorilla/mux"
)

// Task representa una tarea.
type Task struct {
	ID    int    `json:"id"`
	Title string `json:"title"`
	Done  bool   `json:"done"`
}

// TaskStore guarda las tareas en memoria de forma segura para concurrencia.
type TaskStore struct {
	mu     sync.Mutex
	tasks  map[int]Task
	nextID int
}

func NewTaskStore() *TaskStore {
	return &TaskStore{tasks: make(map[int]Task), nextID: 1}
}

// ---------- Utilidades ----------

func writeJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

// getID lee el parámetro {id} de la ruta y lo convierte a entero.
func getID(r *http.Request) (int, error) {
	return strconv.Atoi(mux.Vars(r)["id"])
}

// sortedTasks devuelve las tareas ordenadas por ID (debe llamarse con el mutex tomado).
func (s *TaskStore) sortedTasks() []Task {
	list := make([]Task, 0, len(s.tasks))
	for id := 1; id < s.nextID; id++ {
		if t, ok := s.tasks[id]; ok {
			list = append(list, t)
		}
	}
	return list
}

// ---------- Parte 1: CRUD ----------

// POST /tasks
func (s *TaskStore) createTask(w http.ResponseWriter, r *http.Request) {
	var t Task
	if err := json.NewDecoder(r.Body).Decode(&t); err != nil {
		writeError(w, http.StatusBadRequest, "JSON inválido")
		return
	}
	if strings.TrimSpace(t.Title) == "" {
		writeError(w, http.StatusBadRequest, "El campo 'title' es obligatorio")
		return
	}

	s.mu.Lock()
	t.ID = s.nextID
	s.nextID++
	s.tasks[t.ID] = t
	s.mu.Unlock()

	writeJSON(w, http.StatusCreated, t)
}

// GET /tasks
func (s *TaskStore) getTasks(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	list := s.sortedTasks()
	s.mu.Unlock()
	writeJSON(w, http.StatusOK, list)
}

// GET /tasks/{id}
func (s *TaskStore) getTask(w http.ResponseWriter, r *http.Request) {
	id, err := getID(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "ID inválido")
		return
	}

	s.mu.Lock()
	t, ok := s.tasks[id]
	s.mu.Unlock()

	if !ok {
		writeError(w, http.StatusNotFound, "Tarea no encontrada")
		return
	}
	writeJSON(w, http.StatusOK, t)
}

// PUT /tasks/{id}
func (s *TaskStore) updateTask(w http.ResponseWriter, r *http.Request) {
	id, err := getID(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "ID inválido")
		return
	}

	var input Task
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		writeError(w, http.StatusBadRequest, "JSON inválido")
		return
	}
	if strings.TrimSpace(input.Title) == "" {
		writeError(w, http.StatusBadRequest, "El campo 'title' es obligatorio")
		return
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.tasks[id]; !ok {
		writeError(w, http.StatusNotFound, "Tarea no encontrada")
		return
	}
	input.ID = id
	s.tasks[id] = input
	writeJSON(w, http.StatusOK, input)
}

// DELETE /tasks/{id}
func (s *TaskStore) deleteTask(w http.ResponseWriter, r *http.Request) {
	id, err := getID(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "ID inválido")
		return
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.tasks[id]; !ok {
		writeError(w, http.StatusNotFound, "Tarea no encontrada")
		return
	}
	delete(s.tasks, id)
	w.WriteHeader(http.StatusNoContent)
}

// ---------- Parte 2: Reto ----------

// GET /tasks/search?title=palabraClave
// Devuelve las tareas cuyo título contiene el texto (sin distinguir mayúsculas).
func (s *TaskStore) searchTasks(w http.ResponseWriter, r *http.Request) {
	q := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("title")))
	if q == "" {
		writeError(w, http.StatusBadRequest, "Debe enviar el parámetro 'title'")
		return
	}

	s.mu.Lock()
	all := s.sortedTasks()
	s.mu.Unlock()

	result := []Task{}
	for _, t := range all {
		if strings.Contains(strings.ToLower(t.Title), q) {
			result = append(result, t)
		}
	}
	writeJSON(w, http.StatusOK, result)
}

// GET /tasks/filter?done=true|false
func (s *TaskStore) filterTasks(w http.ResponseWriter, r *http.Request) {
	done, err := strconv.ParseBool(r.URL.Query().Get("done"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "El parámetro 'done' debe ser true o false")
		return
	}

	s.mu.Lock()
	all := s.sortedTasks()
	s.mu.Unlock()

	result := []Task{}
	for _, t := range all {
		if t.Done == done {
			result = append(result, t)
		}
	}
	writeJSON(w, http.StatusOK, result)
}

// ---------- Rutas ----------

func NewRouter(s *TaskStore) *mux.Router {
	r := mux.NewRouter()

	// Las rutas del reto van ANTES de /tasks/{id} para que "search" y
	// "filter" no se interpreten como un ID. Además {id} solo acepta números.
	r.HandleFunc("/tasks/search", s.searchTasks).Methods("GET")
	r.HandleFunc("/tasks/filter", s.filterTasks).Methods("GET")

	r.HandleFunc("/tasks", s.createTask).Methods("POST")
	r.HandleFunc("/tasks", s.getTasks).Methods("GET")
	r.HandleFunc("/tasks/{id:[0-9]+}", s.getTask).Methods("GET")
	r.HandleFunc("/tasks/{id:[0-9]+}", s.updateTask).Methods("PUT")
	r.HandleFunc("/tasks/{id:[0-9]+}", s.deleteTask).Methods("DELETE")

	return r
}

func main() {
	store := NewTaskStore()
	router := NewRouter(store)

	log.Println("Servidor escuchando en http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", router))
}
