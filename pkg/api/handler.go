package api

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
	"time"

	"go_final_project/internal/nextdate"
	"go_final_project/pkg/db"

	"github.com/golang-jwt/jwt/v5"
)

const dateFormat = "20060102"

type TasksResp struct {
	Tasks []db.Task `json:"tasks"`
}

type Claims struct {
	PasswordHash string `json:"hash"`
	jwt.RegisteredClaims
}

type TaskReq struct {
	ID      string `json:"id,omitempty"`
	Date    string `json:"date"`
	Title   string `json:"title"`
	Comment string `json:"comment"`
	Repeat  string `json:"repeat"`
}

func RegisterHandlers(mux *http.ServeMux) {
	mux.HandleFunc("/api/nextdate", nextDateHandler)
	mux.HandleFunc("/api/signin", signInHandler)
	mux.HandleFunc("/api/tasks", authMiddleware(tasksHandler))
	mux.HandleFunc("/api/task", authMiddleware(taskHandler))
	mux.HandleFunc("/api/task/done", authMiddleware(doneTaskHandler))
}

func authMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		pass := os.Getenv("TODO_PASSWORD")
		if pass == "" {
			pass = "1234vvv"
		}

		if len(pass) == 0 {
			next(w, r)
			return
		}

		cookie, err := r.Cookie("token")
		if err != nil {
			renderError(w, "Authentication required", http.StatusUnauthorized)
			return
		}

		claims := &Claims{}
		token, err := jwt.ParseWithClaims(cookie.Value, claims, func(t *jwt.Token) (interface{}, error) {
			return []byte("1234vvv"), nil
		})

		if err != nil || !token.Valid {
			renderError(w, "Authentication required", http.StatusUnauthorized)
			return
		}

		hash := sha256.Sum256([]byte(pass))
		expectedHash := hex.EncodeToString(hash[:])

		if claims.PasswordHash != expectedHash {
			renderError(w, "Authentication required", http.StatusUnauthorized)
			return
		}
		next(w, r)
	}
}

func tasksHandler(w http.ResponseWriter, r *http.Request) {
	search := r.URL.Query().Get("search")

	tasks, err := db.Tasks(50, search)
	if err != nil {
		renderError(w, err.Error(), http.StatusInternalServerError)
		return
	}

	if tasks == nil {
		tasks = []db.Task{}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(TasksResp{Tasks: tasks})
}

func taskHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		id := r.URL.Query().Get("id")
		if id == "" {
			renderError(w, "ID not specified", http.StatusBadRequest)
			return
		}
		task, err := db.GetTask(id)
		if err != nil {
			renderError(w, err.Error(), http.StatusNotFound)
			return
		}
		sendResponse(w, task, http.StatusOK)

	case http.MethodPost:
		createTask(w, r)

	case http.MethodPut:
		updateTask(w, r)

	case http.MethodDelete:
		id := r.URL.Query().Get("id")
		if id == "" {
			renderError(w, "ID not specified", http.StatusBadRequest)
			return
		}
		if err := db.DeleteTask(id); err != nil {
			renderError(w, err.Error(), http.StatusInternalServerError)
			return
		}
		sendResponse(w, map[string]interface{}{}, http.StatusOK)

	default:
		renderError(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func createTask(w http.ResponseWriter, r *http.Request) {
	var req TaskReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		renderError(w, "Error deserializing JSON", http.StatusBadRequest)
		return
	}

	if req.Title == "" {
		renderError(w, "The issue title is not specified", http.StatusBadRequest)
		return
	}

	finalDate, err := validateAndFormatDate(req.Date, req.Repeat)
	if err != nil {
		renderError(w, err.Error(), http.StatusInternalServerError)
		return
	}

	id, err := db.AddTask(&db.Task{
		Date:    finalDate,
		Title:   req.Title,
		Comment: req.Comment,
		Repeat:  req.Repeat,
	})
	if err != nil {
		renderError(w, err.Error(), http.StatusInternalServerError)
		return
	}

	sendResponse(w, map[string]string{"id": strconv.FormatInt(id, 10)}, http.StatusOK)
}

func updateTask(w http.ResponseWriter, r *http.Request) {
	var req TaskReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		renderError(w, "Error deserializing JSON", http.StatusBadRequest)
		return
	}

	if req.ID == "" || req.Title == "" {
		renderError(w, "No ID or title specified", http.StatusBadRequest)
		return
	}

	finalDate, err := validateAndFormatDate(req.Date, req.Repeat)
	if err != nil {
		renderError(w, err.Error(), http.StatusInternalServerError)
		return
	}

	err = db.UpdateTask(&db.Task{
		ID:      req.ID,
		Date:    finalDate,
		Title:   req.Title,
		Comment: req.Comment,
		Repeat:  req.Repeat,
	})
	if err != nil {
		renderError(w, err.Error(), http.StatusInternalServerError)
		return
	}

	sendResponse(w, map[string]interface{}{}, http.StatusOK)
}

func validateAndFormatDate(reqDate, repeat string) (string, error) {
	now := time.Now().Truncate(24 * time.Hour)
	if reqDate == "" {
		return now.Format(dateFormat), nil
	}

	taskDate, err := time.Parse(dateFormat, reqDate)
	if err != nil {
		return "", fmt.Errorf("Incorrect date format")
	}

	if taskDate.Before(now) {
		if repeat == "" {
			return now.Format(dateFormat), nil
		}
		next, err := nextdate.NextDate(now, reqDate, repeat)
		if err != nil {
			return "", err
		}
		return next, nil
	}
	return reqDate, nil
}

func doneTaskHandler(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if id == "" {
		renderError(w, "ID not specified", http.StatusBadRequest)
		return
	}

	task, err := db.GetTask(id)
	if err != nil {
		renderError(w, "Issue not found", http.StatusBadRequest)
		return
	}

	if task.Repeat == "" {
		err = db.DeleteTask(id)
		if err != nil {
			renderError(w, err.Error(), http.StatusInternalServerError)
			return
		}
	} else {
		next, err := nextdate.NextDate(time.Now(), task.Date, task.Repeat)
		if err != nil {
			renderError(w, "Error in calculating the next date: "+err.Error(), http.StatusBadRequest)
			return
		}

		err = db.UpdateTaskDate(id, next)
		if err != nil {
			renderError(w, err.Error(), http.StatusInternalServerError)
			return
		}
	}

	sendResponse(w, map[string]interface{}{}, http.StatusOK)
}

func signInHandler(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Password string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		renderError(w, "Error deserializing JSON", http.StatusBadRequest)
		return
	}

	expectedPass := os.Getenv("TODO_PASSWORD")
	if expectedPass == "" {
		expectedPass = "1234vvv"
	}
	if req.Password != expectedPass {
		renderError(w, "Invalid password", http.StatusBadRequest)
		return
	}

	hash := sha256.Sum256([]byte(expectedPass))
	hashStr := hex.EncodeToString(hash[:])

	claims := Claims{
		PasswordHash: hashStr,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(8 * time.Hour)),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signedToken, err := token.SignedString([]byte("1234vvv"))
	if err != nil {
		renderError(w, "Token generation error", http.StatusBadRequest)
		return
	}

	sendResponse(w, map[string]string{"token": signedToken}, http.StatusOK)
}

func nextDateHandler(w http.ResponseWriter, r *http.Request) {
	nowStr := r.URL.Query().Get("now")
	dateStr := r.URL.Query().Get("date")
	repeat := r.URL.Query().Get("repeat")

	now, err := time.Parse(dateFormat, nowStr)
	if err != nil {
		http.Error(w, "Invalid 'now' date", http.StatusBadRequest)
		return
	}

	next, err := nextdate.NextDate(now, dateStr, repeat)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "text/plain")
	w.Write([]byte(next))
}

func sendResponse(w http.ResponseWriter, data interface{}, statusCode int) {
	w.Header().Set("Content-Type", "application/json; charset=UTF-8")
	w.WriteHeader(statusCode)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		log.Printf("Error encoding JSON: %v", err)
	}
}

func renderError(w http.ResponseWriter, msg string, statusCode int) {
	sendResponse(w, map[string]string{"error": msg}, statusCode)
}
