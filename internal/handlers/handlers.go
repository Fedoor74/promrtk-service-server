package handlers

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"service/internal/models"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"
)

type Handler struct {
	DB *sql.DB
}

func InitJWT(secret string) {
	JwtSecret = []byte(secret)
}

type RobotHandler struct {
	DB *sql.DB
}

// получить всех роботов текущего пользователя
func (h *RobotHandler) GetRobots(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value("userID").(int)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	rows, err := h.DB.Query(`
		SELECT id, user_id, model, serial_number, year, operation_name, additional_axes 
		FROM robots WHERE user_id = $1`, userID)
	if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var robots []models.Robot
	for rows.Next() {
		var robot models.Robot
		err := rows.Scan(&robot.Id, &robot.UserID, &robot.Model, &robot.SerialNumber,
			&robot.Year, &robot.OperationName, &robot.AdditionalAxes)
		if err != nil {
			http.Error(w, "Error scanning robot", http.StatusInternalServerError)
			return
		}
		robots = append(robots, robot)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(robots)
}

// получить конкретного робота
func (h *RobotHandler) GetRobotByID(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value("userID").(int)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	idStr := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid robot ID", http.StatusBadRequest)
		return
	}

	var robot models.Robot
	err = h.DB.QueryRow(`
		SELECT id, user_id, model, serial_number, year, operation_name, additional_axes 
		FROM robots WHERE id = $1 AND user_id = $2`, id, userID).Scan(
		&robot.Id, &robot.UserID, &robot.Model, &robot.SerialNumber,
		&robot.Year, &robot.OperationName, &robot.AdditionalAxes)

	if err == sql.ErrNoRows {
		http.Error(w, "Robot not found", http.StatusNotFound)
		return
	}
	if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(robot)
}

// создать робота
func (h *RobotHandler) CreateRobot(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value("userID").(int)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	var req models.CreateRobotRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	// Валидация
	req.Model = strings.TrimSpace(req.Model)
	req.SerialNumber = strings.TrimSpace(req.SerialNumber)
	if req.Model == "" || req.SerialNumber == "" {
		http.Error(w, "Model and serial_number are required", http.StatusBadRequest)
		return
	}

	var robotID int
	err := h.DB.QueryRow(`
		INSERT INTO robots (user_id, model, serial_number, year, operation_name, additional_axes)
		VALUES ($1, $2, $3, $4, $5, $6) RETURNING id`,
		userID, req.Model, req.SerialNumber, req.Year, req.OperationName, req.AdditionalAxes).Scan(&robotID)

	if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"message": "Robot created successfully",
		"id":      robotID,
	})
}

// обновить робота
func (h *RobotHandler) UpdateRobot(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value("userID").(int)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	idStr := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid robot ID", http.StatusBadRequest)
		return
	}

	// Проверяем, что робот принадлежит пользователю
	var exists bool
	err = h.DB.QueryRow("SELECT EXISTS(SELECT 1 FROM robots WHERE id = $1 AND user_id = $2)", id, userID).Scan(&exists)
	if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}
	if !exists {
		http.Error(w, "Robot not found", http.StatusNotFound)
		return
	}

	var req models.UpdateRobotRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	// Динамическое обновление только указанных полей
	query := "UPDATE robots SET"
	args := []interface{}{}
	argNum := 1
	updates := []string{}

	if req.Model != nil {
		updates = append(updates, " model = $"+strconv.Itoa(argNum))
		args = append(args, *req.Model)
		argNum++
	}
	if req.SerialNumber != nil {
		updates = append(updates, " serial_number = $"+strconv.Itoa(argNum))
		args = append(args, *req.SerialNumber)
		argNum++
	}
	if req.Year != nil {
		updates = append(updates, " year = $"+strconv.Itoa(argNum))
		args = append(args, *req.Year)
		argNum++
	}
	if req.OperationName != nil {
		updates = append(updates, " operation_name = $"+strconv.Itoa(argNum))
		args = append(args, *req.OperationName)
		argNum++
	}
	if req.AdditionalAxes != nil {
		updates = append(updates, " additional_axes = $"+strconv.Itoa(argNum))
		args = append(args, *req.AdditionalAxes)
		argNum++
	}

	if len(updates) == 0 {
		http.Error(w, "No fields to update", http.StatusBadRequest)
		return
	}

	query += " " + strings.Join(updates, ",")
	args = append(args, id, userID)
	query += " WHERE id = $" + strconv.Itoa(argNum) + " AND user_id = $" + strconv.Itoa(argNum+1)

	_, err = h.DB.Exec(query, args...)
	if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"message": "Robot updated successfully",
	})
}

// удалить робота
func (h *RobotHandler) DeleteRobot(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value("userID").(int)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	idStr := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid robot ID", http.StatusBadRequest)
		return
	}

	result, err := h.DB.Exec("DELETE FROM robots WHERE id = $1 AND user_id = $2", id, userID)
	if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		http.Error(w, "Robot not found", http.StatusNotFound)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
