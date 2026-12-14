package httpapi

// Runs the 11 assessment test cases through the real router, services, tokens and
// password hashing. Only the database is replaced, by an in-memory store.

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http/httptest"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"

	"secure-task-api/internal/auth"
	"secure-task-api/internal/model"
	"secure-task-api/internal/service"
)

type memory struct {
	users []model.User
	tasks []model.Task
	next  int64
}

func (m *memory) CreateUser(_ context.Context, u model.User) (model.User, error) {
	if slices.ContainsFunc(m.users, func(x model.User) bool { return x.Email == u.Email }) {
		return model.User{}, model.ErrEmailTaken
	}
	m.next++
	u.ID, u.CreatedAt = m.next, time.Now()
	m.users = append(m.users, u)
	return u, nil
}
func (m *memory) findUser(match func(model.User) bool) (model.User, error) {
	if i := slices.IndexFunc(m.users, match); i >= 0 {
		return m.users[i], nil
	}
	return model.User{}, model.ErrNotFound
}
func (m *memory) UserByEmail(_ context.Context, email string) (model.User, error) {
	return m.findUser(func(u model.User) bool { return u.Email == email })
}
func (m *memory) UserByID(_ context.Context, id int64) (model.User, error) {
	return m.findUser(func(u model.User) bool { return u.ID == id })
}
func (m *memory) ListUsers(context.Context) ([]model.User, error) { return m.users, nil }
func (m *memory) UpdateUserRole(_ context.Context, id int64, role string) (model.User, error) {
	for i := range m.users {
		if m.users[i].ID == id {
			m.users[i].Role = role
			return m.users[i], nil
		}
	}
	return model.User{}, model.ErrNotFound
}
func (m *memory) CreateTask(_ context.Context, t model.Task) (model.Task, error) {
	m.next++
	t.ID, t.CreatedAt = m.next, time.Now()
	m.tasks = append(m.tasks, t)
	return t, nil
}
func (m *memory) ListTasks(_ context.Context, f model.TaskFilter) ([]model.Task, int, error) {
	out := []model.Task{}
	for _, t := range m.tasks {
		if (f.OwnerID == 0 || t.CreatedBy == f.OwnerID) && (f.Status == "" || t.Status == f.Status) {
			out = append(out, t)
		}
	}
	total := len(out)
	if f.Limit > 0 {
		start := min((f.Page-1)*f.Limit, total)
		out = out[start:min(start+f.Limit, total)]
	}
	return out, total, nil
}
func (m *memory) taskIndex(id int64) int {
	return slices.IndexFunc(m.tasks, func(t model.Task) bool { return t.ID == id })
}
func (m *memory) TaskByID(_ context.Context, id int64) (model.Task, error) {
	if i := m.taskIndex(id); i >= 0 {
		return m.tasks[i], nil
	}
	return model.Task{}, model.ErrNotFound
}
func (m *memory) UpdateTask(_ context.Context, t model.Task) (model.Task, error) {
	m.tasks[m.taskIndex(t.ID)] = t
	return t, nil
}
func (m *memory) DeleteTask(_ context.Context, id int64) error {
	i := m.taskIndex(id)
	m.tasks = slices.Delete(m.tasks, i, i+1)
	return nil
}

const secret = "test-secret-that-is-at-least-32-characters"

func TestAssessmentScenarios(t *testing.T) {
	gin.SetMode(gin.TestMode)
	store := &memory{}
	users, err := service.NewUsers(store, auth.BcryptHasher{Cost: bcrypt.MinCost})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := users.EnsureAdmin(context.Background(), "Admin", "admin@example.com", "Admin@12345"); err != nil {
		t.Fatal(err)
	}
	router := NewRouter(users, service.NewTasks(store), auth.NewTokenManager(secret, time.Hour))

	call := func(t *testing.T, method, path, token, body string, want int) string {
		t.Helper()
		req := httptest.NewRequest(method, path, bytes.NewBufferString(body))
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		if rec.Code != want {
			t.Fatalf("%s %s: status %d, want %d; body %s", method, path, rec.Code, want, rec.Body)
		}
		if strings.Contains(rec.Body.String(), "password_hash") || strings.Contains(rec.Body.String(), "$2a$") {
			t.Fatalf("%s %s exposed a password hash: %s", method, path, rec.Body)
		}
		return rec.Body.String()
	}
	login := func(t *testing.T, email, password string) string {
		t.Helper()
		var res struct{ Data struct{ Token string } }
		body := call(t, "POST", "/api/auth/login", "", `{"email":"`+email+`","password":"`+password+`"}`, 200)
		if err := json.Unmarshal([]byte(body), &res); err != nil || res.Data.Token == "" {
			t.Fatalf("no token in %s", body)
		}
		return res.Data.Token
	}
	createTask := func(t *testing.T, token string) string {
		t.Helper()
		var res struct{ Data model.Task }
		body := call(t, "POST", "/api/tasks", token, `{"title":"Write report","description":"Week 7"}`, 201)
		if err := json.Unmarshal([]byte(body), &res); err != nil || res.Data.Status != model.StatusPending {
			t.Fatalf("unexpected task %s", body)
		}
		return "/api/tasks/" + strconv.FormatInt(res.Data.ID, 10)
	}

	var userA, userB, admin, taskA, taskB string
	update := `{"title":"Changed","description":"","status":"Completed"}`

	// Subtests share state and run in order.
	t.Run("01 register", func(t *testing.T) {
		call(t, "POST", "/api/auth/register", "", `{"name":"User A","email":"a@example.com","password":"Password@1"}`, 201)
		call(t, "POST", "/api/auth/register", "", `{"name":"User B","email":"b@example.com","password":"Password@1"}`, 201)
		call(t, "POST", "/api/auth/register", "", `{"name":"X","email":"bad","password":"1"}`, 400)
		call(t, "POST", "/api/auth/register", "", `{"name":"Eve","email":"e@example.com","password":"Password@1","role":"admin"}`, 400)
		if u := store.users[1]; u.PasswordHash == "Password@1" || u.Role != model.RoleUser {
			t.Fatal("password must be hashed and role must be user")
		}
	})
	t.Run("02 duplicate email", func(t *testing.T) {
		call(t, "POST", "/api/auth/register", "", `{"name":"Again","email":"A@Example.com","password":"Password@1"}`, 409)
	})
	t.Run("03 valid login", func(t *testing.T) {
		userA = login(t, "a@example.com", "Password@1")
		userB = login(t, "b@example.com", "Password@1")
		admin = login(t, "admin@example.com", "Admin@12345")
	})
	t.Run("04 wrong password", func(t *testing.T) {
		wrong := call(t, "POST", "/api/auth/login", "", `{"email":"a@example.com","password":"nope-nope"}`, 401)
		unknown := call(t, "POST", "/api/auth/login", "", `{"email":"no@example.com","password":"nope-nope"}`, 401)
		if wrong != unknown {
			t.Fatal("responses must not reveal whether an email exists")
		}
	})
	t.Run("05 no token", func(t *testing.T) {
		call(t, "GET", "/api/tasks", "", "", 401)
	})
	t.Run("06 invalid or expired token", func(t *testing.T) {
		expired, _ := auth.NewTokenManager(secret, -time.Minute).Issue(2)
		forged, _ := auth.NewTokenManager("another-secret-that-is-32-characters-long", time.Hour).Issue(1)
		for _, token := range []string{"not-a-token", expired, forged, userA + "x"} {
			call(t, "GET", "/api/tasks", token, "", 401)
		}
	})
	t.Run("07 create task", func(t *testing.T) {
		taskA = createTask(t, userA)
		taskB = createTask(t, userB)
		call(t, "POST", "/api/tasks", userA, `{"title":""}`, 400)
		call(t, "POST", "/api/tasks", userA, `{"title":"x","status":"Done"}`, 400)
		call(t, "POST", "/api/tasks", userA, `{"title":"x","created_by":1}`, 400)
	})
	t.Run("08 own tasks only", func(t *testing.T) {
		var res struct{ Data []model.Task }
		if err := json.Unmarshal([]byte(call(t, "GET", "/api/tasks", userA, "", 200)), &res); err != nil {
			t.Fatal(err)
		}
		if len(res.Data) != 1 {
			t.Fatalf("user A sees %d tasks, want 1", len(res.Data))
		}
		call(t, "GET", taskA, userA, "", 200)
		call(t, "PUT", taskA, userA, update, 200)
		call(t, "GET", "/api/tasks/999999", userA, "", 404)
		call(t, "GET", "/api/tasks/abc", userA, "", 400)
	})
	t.Run("optional filter and pagination", func(t *testing.T) {
		check := func(token, query string, items, total int) {
			t.Helper()
			var res struct {
				Data  []model.Task
				Total int
			}
			if err := json.Unmarshal([]byte(call(t, "GET", "/api/tasks"+query, token, "", 200)), &res); err != nil {
				t.Fatal(err)
			}
			if len(res.Data) != items || res.Total != total {
				t.Fatalf("%q: got %d of %d, want %d of %d", query, len(res.Data), res.Total, items, total)
			}
		}
		check(userA, "?status=Completed", 1, 1)
		check(userA, "?status=Pending", 0, 0) // user B's pending task stays hidden
		check(admin, "", 2, 2)
		check(admin, "?page=2&limit=1", 1, 2)
		check(admin, "?page=9", 0, 2)
		for _, bad := range []string{"?status=Done", "?page=0", "?limit=101", "?limit=abc"} {
			call(t, "GET", "/api/tasks"+bad, userA, "", 400)
		}
	})
	t.Run("09 another user's task", func(t *testing.T) {
		call(t, "GET", taskB, userA, "", 403)
		call(t, "PUT", taskB, userA, update, 403)
		call(t, "DELETE", taskB, userA, "", 403)
	})
	t.Run("10 admin-only operation as user", func(t *testing.T) {
		call(t, "GET", "/api/admin/users", userA, "", 403)
		call(t, "PUT", "/api/admin/users/2/role", userA, `{"role":"admin"}`, 403)
	})
	t.Run("11 admin manages another user's task", func(t *testing.T) {
		call(t, "GET", "/api/admin/users", admin, "", 200)
		call(t, "GET", taskB, admin, "", 200)
		call(t, "PUT", taskB, admin, update, 200)
		call(t, "DELETE", taskB, admin, "", 200)
		call(t, "GET", taskB, admin, "", 404)
	})
}
