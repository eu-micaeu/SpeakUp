package handlers

import (
	"crypto/rand"
	"fmt"
	"math/big"
	"net/http"
	"strings"
	"time"

	"speakup/pkg/middlewares"
	"speakup/pkg/models"
	"speakup/pkg/repositories"
	"speakup/pkg/utils"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"golang.org/x/crypto/bcrypt"
)

const maxPasswordResetAttempts = 5

type UserHandler struct {
	Repo          repositories.UserRepository
	ChatRepo      repositories.ChatRepository
	MessageRepo   repositories.MessageRepository
	FlashcardRepo repositories.FlashcardRepository
}

func NewUserHandler(
	repo repositories.UserRepository,
	chatRepo repositories.ChatRepository,
	messageRepo repositories.MessageRepository,
	flashcardRepo repositories.FlashcardRepository,
) *UserHandler {
	return &UserHandler{
		Repo:          repo,
		ChatRepo:      chatRepo,
		MessageRepo:   messageRepo,
		FlashcardRepo: flashcardRepo,
	}
}

// Login handles the login of a user
// Login godoc
// @Summary      Login de usuário
// @Description  Autentica um usuário e retorna um token JWT
// @Tags         Autenticação
// @Accept       json
// @Produce      json
// @Param         credentials body object{email=string,password=string} true "Credenciais de login"
// @Example      {object} credentials {"email":"user@example.com","password":"123456"}
// @Success      200         {object}  object{token=string}
// @Router       /user/login [post]
func (h *UserHandler) Login(c *gin.Context) {
	var req struct {
		Email    string `json:"email" binding:"required"`
		Password string `json:"password" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.RespondWithError(c, http.StatusBadRequest, "Email e senha são obrigatórios")
		return
	}

	email := strings.TrimSpace(req.Email)
	result, err := h.Repo.FindByEmail(c, email)
	if err != nil {
		utils.RespondWithError(c, http.StatusUnauthorized, "Invalid email or password")
		return
	}

	err = bcrypt.CompareHashAndPassword([]byte(result.Password), []byte(req.Password))
	if err != nil {
		utils.RespondWithError(c, http.StatusUnauthorized, "Invalid email or password")
		return
	}

	token, err := middlewares.GenerateJWT(result.ID, result.Name, result.Email, result.Language, result.Level)
	if err != nil {
		utils.RespondWithError(c, http.StatusInternalServerError, "Failed to generate token")
		return
	}

	c.Set("authToken", token)
	utils.RespondWithJSON(c, http.StatusOK, gin.H{"message": "Login successful", "token": token})
}

// CreateUser handles the creation of a new user
// CreateUser godoc
// @Summary      Create a new user
// @Description  Create a new user with the provided details
// @Tags         User
// @Accept       json
// @Produce      json
// @Param        user body models.User true "User details"
// @Success      200  {object}  object{message=string}
// @Failure      400  {object}  object{error=string}
// @Failure      500  {object}  object{error=string}
// @Router       /user [post]
func (h *UserHandler) CreateUser(c *gin.Context) {
	var req struct {
		Name     string `json:"name" binding:"required"`
		Email    string `json:"email" binding:"required,email"`
		Password string `json:"password" binding:"required,min=6"`
		Language string `json:"language"`
		Level    string `json:"level"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.RespondWithError(c, http.StatusBadRequest, err.Error())
		return
	}

	email := strings.TrimSpace(req.Email)

	// Check if a user with the same email already exists
	_, err := h.Repo.FindByEmail(c, email)
	if err == nil {
		utils.RespondWithError(c, http.StatusConflict, "User with this email already exists")
		return
	}
	if err != mongo.ErrNoDocuments {
		utils.RespondWithError(c, http.StatusInternalServerError, "Database error")
		return
	}

	// Hash the user's password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		utils.RespondWithError(c, http.StatusInternalServerError, "Failed to hash password")
		return
	}

	user := models.User{
		ID:       uuid.New().String(),
		Name:     strings.TrimSpace(req.Name),
		Email:    email,
		Password: string(hashedPassword),
		Language: strings.TrimSpace(req.Language),
		Level:    strings.TrimSpace(req.Level),
	}

	// Insert the user into the database
	err = h.Repo.Create(c, user)
	if err != nil {
		utils.RespondWithError(c, http.StatusInternalServerError, "Failed to create user")
		return
	}

	utils.RespondWithJSON(c, http.StatusOK, gin.H{"message": "User created successfully"})
}

// GetUsers handles the retrieval of a user
// GetUsers godoc
// @Summary      Get a user by ID
// @Description  Retrieve a user's details by their ID
// @Tags         User
// @Produce      json
// @Param        id path string true "User ID"
// @Success      200  {object}  models.User
// @Failure      403  {object}  object{error=string}
// @Failure      500  {object}  object{error=string}
// @Router       /user/{id} [get]
func (h *UserHandler) GetUsers(c *gin.Context) {
	authUserID := middlewares.GetUserIDFromContext(c)
	id := c.Param("id")
	if authUserID == "" || authUserID != id {
		utils.RespondWithError(c, http.StatusForbidden, "Forbidden")
		return
	}

	user, err := h.Repo.FindByID(c, id)
	if err != nil {
		utils.RespondWithError(c, http.StatusNotFound, "User not found")
		return
	}
	utils.RespondWithJSON(c, http.StatusOK, gin.H{"user": user})
}

// UpdateUser handles the update of a user
// UpdateUser godoc
// @Summary      Update a user
// @Description  Update a user's details by their ID
// @Tags         User
// @Accept       json
// @Produce      json
// @Param        id path string true "User ID"
// @Param        user body models.User true "User details"
// @Success      200  {object}  object{message=string}
// @Failure      400  {object}  object{error=string}
// @Failure      403  {object}  object{error=string}
// @Failure      500  {object}  object{error=string}
// @Router       /user/{id} [put]
func (h *UserHandler) UpdateUser(c *gin.Context) {
	authUserID := middlewares.GetUserIDFromContext(c)
	id := c.Param("id")
	if authUserID == "" || authUserID != id {
		utils.RespondWithError(c, http.StatusForbidden, "Forbidden")
		return
	}

	var req struct {
		Name     string `json:"name"`
		Email    string `json:"email"`
		Language string `json:"language"`
		Level    string `json:"level"`
		Password string `json:"password"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.RespondWithError(c, http.StatusBadRequest, err.Error())
		return
	}

	// Preparar o documento de atualização apenas com campos fornecidos
	updateDoc := bson.M{}

	if name := strings.TrimSpace(req.Name); name != "" {
		updateDoc["name"] = name
	}
	if email := strings.TrimSpace(req.Email); email != "" {
		if existing, err := h.Repo.FindByEmail(c, email); err == nil && existing.ID != id {
			utils.RespondWithError(c, http.StatusConflict, "Email already in use")
			return
		}
		updateDoc["email"] = email
	}
	if language := strings.TrimSpace(req.Language); language != "" {
		updateDoc["language"] = language
	}
	if level := strings.TrimSpace(req.Level); level != "" {
		updateDoc["level"] = level
	}
	if req.Password != "" {
		if len(req.Password) < 6 {
			utils.RespondWithError(c, http.StatusBadRequest, "A senha deve ter pelo menos 6 caracteres")
			return
		}
		hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
		if err != nil {
			utils.RespondWithError(c, http.StatusInternalServerError, "Failed to hash password")
			return
		}
		updateDoc["password"] = string(hashedPassword)
	}

	// Se não houver campos para atualizar, retorna sucesso
	if len(updateDoc) == 0 {
		utils.RespondWithJSON(c, http.StatusOK, gin.H{"message": "No fields to update"})
		return
	}

	err := h.Repo.Update(c, id, updateDoc)
	if err != nil {
		utils.RespondWithError(c, http.StatusInternalServerError, "Failed to update user")
		return
	}

	updatedUser, err := h.Repo.FindByID(c, id)
	if err != nil {
		utils.RespondWithError(c, http.StatusInternalServerError, "Failed to retrieve updated user info")
		return
	}

	token, err := middlewares.GenerateJWT(updatedUser.ID, updatedUser.Name, updatedUser.Email, updatedUser.Language, updatedUser.Level)
	if err != nil {
		utils.RespondWithError(c, http.StatusInternalServerError, "Failed to generate new session token")
		return
	}

	utils.RespondWithJSON(c, http.StatusOK, gin.H{
		"message": "User updated successfully",
		"token":   token,
		"user":    updatedUser,
	})
}

// DeleteUser handles the deletion of a user
// DeleteUser godoc
// @Summary      Delete a user
// @Description  Delete a user by their ID
// @Tags         User
// @Produce      json
// @Param        id path string true "User ID"
// @Success      200  {object}  object{message=string}
// @Failure      403  {object}  object{error=string}
// @Failure      500  {object}  object{error=string}
// @Router       /user/{id} [delete]
func (h *UserHandler) DeleteUser(c *gin.Context) {
	authUserID := middlewares.GetUserIDFromContext(c)
	id := c.Param("id")
	if authUserID == "" || authUserID != id {
		utils.RespondWithError(c, http.StatusForbidden, "Forbidden")
		return
	}

	if h.ChatRepo != nil {
		if chats, err := h.ChatRepo.FindAllByUserID(c, id); err == nil {
			for _, chat := range chats {
				if h.MessageRepo != nil {
					_ = h.MessageRepo.DeleteByChatID(c, chat.ID)
				}
				_ = h.ChatRepo.Delete(c, chat.ID)
			}
		}
	}
	if h.FlashcardRepo != nil {
		_ = h.FlashcardRepo.DeleteByUserID(c, id)
	}

	err := h.Repo.Delete(c, id)
	if err != nil {
		utils.RespondWithError(c, http.StatusInternalServerError, "Failed to delete user")
		return
	}
	utils.RespondWithJSON(c, http.StatusOK, gin.H{"message": "User deleted successfully"})
}

func generateSixDigitCode() (string, error) {
	n, err := rand.Int(rand.Reader, big.NewInt(900000))
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%06d", n.Int64()+100000), nil
}

// ForgotPassword generates a 6-digit recovery code, saves its hash + expiration, and sends it via email
func (h *UserHandler) ForgotPassword(c *gin.Context) {
	var req struct {
		Email string `json:"email" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.RespondWithError(c, http.StatusBadRequest, "Informe um email válido.")
		return
	}

	email := strings.TrimSpace(req.Email)
	user, err := h.Repo.FindByEmail(c, email)
	if err != nil {
		// Return generic success message to avoid leaking registered emails
		utils.RespondWithJSON(c, http.StatusOK, gin.H{
			"message": "Se o email estiver cadastrado, enviamos um código de 6 dígitos para ele.",
		})
		return
	}

	code, err := generateSixDigitCode()
	if err != nil {
		utils.RespondWithError(c, http.StatusInternalServerError, "Erro ao gerar código de recuperação.")
		return
	}

	codeHash, err := bcrypt.GenerateFromPassword([]byte(code), bcrypt.DefaultCost)
	if err != nil {
		utils.RespondWithError(c, http.StatusInternalServerError, "Erro ao processar código de recuperação.")
		return
	}

	expiresAt := time.Now().UTC().Add(15 * time.Minute)
	updateDoc := bson.M{
		"reset_code_hash":  string(codeHash),
		"reset_expires_at": expiresAt,
		"reset_attempts":   0,
	}

	if err := h.Repo.Update(c, user.ID, updateDoc); err != nil {
		utils.RespondWithError(c, http.StatusInternalServerError, "Erro ao salvar código de recuperação.")
		return
	}

	if err := utils.SendPasswordResetEmail(user.Email, user.Name, code); err != nil {
		utils.RespondWithError(c, http.StatusInternalServerError, "Falha ao enviar o email de recuperação. Verifique as configurações de SMTP.")
		return
	}

	utils.RespondWithJSON(c, http.StatusOK, gin.H{
		"message": "Se o email estiver cadastrado, enviamos um código de 6 dígitos para ele.",
	})
}

// ResetPassword validates the 6-digit code and updates the user's password
func (h *UserHandler) ResetPassword(c *gin.Context) {
	var req struct {
		Email       string `json:"email" binding:"required"`
		Code        string `json:"code" binding:"required"`
		NewPassword string `json:"new_password" binding:"required,min=6"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.RespondWithError(c, http.StatusBadRequest, "Preencha email, código e nova senha (mínimo 6 caracteres).")
		return
	}

	email := strings.TrimSpace(req.Email)
	code := strings.TrimSpace(req.Code)
	user, err := h.Repo.FindByEmail(c, email)
	if err != nil || user.ResetCodeHash == "" {
		utils.RespondWithError(c, http.StatusBadRequest, "Código inválido ou expirado.")
		return
	}

	if user.ResetAttempts >= maxPasswordResetAttempts {
		_ = h.Repo.Update(c, user.ID, bson.M{
			"reset_code_hash":  "",
			"reset_expires_at": time.Time{},
			"reset_attempts":   0,
		})
		utils.RespondWithError(c, http.StatusTooManyRequests, "Muitas tentativas incorretas. Solicite um novo código.")
		return
	}

	if time.Now().UTC().After(user.ResetExpiresAt) {
		_ = h.Repo.Update(c, user.ID, bson.M{
			"reset_code_hash":  "",
			"reset_expires_at": time.Time{},
			"reset_attempts":   0,
		})
		utils.RespondWithError(c, http.StatusBadRequest, "O código de recuperação expirou. Solicite um novo código.")
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.ResetCodeHash), []byte(code)); err != nil {
		nextAttempts := user.ResetAttempts + 1
		if nextAttempts >= maxPasswordResetAttempts {
			_ = h.Repo.Update(c, user.ID, bson.M{
				"reset_code_hash":  "",
				"reset_expires_at": time.Time{},
				"reset_attempts":   0,
			})
			utils.RespondWithError(c, http.StatusTooManyRequests, "Muitas tentativas incorretas. Solicite um novo código.")
			return
		}
		_ = h.Repo.Update(c, user.ID, bson.M{
			"reset_attempts": nextAttempts,
		})
		utils.RespondWithError(c, http.StatusBadRequest, "Código de verificação incorreto.")
		return
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		utils.RespondWithError(c, http.StatusInternalServerError, "Erro ao criptografar nova senha.")
		return
	}

	updateDoc := bson.M{
		"password":         string(hashedPassword),
		"reset_code_hash":  "",
		"reset_expires_at": time.Time{},
		"reset_attempts":   0,
	}

	if err := h.Repo.Update(c, user.ID, updateDoc); err != nil {
		utils.RespondWithError(c, http.StatusInternalServerError, "Erro ao atualizar a senha.")
		return
	}

	utils.RespondWithJSON(c, http.StatusOK, gin.H{
		"message": "Senha redefinida com sucesso!",
	})
}

