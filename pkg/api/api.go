package api

import (
	"encoding/json"
	"log"
	"net/http"
	"time"

	"TODO_List/pkg/db"
)

const (
	formatTime = "20060102"
	tasksLimit = 50
)

// API обрабатывает входящие HTTP-запросы для управления задачами.
type API struct {
	store *db.Store
}

// Init регистрирует маршруты API на переданном мультиплексоре.
func Init(mux *http.ServeMux, store *db.Store) {
	a := &API{store: store}
	mux.HandleFunc("GET /api/nextdate", a.nextDateHandler)
	mux.HandleFunc("POST /api/task", a.taskPostHandler)
	mux.HandleFunc("GET /api/tasks", a.tasksHandler)
	mux.HandleFunc("GET /api/task", a.taskGetHandler)
	mux.HandleFunc("PUT /api/task", a.taskPutHandler)
	mux.HandleFunc("POST /api/task/done", a.taskDoneHandler)
	mux.HandleFunc("DELETE /api/task", a.taskDeleteHandler)
}

func (a *API) nextDateHandler(w http.ResponseWriter, r *http.Request) {
	nowStr := r.FormValue("now")
	if nowStr == "" {
		nowStr = time.Now().Format(formatTime)
	}

	now, err := time.Parse(formatTime, nowStr)
	if err != nil {
		http.Error(w, "invalid now date", http.StatusBadRequest)
		return
	}

	next, err := NextDate(now, r.FormValue("date"), r.FormValue("repeat"))
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if _, err := w.Write([]byte(next)); err != nil {
		log.Printf("error writing response: %v", err)
	}
}

func (a *API) taskPostHandler(w http.ResponseWriter, r *http.Request) {
	var t db.Task
	if err := json.NewDecoder(r.Body).Decode(&t); err != nil {
		writeJSON(w, map[string]string{"error": err.Error()}, http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	if t.Title == "" {
		writeJSON(w, map[string]string{"error": "не указан заголовок задачи"}, http.StatusBadRequest)
		return
	}

	if err := checkDate(&t); err != nil {
		writeJSON(w, map[string]string{"error": err.Error()}, http.StatusBadRequest)
		return
	}

	id, err := a.store.AddTask(&t)
	if err != nil {
		writeJSON(w, map[string]string{"error": "db error"}, http.StatusInternalServerError)
		return
	}
	writeJSON(w, map[string]any{"id": id}, http.StatusOK)
}

func (a *API) tasksHandler(w http.ResponseWriter, r *http.Request) {
	list, err := a.store.Tasks(tasksLimit)
	if err != nil {
		writeJSON(w, map[string]string{"error": err.Error()}, http.StatusInternalServerError)
		return
	}

	if list == nil {
		list = []*db.Task{}
	}
	writeJSON(w, map[string][]*db.Task{"tasks": list}, http.StatusOK)
}

func (a *API) taskGetHandler(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if id == "" {
		writeJSON(w, map[string]string{"error": "не указан идентификатор"}, http.StatusBadRequest)
		return
	}

	t, err := a.store.GetTask(id)
	if err != nil {
		writeJSON(w, map[string]string{"error": "задача не найдена"}, http.StatusBadRequest)
		return
	}
	writeJSON(w, t, http.StatusOK)
}

func (a *API) taskPutHandler(w http.ResponseWriter, r *http.Request) {
	var t db.Task
	if err := json.NewDecoder(r.Body).Decode(&t); err != nil {
		writeJSON(w, map[string]string{"error": err.Error()}, http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	if t.ID == "" || t.Title == "" {
		writeJSON(w, map[string]string{"error": "не указан заголовок или идентификатор"}, http.StatusBadRequest)
		return
	}

	if err := checkDate(&t); err != nil {
		writeJSON(w, map[string]string{"error": err.Error()}, http.StatusBadRequest)
		return
	}

	if err := a.store.UpdateTask(&t); err != nil {
		writeJSON(w, map[string]string{"error": "update error"}, http.StatusBadRequest)
		return
	}
	writeJSON(w, struct{}{}, http.StatusOK)
}

func (a *API) taskDoneHandler(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if id == "" {
		writeJSON(w, map[string]string{"error": "id is required"}, http.StatusBadRequest)
		return
	}

	task, err := a.store.GetTask(id)
	if err != nil {
		writeJSON(w, map[string]string{"error": "task not found"}, http.StatusBadRequest)
		return
	}

	if task.Repeat == "" {
		if err := a.store.DeleteTask(id); err != nil {
			writeJSON(w, map[string]string{"error": err.Error()}, http.StatusInternalServerError)
			return
		}
		writeJSON(w, struct{}{}, http.StatusOK)
		return
	}

	nextDate, err := NextDate(time.Now(), task.Date, task.Repeat)
	if err != nil {
		writeJSON(w, map[string]string{"error": err.Error()}, http.StatusBadRequest)
		return
	}

	if err = a.store.UpdateDate(nextDate, task.ID); err != nil {
		writeJSON(w, map[string]string{"error": err.Error()}, http.StatusInternalServerError)
		return
	}
	writeJSON(w, struct{}{}, http.StatusOK)
}

func (a *API) taskDeleteHandler(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if id == "" {
		writeJSON(w, map[string]string{"error": "id is required"}, http.StatusBadRequest)
		return
	}

	if err := a.store.DeleteTask(id); err != nil {
		writeJSON(w, map[string]string{"error": err.Error()}, http.StatusInternalServerError)
		return
	}
	writeJSON(w, struct{}{}, http.StatusOK)
}

func checkDate(t *db.Task) error {
	today := time.Now().Truncate(24 * time.Hour)

	if t.Date == "" {
		t.Date = today.Format(formatTime)
	}

	taskDate, err := time.Parse(formatTime, t.Date)
	if err != nil {
		return err
	}

	if t.Repeat != "" {
		next, err := NextDate(today, t.Date, t.Repeat)
		if err != nil {
			return err
		}
		if taskDate.Before(today) {
			t.Date = next
		}
	} else if taskDate.Before(today) {
		t.Date = today.Format(formatTime)
	}
	return nil
}

func writeJSON(w http.ResponseWriter, data any, status int) {
	w.Header().Set("Content-Type", "application/json; charset=UTF-8")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		log.Printf("error encoding json: %v", err)
	}
}
