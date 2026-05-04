package apitests

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"io"
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
)

func cleanupDB(t *testing.T, db *sql.DB) error {
	queries := []string{
		"TRUNCATE dish_items CASCADE",
		"TRUNCATE dishes CASCADE",
		"TRUNCATE products CASCADE",
	}

	for _, q := range queries {
		_, err := db.Exec(q);
		require.NoError(t,  err)
	}
	return nil
}

func request(t *testing.T, method, path string, payload interface{}) (*http.Response, []byte) {
	t.Helper()

	var body io.Reader
	if payload != nil {
		data, err := json.Marshal(payload)
		require.NoError(t, err)
		body = bytes.NewReader(data)
	}

	req, err := http.NewRequest(method, apiBaseURL+path, body)
	require.NoError(t, err)
	if payload != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	resp, err := http.DefaultClient.Do(req)
	require.NoError(t, err)

	respBody, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	require.NoError(t, resp.Body.Close())
	return resp, respBody
}

func createProduct(t *testing.T, payload map[string]any) map[string]any {
	t.Helper()
	resp, body := request(t, http.MethodPost, "/api/products", payload)
	require.Equal(t, http.StatusOK, resp.StatusCode, string(body))

	var created map[string]any
	require.NoError(t, json.Unmarshal(body, &created))
	return created
}

func createDish(t *testing.T, payload map[string]any) map[string]any {
	t.Helper()
	resp, body := request(t, http.MethodPost, "/api/dishes", payload)
	require.Equal(t, http.StatusOK, resp.StatusCode, string(body))

	var created map[string]any
	require.NoError(t, json.Unmarshal(body, &created))
	return created
}