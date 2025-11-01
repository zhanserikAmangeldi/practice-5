package main

import (
	"database/sql"
	"encoding/json"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

type job struct {
	ID        int       `json:"id"`
	Title     string    `json:"title"`
	Company   string    `json:"company"`
	Salary    int       `json:"salary"`
	CreatedAt time.Time `json:"created_at"`
}

type response struct {
	Items       []job `json:"items"`
	NextAfterID int   `json:"next_after_id"`
}

func main() {
	db, err := sql.Open("sqlite3", "test")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	router := http.NewServeMux()

	router.HandleFunc("/jobs", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "method not allowed", 405)
			return
		}

		company := r.URL.Query().Get("company")
		createdAt := r.URL.Query().Get("created_at")
		afterIDStr := r.URL.Query().Get("after_id")
		limitStr := r.URL.Query().Get("limit")

		limit := 10
		if limitStr != "" {
			parsedLimit, err := strconv.Atoi(limitStr)
			if err != nil || parsedLimit < 1 || parsedLimit > 100 {
				http.Error(w, "invalid limit", http.StatusBadRequest)
				return
			}
			limit = parsedLimit
		}

		var afterID int
		if afterIDStr != "" {
			parsedAfterID, err := strconv.Atoi(afterIDStr)
			if err != nil || parsedAfterID < 1 {
				http.Error(w, "invalid after_id", http.StatusBadRequest)
				return
			}
			afterID = parsedAfterID
		}

		query := "SELECT * FROM job"
		args := []any{}
		where := []string{}

		if company != "" {
			where = append(where, "company = ?")
			args = append(args, company)
		}

		if createdAt != "" {
			parsedTime, err := time.Parse(time.RFC3339, createdAt)
			if err != nil {
				http.Error(w, "invalid created_at format, use RFC3339", http.StatusBadRequest)
				return
			}
			where = append(where, "created_at >= ?")
			args = append(args, parsedTime.Format("2006-01-02 15:04:05"))
		}

		if afterID > 0 {
			where = append(where, "(created_at, id) < (SELECT created_at, id FROM job WHERE id = ?)")
			args = append(args, afterID)
		}

		if len(where) > 0 {
			query += " WHERE " + strings.Join(where, " AND ")
		}

		query += " ORDER BY created_at DESC, id DESC"

		query += " LIMIT ?"
		args = append(args, limit)

		jobs := []job{}

		start := time.Now()
		rows, err := db.Query(query, args...)
		log.Default().Println(query, args)

		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		defer rows.Close()

		for rows.Next() {
			var job job
			if err := rows.Scan(&job.ID, &job.Title, &job.Company, &job.Salary, &job.CreatedAt); err != nil {
				http.Error(w, err.Error(), 500)
				return
			}
			jobs = append(jobs, job)
		}

		if err := rows.Err(); err != nil {
			http.Error(w, err.Error(), 500)
			return
		}

		nextAfterID := 0
		if len(jobs) > 0 {
			nextAfterID = jobs[0].ID
		}

		response := response{
			Items:       jobs,
			NextAfterID: nextAfterID,
		}

		w.Header().Set("X-Query-Time", time.Since(start).String())
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(response)
	})
	http.ListenAndServe(":8000", router)
}
