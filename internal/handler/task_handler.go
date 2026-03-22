package handler

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"task-manager/internal/model"
	"task-manager/internal/repository"
)

type TaskHandler struct {
	repo *repository.TaskRepository
}

func NewTaskHandler(repo *repository.TaskRepository) *TaskHandler {
	return &TaskHandler{repo: repo}
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

// GetAll godoc
// @Summary     Список всех задач
// @Tags        tasks
// @Produce     json
// @Param       status    query     string  false  "Фильтр по статусу (todo, in_progress, done)"
// @Param       priority  query     string  false  "Фильтр по приоритету (low, medium, high)"
// @Param       tag       query     string  false  "Фильтр по тегу"
// @Param       search    query     string  false  "Поиск по названию"
// @Success     200  {array}   model.Task
// @Failure     500  {object}  map[string]string
// @Router      /tasks [get]
func (h *TaskHandler) GetAll(w http.ResponseWriter, r *http.Request) {
	filter := model.Filter{
		Status:   r.URL.Query().Get("status"),
		Priority: r.URL.Query().Get("priority"),
		Tag:      r.URL.Query().Get("tag"),
		Search:   r.URL.Query().Get("search"),
	}

	tasks, err := h.repo.GetAll(filter)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to get tasks")
		return
	}
	writeJSON(w, http.StatusOK, tasks)
}

// GetByID godoc
// @Summary     Получить задачу по ID
// @Tags        tasks
// @Produce     json
// @Param       id   path      int  true  "ID задачи"
// @Success     200  {object}  model.Task
// @Failure     400  {object}  map[string]string
// @Failure     404  {object}  map[string]string
// @Router      /tasks/{id} [get]
func (h *TaskHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id, err := extractID(r.URL.Path)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid task id")
		return
	}

	task, err := h.repo.GetByID(id)
	if err != nil {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, task)
}

// Create godoc
// @Summary     Создать задачу
// @Tags        tasks
// @Accept      json
// @Produce     json
// @Param       task  body      model.Task  true  "Данные задачи"
// @Success     201   {object}  model.Task
// @Failure     400   {object}  map[string]string
// @Failure     500   {object}  map[string]string
// @Router      /tasks [post]
func (h *TaskHandler) Create(w http.ResponseWriter, r *http.Request) {
	var task model.Task
	if err := json.NewDecoder(r.Body).Decode(&task); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if task.Status == "" {
		task.Status = model.StatusTodo
	}
	if task.Priority == "" {
		task.Priority = model.PriorityMedium
	}

	if err := h.repo.Create(&task); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to create task")
		return
	}
	writeJSON(w, http.StatusCreated, task)
}

// Update godoc
// @Summary     Обновить задачу
// @Tags        tasks
// @Accept      json
// @Produce     json
// @Param       id    path      int         true  "ID задачи"
// @Param       task  body      model.Task  true  "Новые данные"
// @Success     200   {object}  model.Task
// @Failure     400   {object}  map[string]string
// @Failure     404   {object}  map[string]string
// @Failure     500   {object}  map[string]string
// @Router      /tasks/{id} [put]
func (h *TaskHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := extractID(r.URL.Path)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid task id")
		return
	}

	existing, err := h.repo.GetByID(id)
	if err != nil {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}

	if err := json.NewDecoder(r.Body).Decode(existing); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	existing.ID = id

	if err := h.repo.Update(existing); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to update task")
		return
	}
	writeJSON(w, http.StatusOK, existing)
}

// Delete godoc
// @Summary     Удалить задачу
// @Tags        tasks
// @Produce     json
// @Param       id   path      int  true  "ID задачи"
// @Success     200  {object}  map[string]string
// @Failure     400  {object}  map[string]string
// @Failure     500  {object}  map[string]string
// @Router      /tasks/{id} [delete]
func (h *TaskHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := extractID(r.URL.Path)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid task id")
		return
	}

	if err := h.repo.Delete(id); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to delete task")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"message": "task deleted"})
}

func extractID(path string) (int, error) {
	parts := strings.Split(strings.Trim(path, "/"), "/")
	if len(parts) < 2 {
		return 0, sql.ErrNoRows
	}
	return strconv.Atoi(parts[len(parts)-1])
}
