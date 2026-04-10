package db

import (
	"database/sql"
	"fmt"
	"log"
	"strconv"
	"time"

	_ "modernc.org/sqlite"
)

var DB *sql.DB

const schema = `
CREATE TABLE IF NOT EXISTS scheduler (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    date CHAR(8) NOT NULL DEFAULT "",
    title VARCHAR(255) NOT NULL DEFAULT "",
    comment TEXT NOT NULL DEFAULT "",
    repeat VARCHAR(128) NOT NULL DEFAULT ""
);

CREATE INDEX IF NOT EXISTS idx_date ON scheduler(date);
`

func Init(dbFile string) error {
	log.Printf("DB Init: file=%s", dbFile)

	var err error
	DB, err = sql.Open("sqlite", dbFile)
	if err != nil {
		log.Printf("Error opening DB: %v", err)
		return err
	}

	if err = DB.Ping(); err != nil {
		log.Printf("Error pinging DB: %v", err)
		return err
	}

	log.Println("Ensuring schema exists...")
	_, err = DB.Exec(schema)
	if err != nil {
		log.Printf("Error creating schema: %v", err)
		return err
	}

	var name string
	err = DB.QueryRow("SELECT name FROM sqlite_master WHERE type='table' AND name='scheduler'").Scan(&name)
	if err != nil {
		log.Printf("ERROR: Table 'scheduler' not found after creation!")
		return err
	}
	log.Println("Table 'scheduler' verified")

	return nil
}

func Close() error {
	if DB != nil {
		return DB.Close()
	}
	return nil
}

func AddTask(task *Task) (int64, error) {
	query := `INSERT INTO scheduler (date, title, comment, repeat)
              VALUES (?, ?, ?, ?)`

	result, err := DB.Exec(query, task.Date, task.Title, task.Comment, task.Repeat)
	if err != nil {
		return 0, err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return 0, err
	}

	return id, nil
}

func NextDate(now time.Time, date string, repeat string) (string, error) {
	if repeat == "" {
		return "", fmt.Errorf("repeat rule is empty")
	}

	t, err := time.Parse("20060102", date)
	if err != nil {
		return "", err
	}

	nowDate := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())

	for {
		if repeat == "y" {
			t = t.AddDate(1, 0, 0)
		} else if len(repeat) > 2 && repeat[:2] == "d " {
			daysStr := repeat[2:]
			days, err := strconv.Atoi(daysStr)
			if err != nil {
				return "", fmt.Errorf("invalid days format")
			}
			if days > 400 {
				return "", fmt.Errorf("days limit exceeded")
			}
			t = t.AddDate(0, 0, days)
		} else {
			return "", fmt.Errorf("unsupported repeat format")
		}

		if !t.Before(nowDate) {
			break
		}
	}

	return t.Format("20060102"), nil
}

func Tasks(limit int, search string) ([]Task, error) {
	var rows *sql.Rows
	var err error

	if search == "" {
		rows, err = DB.Query("SELECT id, date, title, comment, repeat FROM scheduler ORDER BY date LIMIT ?", limit)
	} else {
		parsedDate, errDate := time.Parse("02.01.2006", search)

		if errDate == nil {
			rows, err = DB.Query("SELECT id, date, title, comment, repeat FROM scheduler WHERE date = ? ORDER BY date LIMIT ?",
				parsedDate.Format("20060102"), limit)
		} else {
			searchTerm := "%" + search + "%"
			rows, err = DB.Query("SELECT id, date, title, comment, repeat FROM scheduler WHERE title LIKE ? OR comment LIKE ? ORDER BY date LIMIT ?",
				searchTerm, searchTerm, limit)
		}
	}

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tasks []Task
	for rows.Next() {
		var t Task
		err := rows.Scan(&t.ID, &t.Date, &t.Title, &t.Comment, &t.Repeat)
		if err != nil {
			return nil, err
		}
		tasks = append(tasks, t)
	}

	return tasks, nil
}

func GetTask(id string) (*Task, error) {
	row := DB.QueryRow("SELECT id, date, title, comment, repeat FROM scheduler WHERE id = ?", id)

	var t Task
	var idInt int64
	err := row.Scan(&idInt, &t.Date, &t.Title, &t.Comment, &t.Repeat)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("issue not found")
		}
		return nil, err
	}
	t.ID = strconv.FormatInt(idInt, 10)
	return &t, nil
}

func UpdateTask(task *Task) error {
	res, err := DB.Exec(
		`UPDATE scheduler 
		 SET date = ?, title = ?, comment = ?, repeat = ? 
		 WHERE id = ?`,
		task.Date, task.Title, task.Comment, task.Repeat, task.ID,
	)
	if err != nil {
		return err
	}

	count, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if count == 0 {
		return fmt.Errorf("the issue with the specified id was not found")
	}

	return nil
}

func DeleteTask(id string) error {
	res, err := DB.Exec("DELETE FROM scheduler WHERE id = ?", id)
	if err != nil {
		return err
	}
	count, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if count == 0 {
		return fmt.Errorf("issue not found")
	}
	return nil
}

func UpdateTaskDate(id string, nextDate string) error {
	res, err := DB.Exec("UPDATE scheduler SET date = ? WHERE id = ?", nextDate, id)
	if err != nil {
		return err
	}
	count, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if count == 0 {
		return fmt.Errorf("issue not found")
	}
	return nil
}
