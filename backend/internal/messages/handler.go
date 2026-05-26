package messages

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"

	"github.com/gabex47/OpalChat/backend/internal/auth"
	"github.com/gabex47/OpalChat/backend/internal/users"
)

type Handler struct {
	repo       *Repository
	userRepo   *users.Repository
	mediaStore *LocalMediaStore
}

func NewHandler(repo *Repository, userRepo *users.Repository, mediaStore *LocalMediaStore) *Handler {
	return &Handler{
		repo:       repo,
		userRepo:   userRepo,
		mediaStore: mediaStore,
	}
}

func (h *Handler) ListConversations(c *gin.Context) {
	conversations, err := h.repo.ListConversations(c.Request.Context(), auth.UserID(c))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "could not load conversations"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"conversations": conversations})
}

func (h *Handler) OpenDM(c *gin.Context) {
	var request struct {
		Username string `json:"username"`
	}
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid DM payload"})
		return
	}

	otherUser, err := h.userRepo.FindByUsername(c.Request.Context(), request.Username)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
			return
		}
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid username"})
		return
	}
	if otherUser.ID == auth.UserID(c) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "you cannot open a DM with yourself"})
		return
	}

	conversation, err := h.repo.GetOrCreateDM(c.Request.Context(), auth.UserID(c), otherUser.ID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "could not open DM"})
		return
	}

	c.JSON(http.StatusOK, conversation)
}

func (h *Handler) ListMessages(c *gin.Context) {
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "50"))
	messages, err := h.repo.ListMessages(c.Request.Context(), auth.UserID(c), c.Param("id"), limit)
	if err != nil {
		status := http.StatusBadRequest
		if errors.Is(err, ErrForbidden) {
			status = http.StatusForbidden
		}
		c.JSON(status, gin.H{"error": "could not load messages"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"messages": messages})
}

func (h *Handler) CreateMessage(c *gin.Context) {
	var request struct {
		Content string `json:"content"`
		Type    string `json:"type"`
	}
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid message payload"})
		return
	}

	message, err := h.repo.CreateMessage(c.Request.Context(), auth.UserID(c), c.Param("id"), request.Content, request.Type)
	if err != nil {
		status := http.StatusBadRequest
		if errors.Is(err, ErrForbidden) {
			status = http.StatusForbidden
		}
		c.JSON(status, gin.H{"error": "could not send message"})
		return
	}

	c.JSON(http.StatusCreated, message)
}

func (h *Handler) MarkRead(c *gin.Context) {
	var request struct {
		MessageID string `json:"message_id"`
	}
	_ = c.ShouldBindJSON(&request)

	if err := h.repo.MarkRead(c.Request.Context(), auth.UserID(c), c.Param("id"), strings.TrimSpace(request.MessageID)); err != nil {
		status := http.StatusBadRequest
		if errors.Is(err, ErrForbidden) {
			status = http.StatusForbidden
		}
		c.JSON(status, gin.H{"error": "could not mark read"})
		return
	}

	c.Status(http.StatusNoContent)
}

func (h *Handler) UploadMedia(c *gin.Context) {
	result, err := h.mediaStore.SaveImage(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, result)
}
