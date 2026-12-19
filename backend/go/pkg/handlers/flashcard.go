package handlers

import (
	"math"
	"net/http"
	"strings"
	"time"

	"speakup/pkg/adapters/ai"
	"speakup/pkg/middlewares"
	"speakup/pkg/models"
	"speakup/pkg/repositories"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson"
)

type FlashcardHandler struct {
	Repo repositories.FlashcardRepository
}

func NewFlashcardHandler(repo repositories.FlashcardRepository) *FlashcardHandler {
	return &FlashcardHandler{Repo: repo}
}

func (h *FlashcardHandler) CreateFlashcard(c *gin.Context) {
	userID := middlewares.GetUserIDFromContext(c)
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	var req struct {
		Front           string `json:"front" binding:"required"`
		Back            string `json:"back" binding:"required"`
		ContextSentence string `json:"context_sentence"`
		Explanation     string `json:"explanation"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	front := strings.TrimSpace(req.Front)
	back := ai.FormatSingleWordTranslation(req.Back)
	if front == "" || back == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Palavra e tradução são obrigatórias"})
		return
	}

	// Check if a flashcard for this word already exists for the user
	if existing, err := h.Repo.FindByUserAndFront(c.Request.Context(), userID, front); err == nil && existing.ID != "" {
		c.JSON(http.StatusConflict, gin.H{"error": "Já existe um flashcard cadastrado para a palavra '" + front + "'."})
		return
	}

	fc := models.Flashcard{
		UserID:          userID,
		Front:           front,
		Back:            back,
		ContextSentence: strings.TrimSpace(req.ContextSentence),
		Explanation:     strings.TrimSpace(req.Explanation),
	}

	created, err := h.Repo.Create(c.Request.Context(), fc)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao criar flashcard: " + err.Error()})
		return
	}

	c.JSON(http.StatusCreated, created)
}

func (h *FlashcardHandler) GetFlashcards(c *gin.Context) {
	userID := middlewares.GetUserIDFromContext(c)
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	dueOnly := c.Query("due") == "true"

	cards, err := h.Repo.FindByUser(c.Request.Context(), userID, dueOnly)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao buscar flashcards: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, cards)
}

func (h *FlashcardHandler) ReviewFlashcard(c *gin.Context) {
	userID := middlewares.GetUserIDFromContext(c)
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID é obrigatório"})
		return
	}

	var req struct {
		Rating int `json:"rating" binding:"required,min=1,max=4"` // 1: Again, 2: Hard, 3: Good, 4: Easy
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Avaliação inválida (use 1 a 4): " + err.Error()})
		return
	}

	fc, err := h.Repo.FindByID(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Flashcard não encontrado"})
		return
	}
	if fc.UserID != userID {
		c.JSON(http.StatusForbidden, gin.H{"error": "Acesso negado"})
		return
	}

	// Algorithm SM-2 (SuperMemo-2)
	// Map rating 1..4 to score q 1..5: 1 -> 1.0, 2 -> 3.0, 3 -> 4.0, 4 -> 5.0
	var q float64
	switch req.Rating {
	case 1:
		q = 1.0 // Again / Errei
	case 2:
		q = 3.0 // Hard / Difícil
	case 3:
		q = 4.0 // Good / Bom
	case 4:
		q = 5.0 // Easy / Fácil
	default:
		q = 4.0
	}

	easeFactor := fc.EaseFactor
	if easeFactor < 1.3 {
		easeFactor = 2.5
	}
	repetitions := fc.Repetitions
	interval := fc.Interval

	var newInterval int
	var newRepetitions int

	if q >= 3.0 {
		if repetitions == 0 {
			newInterval = 1
		} else if repetitions == 1 {
			newInterval = 6
		} else {
			newInterval = int(math.Round(float64(interval) * easeFactor))
		}
		newRepetitions = repetitions + 1
	} else {
		newRepetitions = 0
		newInterval = 1
	}

	newEaseFactor := easeFactor + (0.1 - (5.0-q)*(0.08+(5.0-q)*0.02))
	if newEaseFactor < 1.3 {
		newEaseFactor = 1.3
	}

	now := time.Now()
	nextReview := now.AddDate(0, 0, newInterval)

	updateDoc := bson.M{
		"ease_factor":      newEaseFactor,
		"interval":         newInterval,
		"repetitions":      newRepetitions,
		"next_review":      nextReview,
		"last_reviewed_at": now,
	}

	if err := h.Repo.Update(c.Request.Context(), id, updateDoc); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao atualizar revisão: " + err.Error()})
		return
	}

	fc.EaseFactor = newEaseFactor
	fc.Interval = newInterval
	fc.Repetitions = newRepetitions
	fc.NextReview = nextReview
	fc.LastReviewedAt = &now

	c.JSON(http.StatusOK, fc)
}

func (h *FlashcardHandler) DeleteFlashcard(c *gin.Context) {
	userID := middlewares.GetUserIDFromContext(c)
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID é obrigatório"})
		return
	}

	fc, err := h.Repo.FindByID(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Flashcard não encontrado"})
		return
	}
	if fc.UserID != userID {
		c.JSON(http.StatusForbidden, gin.H{"error": "Acesso negado"})
		return
	}

	if err := h.Repo.Delete(c.Request.Context(), id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao deletar flashcard: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Flashcard removido com sucesso"})
}
