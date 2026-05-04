package apitests

import (
	"database/sql"
	"fmt"
	"net/http"
	"os"
	"testing"
	"time"

	_ "github.com/lib/pq"
)

var apiBaseURL string
var db *sql.DB

func TestMain(m *testing.M) {
	apiBaseURL = os.Getenv("API_BASE_URL")
	if apiBaseURL == "" {
		apiBaseURL = "http://localhost:8080"
	}

	dsn := "postgres://cookbook:cookbook@db:5432/cookbook?sslmode=disable"
	var err error
	db, err = sql.Open("postgres", dsn)
	if err != nil {
		fmt.Println("failed to connect db:", err)
		os.Exit(1)
	}

	if err := db.Ping(); err != nil {
		fmt.Println("db not ready:", err)
		os.Exit(1)
	}

	if err := waitForAPI(apiBaseURL, 30*time.Second); err != nil {
		fmt.Println("api not ready:", err)
		os.Exit(1)
	}

	code := m.Run()

	db.Close()
	os.Exit(code)
}

func waitForAPI(url string, timeout time.Duration) error {
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		resp, err := http.Get(url + "/api/products")
		if err == nil {
			_ = resp.Body.Close()
			if resp.StatusCode == http.StatusOK || resp.StatusCode == http.StatusNoContent || resp.StatusCode == http.StatusNotFound {
				return nil
			}
		}
		time.Sleep(500 * time.Millisecond)
	}
	return fmt.Errorf("timeout waiting for API at %s", url)
}