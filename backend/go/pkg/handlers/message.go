package handlers

import (
	"net/http"
	"time"

	"speakup/pkg/middlewares"
	"speakup/pkg/models"
	"speakup/pkg/repositories"
	"speakup/pkg/utils"

	"go.mongodb.org/mongo-driver/bson"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type MessageHandler struct {
	Repo     repositories.MessageRepository
	ChatRepo repositories.ChatRepository
}

func NewMessageHandler(repo repositories.MessageRepository, chatRepo repositories.ChatRepository) *MessageHandler {
	return &MessageHandler{
		Repo:     repo,
		ChatRepo: chatRepo,
	}
}

func (h *MessageHandler) verifyChatOwnership(c *gin.Context, chatID, userID string) (int, string) {
	if h.ChatRepo == nil {
		return http.StatusInternalServerError, "Chat repository not configured"
	}
	chat, err := h.ChatRepo.FindByID(c, chatID)
	if err != nil {
		return http.StatusNotFound, "Chat not found"
	}
	if chat.UserID != userID {
		return http.StatusForbidden, "Forbidden"
	}
	return 0, ""
}

// CreateMessage creates a new message
// @Summary Create a new message
// @Description Create a new message with the provided information
// @Tags Message
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param Authorization header string true "Bearer token"
// @Param message body models.Message true "Message object containing chat_id, content, sender, and type"
// @Success 201 {object} models.Message
// @Failure 400 "Campo obrigatório faltando"
// @Failure 401 "Não autorizado"
// @Failure 403 "Acesso negado"
// @Failure 500 "Erro ao criar mensagem"
// @Router /message [post]
func (h *MessageHandler) CreateMessage(c *gin.Context) {
	var message models.Message
	if err := c.ShouldBindJSON(&message); err != nil {
		utils.RespondWithError(c, http.StatusBadRequest, err.Error())
		return
	}

	userID := middlewares.GetUserIDFromContext(c)
	if userID == "" {
		utils.RespondWithError(c, http.StatusUnauthorized, "Unauthorized")
		return
	}

	if status, msg := h.verifyChatOwnership(c, message.ChatID, userID); status != 0 {
		utils.RespondWithError(c, status, msg)
		return
	}

	message.ID = uuid.New().String()
	message.CreatedAt = time.Now().UTC().Format(time.RFC3339Nano)
	message.Normalize()

	if err := h.Repo.Create(c, message); err != nil {
		utils.RespondWithError(c, http.StatusInternalServerError, "Failed to create message")
		return
	}

	utils.RespondWithJSON(c, http.StatusCreated, message)
}

// GetMessageById gets a message by ID
// @Summary Get a message by ID
// @Description Retrieve a message using its ID
// @Tags Message
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param Authorization header string true "Bearer token"
// @Param id path string true "Message ID"
// @Success 200 {object} models.Message
// @Failure 401 "Não autorizado"
// @Failure 403 "Acesso negado"
// @Failure 404 "Mensagem não encontrada"
// @Router /message/{id} [get]
func (h *MessageHandler) GetMessageById(c *gin.Context) {
	userID := middlewares.GetUserIDFromContext(c)
	if userID == "" {
		utils.RespondWithError(c, http.StatusUnauthorized, "Unauthorized")
		return
	}

	id := c.Param("id")
	message, err := h.Repo.FindByID(c, id)
	if err != nil {
		utils.RespondWithError(c, http.StatusNotFound, "Message not found")
		return
	}

	if status, msg := h.verifyChatOwnership(c, message.ChatID, userID); status != 0 {
		utils.RespondWithError(c, status, msg)
		return
	}

	utils.RespondWithJSON(c, http.StatusOK, message)
}

// GetMessages gets all messages belonging to the authenticated user's chats
// @Summary Get user's messages
// @Description Retrieve a list of all messages belonging to the authenticated user
// @Tags Message
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param Authorization header string true "Bearer token"
// @Success 200 {array} models.Message
// @Failure 401 "Não autorizado"
// @Failure 500 "Erro ao buscar mensagens"
// @Router /message [get]
func (h *MessageHandler) GetMessages(c *gin.Context) {
	userID := middlewares.GetUserIDFromContext(c)
	if userID == "" {
		utils.RespondWithError(c, http.StatusUnauthorized, "Unauthorized")
		return
	}

	if h.ChatRepo == nil {
		utils.RespondWithError(c, http.StatusInternalServerError, "Chat repository not configured")
		return
	}

	chats, err := h.ChatRepo.FindAllByUserID(c, userID)
	if err != nil {
		utils.RespondWithError(c, http.StatusInternalServerError, "Failed to get user chats")
		return
	}

	chatIDs := make([]string, 0, len(chats))
	for _, chat := range chats {
		chatIDs = append(chatIDs, chat.ID)
	}

	messages, err := h.Repo.FindByChatIDs(c, chatIDs)
	if err != nil {
		utils.RespondWithError(c, http.StatusInternalServerError, "Failed to get messages")
		return
	}

	utils.RespondWithJSON(c, http.StatusOK, messages)
}

// UpdateMessage updates a message by ID
// @Summary Update a message
// @Description Update an existing message with new information
// @Tags Message
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param Authorization header string true "Bearer token"
// @Param id path string true "Message ID"
// @Param message body models.Message true "Message object containing content and type"
// @Success 200 "Mensagem atualizada com sucesso"
// @Failure 400 "Campo obrigatório faltando"
// @Failure 401 "Não autorizado"
// @Failure 403 "Acesso negado"
// @Failure 404 "Mensagem não encontrada"
// @Failure 500 "Erro ao atualizar mensagem"
// @Router /message/{id} [put]
func (h *MessageHandler) UpdateMessage(c *gin.Context) {
	userID := middlewares.GetUserIDFromContext(c)
	if userID == "" {
		utils.RespondWithError(c, http.StatusUnauthorized, "Unauthorized")
		return
	}

	id := c.Param("id")
	existing, err := h.Repo.FindByID(c, id)
	if err != nil {
		utils.RespondWithError(c, http.StatusNotFound, "Message not found")
		return
	}

	if status, msg := h.verifyChatOwnership(c, existing.ChatID, userID); status != 0 {
		utils.RespondWithError(c, status, msg)
		return
	}

	var message models.Message
	if err := c.ShouldBindJSON(&message); err != nil {
		utils.RespondWithError(c, http.StatusBadRequest, err.Error())
		return
	}

	updateDoc := bson.M{}
	if message.Content != "" {
		updateDoc["content"] = message.Content
	}
	if message.CorrectedContent != "" {
		updateDoc["corrected_content"] = message.CorrectedContent
	}
	if message.Explanation != "" {
		updateDoc["explanation"] = message.Explanation
	}
	if message.Translation != "" {
		updateDoc["translation"] = message.Translation
	}
	if message.Type != "" {
		updateDoc["type"] = message.Type
	}

	if err := h.Repo.Update(c, id, updateDoc); err != nil {
		utils.RespondWithError(c, http.StatusInternalServerError, "Failed to update message")
		return
	}

	utils.RespondWithJSON(c, http.StatusOK, gin.H{"message": "Message updated successfully"})
}

// DeleteMessage deletes a message by ID
// @Summary Delete a message
// @Description Remove an existing message from the system
// @Tags Message
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param Authorization header string true "Bearer token"
// @Param id path string true "Message ID"
// @Success 200 "Mensagem deletada com sucesso"
// @Failure 401 "Não autorizado"
// @Failure 403 "Acesso negado"
// @Failure 404 "Mensagem não encontrada"
// @Failure 500 "Erro ao deletar mensagem"
// @Router /message/{id} [delete]
func (h *MessageHandler) DeleteMessage(c *gin.Context) {
	userID := middlewares.GetUserIDFromContext(c)
	if userID == "" {
		utils.RespondWithError(c, http.StatusUnauthorized, "Unauthorized")
		return
	}

	id := c.Param("id")
	existing, err := h.Repo.FindByID(c, id)
	if err != nil {
		utils.RespondWithError(c, http.StatusNotFound, "Message not found")
		return
	}

	if status, msg := h.verifyChatOwnership(c, existing.ChatID, userID); status != 0 {
		utils.RespondWithError(c, status, msg)
		return
	}

	if err := h.Repo.Delete(c, id); err != nil {
		utils.RespondWithError(c, http.StatusInternalServerError, "Failed to delete message")
		return
	}

	utils.RespondWithJSON(c, http.StatusOK, gin.H{"message": "Message deleted successfully"})
}

// GetMessagesByChatId gets all messages from a specific chat
// @Summary Get messages by chat ID
// @Description Retrieve all messages belonging to a specific chat
// @Tags Message
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param Authorization header string true "Bearer token"
// @Param id path string true "Chat ID"
// @Success 200 {array} models.Message
// @Failure 401 "Não autorizado"
// @Failure 403 "Acesso negado"
// @Failure 404 "Chat não encontrado"
// @Failure 500 "Erro ao buscar mensagens"
// @Router /message/chat/{id} [get]
func (h *MessageHandler) GetMessagesByChatId(c *gin.Context) {
	userID := middlewares.GetUserIDFromContext(c)
	if userID == "" {
		utils.RespondWithError(c, http.StatusUnauthorized, "Unauthorized")
		return
	}

	chatId := c.Param("id")
	if status, msg := h.verifyChatOwnership(c, chatId, userID); status != 0 {
		utils.RespondWithError(c, status, msg)
		return
	}

	messages, err := h.Repo.FindAllByChatID(c, chatId)
	if err != nil {
		utils.RespondWithError(c, http.StatusInternalServerError, "Failed to get messages")
		return
	}

	utils.RespondWithJSON(c, http.StatusOK, messages)
}
