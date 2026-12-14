package httpapi

import (
	"errors"
	"log"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"secure-task-api/internal/model"
)

const userKey = "currentUser"

// authenticate validates the bearer token and loads the user from the database,
// so a deleted user or a changed role takes effect on the next request.
func (h *Handler) authenticate(c *gin.Context) {
	scheme, token, found := strings.Cut(c.GetHeader("Authorization"), " ")
	if !found || !strings.EqualFold(scheme, "Bearer") || token == "" {
		unauthorized(c, "authentication token is required")
		return
	}
	id, err := h.tokens.Parse(token)
	if err != nil {
		unauthorized(c, "invalid or expired token")
		return
	}
	user, err := h.users.ByID(c.Request.Context(), id)
	if errors.Is(err, model.ErrNotFound) {
		unauthorized(c, "invalid or expired token")
		return
	}
	if err != nil {
		fail(c, err)
		return
	}
	c.Set(userKey, user)
	c.Next()
}

func requireRole(role string) gin.HandlerFunc {
	return func(c *gin.Context) {
		if currentUser(c).Role != role {
			fail(c, model.ErrForbidden)
			return
		}
		c.Next()
	}
}

func currentUser(c *gin.Context) model.User {
	v, _ := c.Get(userKey)
	user, _ := v.(model.User)
	return user
}

func unauthorized(c *gin.Context, message string) {
	c.Header("WWW-Authenticate", "Bearer")
	writeError(c, http.StatusUnauthorized, "UNAUTHORIZED", message)
}

func writeError(c *gin.Context, status int, code, message string) {
	c.AbortWithStatusJSON(status, gin.H{"error": gin.H{"code": code, "message": message}})
}

// fail maps an error to a status code. Unexpected errors are logged, not returned.
func fail(c *gin.Context, err error) {
	var invalid model.ValidationError
	switch {
	case errors.As(err, &invalid):
		writeError(c, http.StatusBadRequest, "BAD_REQUEST", invalid.Message)
	case errors.Is(err, model.ErrInvalidCredentials):
		writeError(c, http.StatusUnauthorized, "INVALID_CREDENTIALS", err.Error())
	case errors.Is(err, model.ErrForbidden):
		log.Printf("forbidden: user=%d %s %s", currentUser(c).ID, c.Request.Method, c.Request.URL.Path)
		writeError(c, http.StatusForbidden, "FORBIDDEN", err.Error())
	case errors.Is(err, model.ErrNotFound):
		writeError(c, http.StatusNotFound, "NOT_FOUND", err.Error())
	case errors.Is(err, model.ErrEmailTaken):
		writeError(c, http.StatusConflict, "EMAIL_TAKEN", err.Error())
	default:
		log.Printf("internal error: %v", err)
		writeError(c, http.StatusInternalServerError, "INTERNAL_ERROR", "something went wrong")
	}
}
