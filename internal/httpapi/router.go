// Package httpapi turns HTTP requests into service calls.
package httpapi

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"secure-task-api/internal/auth"
	"secure-task-api/internal/model"
	"secure-task-api/internal/service"
)

type Handler struct {
	users  *service.Users
	tasks  *service.Tasks
	tokens *auth.TokenManager
}

func NewRouter(users *service.Users, tasks *service.Tasks, tokens *auth.TokenManager) *gin.Engine {
	h := &Handler{users: users, tasks: tasks, tokens: tokens}
	r := gin.New()
	r.Use(gin.Logger(), gin.Recovery()) // the logger does not record headers or bodies

	r.NoRoute(func(c *gin.Context) {
		writeError(c, http.StatusNotFound, "NOT_FOUND", "endpoint not found")
	})

	api := r.Group("/api")
	api.POST("/auth/register", h.register)
	api.POST("/auth/login", h.login)

	protected := api.Group("", h.authenticate)
	protected.GET("/auth/me", h.me)
	protected.POST("/tasks", h.createTask)
	protected.GET("/tasks", h.listTasks)
	protected.GET("/tasks/:id", h.getTask)
	protected.PUT("/tasks/:id", h.updateTask)
	protected.DELETE("/tasks/:id", h.deleteTask)

	admin := protected.Group("/admin", requireRole(model.RoleAdmin))
	admin.GET("/users", h.listUsers)
	admin.PUT("/users/:id/role", h.changeRole)

	return r
}
