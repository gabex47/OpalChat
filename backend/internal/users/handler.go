package users

import (
	"errors"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
)

type Handler struct {
	repo *Repository
}

func NewHandler(repo *Repository) *Handler {
	return &Handler{repo: repo}
}

func (h *Handler) Me(c *gin.Context) {
	user, err := h.repo.FindByID(c.Request.Context(), currentUserID(c))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
		return
	}

	c.JSON(http.StatusOK, user)
}

func (h *Handler) UpdateMe(c *gin.Context) {
	var request struct {
		DisplayName *string `json:"display_name"`
		Bio         *string `json:"bio"`
		AvatarURL   *string `json:"avatar_url"`
	}

	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid profile payload"})
		return
	}

	if request.DisplayName != nil {
		value := strings.TrimSpace(*request.DisplayName)
		request.DisplayName = &value
	}
	if request.Bio != nil {
		value := strings.TrimSpace(*request.Bio)
		request.Bio = &value
	}
	if request.AvatarURL != nil {
		value := strings.TrimSpace(*request.AvatarURL)
		request.AvatarURL = &value
	}

	user, err := h.repo.UpdateProfile(c.Request.Context(), currentUserID(c), ProfileUpdate{
		DisplayName: request.DisplayName,
		Bio:         request.Bio,
		AvatarURL:   request.AvatarURL,
	})
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "could not update profile"})
		return
	}

	c.JSON(http.StatusOK, user)
}

func (h *Handler) CheckUsername(c *gin.Context) {
	available, username, err := h.repo.UsernameAvailable(c.Request.Context(), c.Query("username"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"username":  username,
		"available": available,
	})
}

func (h *Handler) Search(c *gin.Context) {
	results, err := h.repo.Search(c.Request.Context(), c.Query("q"), currentUserID(c))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "could not search users"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"users": results})
}

func (h *Handler) GetByUsername(c *gin.Context) {
	user, err := h.repo.FindByUsername(c.Request.Context(), c.Param("username"))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
			return
		}
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid username"})
		return
	}

	c.JSON(http.StatusOK, user)
}

func currentUserID(c *gin.Context) string {
	value, _ := c.Get("opalchat.user_id")
	userID, _ := value.(string)
	return userID
}
