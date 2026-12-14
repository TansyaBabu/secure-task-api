package httpapi

import (
	"encoding/json"
	"io"
	"log"
	"net/http"
	"net/url"
	"strconv"

	"github.com/gin-gonic/gin"

	"secure-task-api/internal/model"
	"secure-task-api/internal/service"
)

// decode reads one JSON object and rejects unknown fields such as "role" or "created_by".
func decode(c *gin.Context, dst any) bool {
	dec := json.NewDecoder(http.MaxBytesReader(c.Writer, c.Request.Body, 1<<20))
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil || dec.Decode(&struct{}{}) != io.EOF {
		writeError(c, http.StatusBadRequest, "BAD_REQUEST", "request body must be a single valid JSON object with only the documented fields")
		return false
	}
	return true
}

func pathID(c *gin.Context) (int64, bool) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		writeError(c, http.StatusBadRequest, "BAD_REQUEST", "id must be a positive number")
		return 0, false
	}
	return id, true
}

func (h *Handler) register(c *gin.Context) {
	var req struct {
		Name     string `json:"name"`
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if !decode(c, &req) {
		return
	}
	user, err := h.users.Register(c.Request.Context(), req.Name, req.Email, req.Password)
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"data": user})
}

func (h *Handler) login(c *gin.Context) {
	var req struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if !decode(c, &req) {
		return
	}
	user, err := h.users.Authenticate(c.Request.Context(), req.Email, req.Password)
	if err != nil {
		log.Printf("login failed from %s", c.ClientIP())
		fail(c, err)
		return
	}
	token, err := h.tokens.Issue(user.ID)
	if err != nil {
		fail(c, err)
		return
	}
	c.Header("Cache-Control", "no-store")
	c.JSON(http.StatusOK, gin.H{"data": gin.H{
		"token":      token,
		"token_type": "Bearer",
		"expires_in": int(h.tokens.TTL().Seconds()),
		"user":       user,
	}})
}

func (h *Handler) me(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"data": currentUser(c)})
}

func (h *Handler) createTask(c *gin.Context) {
	var in service.TaskInput
	if !decode(c, &in) {
		return
	}
	task, err := h.tasks.Create(c.Request.Context(), currentUser(c), in)
	if err != nil {
		fail(c, err)
		return
	}
	c.Header("Location", "/api/tasks/"+strconv.FormatInt(task.ID, 10))
	c.JSON(http.StatusCreated, gin.H{"data": task})
}

// listTasks accepts ?status=, ?page= and ?limit=. Without page or limit it returns all matches.
func (h *Handler) listTasks(c *gin.Context) {
	q := c.Request.URL.Query()
	f := model.TaskFilter{Status: q.Get("status")}
	if q.Has("page") || q.Has("limit") {
		f.Page, f.Limit = 1, 10
		var ok bool
		if f.Page, ok = queryNumber(q, "page", f.Page, 1_000_000); !ok {
			writeError(c, http.StatusBadRequest, "BAD_REQUEST", "page must be a number from 1 to 1000000")
			return
		}
		if f.Limit, ok = queryNumber(q, "limit", f.Limit, 100); !ok {
			writeError(c, http.StatusBadRequest, "BAD_REQUEST", "limit must be a number from 1 to 100")
			return
		}
	}
	tasks, total, err := h.tasks.List(c.Request.Context(), currentUser(c), f)
	if err != nil {
		fail(c, err)
		return
	}
	res := gin.H{"data": tasks, "total": total}
	if f.Limit > 0 {
		res["page"], res["limit"] = f.Page, f.Limit
	}
	c.JSON(http.StatusOK, res)
}

func queryNumber(q url.Values, key string, fallback, highest int) (int, bool) {
	if !q.Has(key) {
		return fallback, true
	}
	n, err := strconv.Atoi(q.Get(key))
	return n, err == nil && n >= 1 && n <= highest
}

func (h *Handler) getTask(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		return
	}
	task, err := h.tasks.Get(c.Request.Context(), currentUser(c), id)
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": task})
}

func (h *Handler) updateTask(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		return
	}
	var in service.TaskInput
	if !decode(c, &in) {
		return
	}
	task, err := h.tasks.Update(c.Request.Context(), currentUser(c), id, in)
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": task})
}

func (h *Handler) deleteTask(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		return
	}
	if err := h.tasks.Delete(c.Request.Context(), currentUser(c), id); err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "task deleted"})
}

func (h *Handler) listUsers(c *gin.Context) {
	users, err := h.users.List(c.Request.Context(), currentUser(c))
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": users})
}

func (h *Handler) changeRole(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		return
	}
	var req struct {
		Role string `json:"role"`
	}
	if !decode(c, &req) {
		return
	}
	user, err := h.users.ChangeRole(c.Request.Context(), currentUser(c), id, req.Role)
	if err != nil {
		fail(c, err)
		return
	}
	log.Printf("role changed: admin=%d user=%d role=%s", currentUser(c).ID, user.ID, user.Role)
	c.JSON(http.StatusOK, gin.H{"data": user})
}
