package api

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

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

		if len(pass) > 0 {
			cookie, err := r.Cookie("token")
			if err != nil {
				http.Error(w, "Authentification required", http.StatusUnauthorized)
				return
			}

			claims := &Claims{}
			token, err := jwt.ParseWithClaims(cookie.Value, claims, func(t *jwt.Token) (interface{}, error) {
				return []byte("1234vvv"), nil
			})

			if err != nil || !token.Valid {
				http.Error(w, "Authentification required", http.StatusUnauthorized)
				return
			}

			hash := sha256.Sum256([]byte(pass))
			expectedHash := hex.EncodeToString(hash[:])

			if claims.PasswordHash != expectedHash {
				http.Error(w, "Authentification required", http.StatusUnauthorized)
				return
			}
		}
		next(w, r)
	}
}
func tasksHandler(w http.ResponseWriter, r *http.Request) {
	search := r.URL.Query().Get("search")

	tasks, err := db.Tasks(50, search)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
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
			renderError(w, "ID not specified")
			return
		}
		task, err := db.GetTask(id)
		if err != nil {
			renderError(w, err.Error())
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(task)

	case http.MethodPost:
		createTask(w, r)

	case http.MethodPut:
		updateTask(w, r)

	case http.MethodDelete:
		id := r.URL.Query().Get("id")
		if id == "" {
			renderError(w, "ID not specified")
			return
		}
		err := db.DeleteTask(id)
		if err != nil {
			renderError(w, err.Error())
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{})

	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func renderError(w http.ResponseWriter, msg string) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"error": msg})
}

func createTask(w http.ResponseWriter, r *http.Request) {
	var req TaskReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		renderError(w, "Error deserializing JSON")
		return
	}

	if req.Title == "" {
		renderError(w, "The issue title is not specified")
		return
	}

	finalDate, err := validateAndFormatDate(req.Date, req.Repeat)
	if err != nil {
		renderError(w, err.Error())
		return
	}

	id, err := db.AddTask(&db.Task{
		Date:    finalDate,
		Title:   req.Title,
		Comment: req.Comment,
		Repeat:  req.Repeat,
	})
	if err != nil {
		renderError(w, err.Error())
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"id": strconv.FormatInt(id, 10)})
}

func updateTask(w http.ResponseWriter, r *http.Request) {
	var req TaskReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		renderError(w, "Error deserializing JSON")
		return
	}

	if req.ID == "" || req.Title == "" {
		renderError(w, "No ID or title specified")
		return
	}

	finalDate, err := validateAndFormatDate(req.Date, req.Repeat)
	if err != nil {
		renderError(w, err.Error())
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
		renderError(w, err.Error())
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{})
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
		next, err := NextDate(now, reqDate, repeat)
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
		renderError(w, "ID not specified")
		return
	}

	task, err := db.GetTask(id)
	if err != nil {
		renderError(w, "Issue not found")
		return
	}

	if task.Repeat == "" {
		err = db.DeleteTask(id)
		if err != nil {
			renderError(w, err.Error())
			return
		}
	} else {
		next, err := NextDate(time.Now(), task.Date, task.Repeat)
		if err != nil {
			renderError(w, "Error in calculating the next date: "+err.Error())
			return
		}

		err = db.UpdateTaskDate(id, next)
		if err != nil {
			renderError(w, err.Error())
			return
		}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{})
}

func signInHandler(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Password string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		renderError(w, "Error deserializing JSON")
		return
	}

	expectedPass := os.Getenv("TODO_PASSWORD")
	if expectedPass == "" {
		expectedPass = "1234vvv"
	}
	if req.Password != expectedPass {
		renderError(w, "Invalid password")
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
		renderError(w, "Token generation error")
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"token": signedToken})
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

	next, err := NextDate(now, dateStr, repeat)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "text/plain")
	w.Write([]byte(next))
}

func NextDate(now time.Time, dstart string, repeat string) (string, error) {
	if repeat == "" {
		return "", fmt.Errorf("cannot be empty")
	}

	date, err := time.Parse(dateFormat, dstart)
	if err != nil {
		return "", fmt.Errorf("incorrect date format")
	}

	parts := strings.Split(repeat, " ")
	rule := parts[0]

	var res string
	switch rule {
	case "y":
		res = nextYear(now, date)
	case "d":
		if len(parts) < 2 {
			return "", fmt.Errorf("the number of days is not specified")
		}
		days, err := strconv.Atoi(parts[1])
		if err != nil || days > 400 || days <= 0 {
			return "", fmt.Errorf("incorrect number of days")
		}
		res = nextDays(now, date, days)
	case "w":
		if len(parts) < 2 {
			return "", fmt.Errorf("week days not specified")
		}
		res = nextWeek(now, date, parts[1])
	case "m":
		if len(parts) < 2 {
			return "", fmt.Errorf("month days not specified")
		}
		months := ""
		if len(parts) > 2 {
			months = parts[2]
		}
		res = nextMonth(now, date, parts[1], months)
	default:
		return "", fmt.Errorf("unsupported rule")
	}

	if res == "" {
		return "", fmt.Errorf("invalid repeat rule values")
	}
	return res, nil
}

func contains(s []int, e int) bool {
	for _, a := range s {
		if a == e {
			return true
		}
	}
	return false
}

func nextWeek(now time.Time, date time.Time, weekdaysStr string) string {
	daysParts := strings.Split(weekdaysStr, ",")
	var weekdays []int
	for _, p := range daysParts {
		d, err := strconv.Atoi(strings.TrimSpace(p))
		if err != nil || d < 1 || d > 7 {
			return ""
		}
		if d == 7 {
			d = 0
		}
		weekdays = append(weekdays, d)
	}

	nextDate := date
	for i := 0; i < 3650; i++ {
		nextDate = nextDate.AddDate(0, 0, 1)
		if contains(weekdays, int(nextDate.Weekday())) && nextDate.After(now) {
			return nextDate.Format(dateFormat)
		}
	}
	return ""
}

func nextMonth(now time.Time, date time.Time, daysStr string, monthsStr string) string {
	parseList := func(s string, min, max int) ([]int, bool) {
		var res []int
		if s == "" {
			return res, true
		}
		parts := strings.Split(s, ",")
		for _, p := range parts {
			val, err := strconv.Atoi(strings.TrimSpace(p))
			if err != nil || val < min || val > max || val == 0 {
				return nil, false
			}
			res = append(res, val)
		}
		return res, true
	}

	targetDays, okDays := parseList(daysStr, -2, 31)
	targetMonths, okMonths := parseList(monthsStr, 1, 12)

	if !okDays || !okMonths || len(targetDays) == 0 {
		return ""
	}

	nextDate := date
	for i := 0; i < 3650; i++ {
		nextDate = nextDate.AddDate(0, 0, 1)

		if len(targetMonths) > 0 && !contains(targetMonths, int(nextDate.Month())) {
			continue
		}

		dayMatch := false
		lastDay := time.Date(nextDate.Year(), nextDate.Month()+1, 0, 0, 0, 0, 0, time.UTC).Day()

		for _, d := range targetDays {
			if d > 0 && nextDate.Day() == d {
				dayMatch = true
			} else if d < 0 {
				if nextDate.Day() == lastDay+d+1 {
					dayMatch = true
				}
			}
		}

		if dayMatch && nextDate.After(now) {
			return nextDate.Format(dateFormat)
		}
	}
	return ""
}

func nextYear(now time.Time, date time.Time) string {
	nextDate := date.AddDate(1, 0, 0)
	for !nextDate.After(now) {
		nextDate = nextDate.AddDate(1, 0, 0)
	}
	return nextDate.Format(dateFormat)
}

func nextDays(now time.Time, date time.Time, days int) string {
	nextDate := date.AddDate(0, 0, days)
	for !nextDate.After(now) {
		nextDate = nextDate.AddDate(0, 0, days)
	}
	return nextDate.Format(dateFormat)
}
