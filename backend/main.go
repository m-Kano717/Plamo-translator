package main

import (
	"database/sql"
	"fmt"
	"io"
	"net/http"
	"os"
)

func main() {
	var db, err = openDb()
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	http.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		var isOption bool = CORSmethod(w, r)
		if isOption {
			return
		}
		fmt.Fprintln(w, "OK")
	})

	http.HandleFunc("/api/main", func(w http.ResponseWriter, r *http.Request) {
		var isOption bool = CORSmethod(w, r)
		if isOption {
			return
		}

		if r.Method == http.MethodPost {
			var body, err = getText(r)
			if err != nil {
				http.Error(w, "読み取り失敗", http.StatusInternalServerError)
				return
			}
			fmt.Fprintln(w, body)
			return
		} else if r.Method == http.MethodGet {
			fmt.Fprintln(w, "Hello from Go")
			return
		} else {
			http.Error(w, "不明なリクエスト", http.StatusMethodNotAllowed)
			return
		}
	})

	defer db.Close()
	fmt.Println("Server started at :8080")
	http.ListenAndServe(":8080", nil)

}

func CORSmethod(w http.ResponseWriter, r *http.Request) bool {
	w.Header().Set("Access-Control-Allow-Origin", "http://localhost:5173")
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusNoContent)
		return true
	}
	return false

}

func getText(r *http.Request) (string, error) {
	var body, err = io.ReadAll(r.Body)
	return string(body), err
}

func openDb() (*sql.DB, error) {
	return initDB()
}
