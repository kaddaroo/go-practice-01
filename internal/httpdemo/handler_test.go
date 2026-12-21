package httpdemo

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

func request(handler http.Handler, method, path, body, contentType string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	out := httptest.NewRecorder()
	handler.ServeHTTP(out, req)
	return out
}
func TestHealth(t *testing.T) {
	out := request(NewHandler(NewStore()), "GET", "/health", "", "")
	if out.Code != 200 || out.Header().Get("Content-Type") != "application/json; charset=utf-8" || !strings.Contains(out.Body.String(), `"status":"ok"`) {
		t.Fatalf("health: %d %q", out.Code, out.Body.String())
	}
}
func TestCreateAndList(t *testing.T) {
	h := NewHandler(NewStore())
	empty := request(h, "GET", "/tasks", "", "")
	if empty.Code != 200 || strings.TrimSpace(empty.Body.String()) != "[]" {
		t.Fatalf("empty: %d %q", empty.Code, empty.Body.String())
	}
	created := request(h, "POST", "/tasks", `{"title":"Изучить HTTP","priority":2}`, "application/json; charset=utf-8")
	if created.Code != 201 {
		t.Fatalf("create: %d %q", created.Code, created.Body.String())
	}
	var task Task
	if err := json.Unmarshal(created.Body.Bytes(), &task); err != nil || task.ID != 1 || task.Title != "Изучить HTTP" || task.Status != "new" || task.Priority != 2 {
		t.Fatalf("created: %+v %v", task, err)
	}
	listed := request(h, "GET", "/tasks", "", "")
	var items []Task
	if err := json.Unmarshal(listed.Body.Bytes(), &items); err != nil || len(items) != 1 || items[0] != task {
		t.Fatalf("list: %+v %v", items, err)
	}
}
func TestErrors(t *testing.T) {
	cases := []struct {
		name, body, contentType string
		code                    int
	}{
		{"no header", `{}`, "", 415},
		{"wrong header", `{}`, "text/plain", 415},
		{"bad JSON", `{oops`, "application/json", 400},
		{"unknown field", `{"title":"A","priority":2,"extra":1}`, "application/json", 400},
		{"two JSON", `{"title":"A","priority":2}{"title":"B","priority":2}`, "application/json", 400},
		{"blank title", `{"title":"  ","priority":2}`, "application/json", 400},
		{"bad priority", `{"title":"A","priority":4}`, "application/json", 400},
		{"no priority", `{"title":"A"}`, "application/json", 400},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			s := NewStore()
			got := request(NewHandler(s), "POST", "/tasks", tc.body, tc.contentType)
			if got.Code != tc.code || len(s.List()) != 0 {
				t.Fatalf("status=%d len=%d body=%s", got.Code, len(s.List()), got.Body.String())
			}
		})
	}
	big := `{"title":"` + strings.Repeat("X", 1<<20) + `","priority":2}`
	large := request(NewHandler(NewStore()), "POST", "/tasks", big, "application/json")
	if large.Code != 413 {
		t.Fatalf("large body: %d", large.Code)
	}
}
func TestRouting(t *testing.T) {
	h := NewHandler(NewStore())
	if r := request(h, "PUT", "/tasks", "", ""); r.Code != 405 {
		t.Fatalf("PUT: %d", r.Code)
	}
	if r := request(h, "GET", "/missing", "", ""); r.Code != 404 {
		t.Fatalf("missing: %d", r.Code)
	}
}
func TestConcurrentStore(t *testing.T) {
	s := NewStore()
	const n = 100
	var wg sync.WaitGroup
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			if _, err := s.Add(fmt.Sprintf("Задача %d", i), 2); err != nil {
				t.Errorf("Add: %v", err)
			}
			_ = s.List()
		}(i)
	}
	wg.Wait()
	tasks := s.List()
	if len(tasks) != n {
		t.Fatalf("задач %d вместо %d", len(tasks), n)
	}
	ids := make(map[int64]bool)
	for _, task := range tasks {
		if ids[task.ID] {
			t.Fatalf("повтор ID %d", task.ID)
		}
		ids[task.ID] = true
	}
}
