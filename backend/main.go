package main

import (
	"database/sql"
	"encoding/json"
	"log"
	"net/http"
	"time"

	_ "github.com/lib/pq"
)

type User struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

var db *sql.DB

func main() {
	var err error

	connStr := "host=db user=postgres password=postgres dbname=mydb port=5432 sslmode=disable"

	db, err = sql.Open("postgres", connStr)
	if err != nil {
		log.Fatal("❌ Failed to open DB:", err)
	}

	// 🔥 RETRY LOGIC (IMPORTANT FIX)
	for i := 0; i < 10; i++ {
		err = db.Ping()
		if err == nil {
			log.Println("✅ Connected to DB")
			break
		}
		log.Println("⏳ Waiting for DB...", err)
		time.Sleep(2 * time.Second)
	}

	if err != nil {
		log.Fatal("❌ DB not reachable after retries:", err)
	}

	http.HandleFunc("/users", usersHandler)

	log.Println("🚀 Server running on port 8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

// 👇 GET + POST handler
func usersHandler(w http.ResponseWriter, r *http.Request) {

	// Enable CORS (important for Angular)
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")

	if r.Method == "OPTIONS" {
		return
	}

	switch r.Method {

	case "GET":
		rows, err := db.Query("SELECT id, name FROM users")
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		defer rows.Close()

		var users []User

		for rows.Next() {
			var user User
			err := rows.Scan(&user.ID, &user.Name)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			users = append(users, user)
		}

		json.NewEncoder(w).Encode(users)

	case "POST":
		var user User
		err := json.NewDecoder(r.Body).Decode(&user)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		_, err = db.Exec("INSERT INTO users(name) VALUES($1)", user.Name)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(user)

	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}