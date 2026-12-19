package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"speakup/pkg/models"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"golang.org/x/crypto/bcrypt"
)

func init() {
	gin.SetMode(gin.TestMode)
}

// --- In-memory mock repositories ---

type mockUserRepo struct {
	users map[string]models.User
}

func (m *mockUserRepo) Create(_ context.Context, user models.User) error {
	m.users[user.ID] = user
	return nil
}

func (m *mockUserRepo) FindByID(_ context.Context, id string) (models.User, error) {
	u, ok := m.users[id]
	if !ok {
		return models.User{}, mongo.ErrNoDocuments
	}
	return u, nil
}

func (m *mockUserRepo) FindByEmail(_ context.Context, email string) (models.User, error) {
	for _, u := range m.users {
		if u.Email == email {
			return u, nil
		}
	}
	return models.User{}, mongo.ErrNoDocuments
}

func (m *mockUserRepo) Update(_ context.Context, id string, updateDoc bson.M) error {
	u, ok := m.users[id]
	if !ok {
		return mongo.ErrNoDocuments
	}
	if v, ok := updateDoc["name"].(string); ok {
		u.Name = v
	}
	if v, ok := updateDoc["email"].(string); ok {
		u.Email = v
	}
	if v, ok := updateDoc["password"].(string); ok {
		u.Password = v
	}
	if v, ok := updateDoc["reset_code_hash"].(string); ok {
		u.ResetCodeHash = v
	}
	if v, ok := updateDoc["reset_expires_at"].(time.Time); ok {
		u.ResetExpiresAt = v
	}
	if v, ok := updateDoc["reset_attempts"].(int); ok {
		u.ResetAttempts = v
	}
	m.users[id] = u
	return nil
}

func (m *mockUserRepo) Delete(_ context.Context, id string) error {
	delete(m.users, id)
	return nil
}

type mockChatRepo struct {
	chats map[string]models.Chat
}

func (m *mockChatRepo) Create(_ context.Context, chat models.Chat) error {
	m.chats[chat.ID] = chat
	return nil
}

func (m *mockChatRepo) FindByID(_ context.Context, id string) (models.Chat, error) {
	c, ok := m.chats[id]
	if !ok {
		return models.Chat{}, errors.New("not found")
	}
	return c, nil
}

func (m *mockChatRepo) FindAll(_ context.Context) ([]models.Chat, error) {
	out := make([]models.Chat, 0, len(m.chats))
	for _, c := range m.chats {
		out = append(out, c)
	}
	return out, nil
}

func (m *mockChatRepo) FindAllByUserID(_ context.Context, userID string) ([]models.Chat, error) {
	out := []models.Chat{}
	for _, c := range m.chats {
		if c.UserID == userID {
			out = append(out, c)
		}
	}
	return out, nil
}

func (m *mockChatRepo) Update(_ context.Context, id string, chat models.Chat) error {
	m.chats[id] = chat
	return nil
}

func (m *mockChatRepo) Delete(_ context.Context, id string) error {
	delete(m.chats, id)
	return nil
}

type mockMessageRepo struct {
	messages map[string]models.Message
}

func (m *mockMessageRepo) Create(_ context.Context, msg models.Message) error {
	m.messages[msg.ID] = msg
	return nil
}

func (m *mockMessageRepo) FindByID(_ context.Context, id string) (models.Message, error) {
	msg, ok := m.messages[id]
	if !ok {
		return models.Message{}, errors.New("not found")
	}
	return msg, nil
}

func (m *mockMessageRepo) FindAll(_ context.Context) ([]models.Message, error) {
	out := []models.Message{}
	for _, msg := range m.messages {
		out = append(out, msg)
	}
	return out, nil
}

func (m *mockMessageRepo) FindAllByChatID(_ context.Context, chatID string) ([]models.Message, error) {
	out := []models.Message{}
	for _, msg := range m.messages {
		if msg.ChatID == chatID {
			out = append(out, msg)
		}
	}
	return out, nil
}

func (m *mockMessageRepo) FindByChatIDs(_ context.Context, chatIDs []string) ([]models.Message, error) {
	set := make(map[string]struct{}, len(chatIDs))
	for _, id := range chatIDs {
		set[id] = struct{}{}
	}
	out := []models.Message{}
	for _, msg := range m.messages {
		if _, ok := set[msg.ChatID]; ok {
			out = append(out, msg)
		}
	}
	return out, nil
}

func (m *mockMessageRepo) FindRecentByChatID(ctx context.Context, chatID string, _ int) ([]models.Message, error) {
	return m.FindAllByChatID(ctx, chatID)
}

func (m *mockMessageRepo) Update(_ context.Context, id string, updateDoc bson.M) error {
	msg, ok := m.messages[id]
	if !ok {
		return errors.New("not found")
	}
	if v, ok := updateDoc["content"].(string); ok {
		msg.Content = v
	}
	m.messages[id] = msg
	return nil
}

func (m *mockMessageRepo) Delete(_ context.Context, id string) error {
	delete(m.messages, id)
	return nil
}

func (m *mockMessageRepo) DeleteByChatID(_ context.Context, chatID string) error {
	for id, msg := range m.messages {
		if msg.ChatID == chatID {
			delete(m.messages, id)
		}
	}
	return nil
}

type mockFlashcardRepo struct {
	cards map[string]models.Flashcard
}

func (m *mockFlashcardRepo) Create(_ context.Context, fc models.Flashcard) (models.Flashcard, error) {
	if fc.ID == "" {
		fc.ID = "fc-new"
	}
	m.cards[fc.ID] = fc
	return fc, nil
}

func (m *mockFlashcardRepo) FindByID(_ context.Context, id string) (models.Flashcard, error) {
	fc, ok := m.cards[id]
	if !ok {
		return models.Flashcard{}, errors.New("not found")
	}
	return fc, nil
}

func (m *mockFlashcardRepo) FindByUser(_ context.Context, userID string, _ bool) ([]models.Flashcard, error) {
	out := []models.Flashcard{}
	for _, fc := range m.cards {
		if fc.UserID == userID {
			out = append(out, fc)
		}
	}
	return out, nil
}

func (m *mockFlashcardRepo) FindByUserAndFront(_ context.Context, userID string, front string) (models.Flashcard, error) {
	for _, fc := range m.cards {
		if fc.UserID == userID && strings.EqualFold(fc.Front, front) {
			return fc, nil
		}
	}
	return models.Flashcard{}, errors.New("not found")
}

func (m *mockFlashcardRepo) Update(_ context.Context, id string, _ bson.M) error {
	if _, ok := m.cards[id]; !ok {
		return errors.New("not found")
	}
	return nil
}

func (m *mockFlashcardRepo) Delete(_ context.Context, id string) error {
	delete(m.cards, id)
	return nil
}

func (m *mockFlashcardRepo) DeleteByUserID(_ context.Context, userID string) error {
	for id, fc := range m.cards {
		if fc.UserID == userID {
			delete(m.cards, id)
		}
	}
	return nil
}

func withAuthUser(userID string) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Set("user_id", userID)
		c.Next()
	}
}

// --- Security Tests ---

func TestUserDoesNotSerializeSensitiveFields(t *testing.T) {
	u := models.User{
		ID:             "u1",
		Name:           "Alice",
		Email:          "alice@example.com",
		Password:       "$2a$10$secretbcryptvalue",
		ResetCodeHash:  "$2a$10$secretresetcode",
		ResetExpiresAt: time.Now(),
		ResetAttempts:  3,
	}

	raw, err := json.Marshal(u)
	if err != nil {
		t.Fatalf("json.Marshal failed: %v", err)
	}
	body := string(raw)
	for _, forbidden := range []string{"secretbcryptvalue", "secretresetcode", `"password"`, `"reset_code_hash"`, `"reset_attempts"`} {
		if strings.Contains(body, forbidden) {
			t.Fatalf("serialized User leaked forbidden content %s: %s", forbidden, body)
		}
	}
}

func TestUserHandlerOwnershipAndGenericLoginError(t *testing.T) {
	t.Setenv("JWT_KEY", "test-secret-key-for-unit-tests-123456")

	hash, _ := bcrypt.GenerateFromPassword([]byte("correctpass"), bcrypt.MinCost)
	userRepo := &mockUserRepo{
		users: map[string]models.User{
			"user-a": {ID: "user-a", Name: "Alice", Email: "alice@example.com", Password: string(hash)},
			"user-b": {ID: "user-b", Name: "Bob", Email: "bob@example.com", Password: string(hash)},
		},
	}
	h := NewUserHandler(userRepo, nil, nil, nil)

	router := gin.New()
	router.POST("/login", h.Login)
	router.GET("/user/:id", withAuthUser("user-a"), h.GetUsers)
	router.PUT("/user/:id", withAuthUser("user-a"), h.UpdateUser)
	router.DELETE("/user/:id", withAuthUser("user-a"), h.DeleteUser)

	// Cross-user GET/PUT/DELETE must return 403
	for _, tc := range []struct {
		method string
		body   string
	}{
		{http.MethodGet, ""},
		{http.MethodPut, `{"name":"Hacked"}`},
		{http.MethodDelete, ""},
	} {
		req := httptest.NewRequest(tc.method, "/user/user-b", bytes.NewBufferString(tc.body))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		if rec.Code != http.StatusForbidden {
			t.Fatalf("%s /user/user-b as user-a: expected 403, got %d", tc.method, rec.Code)
		}
	}

	// Self GET returns 200 without password hash
	req := httptest.NewRequest(http.MethodGet, "/user/user-a", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /user/user-a as user-a: expected 200, got %d", rec.Code)
	}
	if strings.Contains(rec.Body.String(), "password") {
		t.Fatalf("GET /user/user-a leaked password field: %s", rec.Body.String())
	}

	// Login invalid email vs invalid password must return identical error message
	req1 := httptest.NewRequest(http.MethodPost, "/login", bytes.NewBufferString(`{"email":"nobody@example.com","password":"wrong"}`))
	req1.Header.Set("Content-Type", "application/json")
	rec1 := httptest.NewRecorder()
	router.ServeHTTP(rec1, req1)

	req2 := httptest.NewRequest(http.MethodPost, "/login", bytes.NewBufferString(`{"email":"alice@example.com","password":"wrong"}`))
	req2.Header.Set("Content-Type", "application/json")
	rec2 := httptest.NewRecorder()
	router.ServeHTTP(rec2, req2)

	if rec1.Code != http.StatusUnauthorized || rec2.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 for both invalid logins, got %d and %d", rec1.Code, rec2.Code)
	}
	if rec1.Body.String() != rec2.Body.String() {
		t.Fatalf("login error leaked email existence: %s vs %s", rec1.Body.String(), rec2.Body.String())
	}
}

func TestResetPasswordBruteForceLockout(t *testing.T) {
	codeHash, _ := bcrypt.GenerateFromPassword([]byte("123456"), bcrypt.MinCost)
	userRepo := &mockUserRepo{
		users: map[string]models.User{
			"user-a": {
				ID:             "user-a",
				Email:          "alice@example.com",
				ResetCodeHash:  string(codeHash),
				ResetExpiresAt: time.Now().UTC().Add(10 * time.Minute),
				ResetAttempts:  0,
			},
		},
	}
	h := NewUserHandler(userRepo, nil, nil, nil)

	router := gin.New()
	router.POST("/reset-password", h.ResetPassword)

	for attempt := 1; attempt <= maxPasswordResetAttempts; attempt++ {
		payload := `{"email":"alice@example.com","code":"000000","new_password":"newpassword123"}`
		req := httptest.NewRequest(http.MethodPost, "/reset-password", bytes.NewBufferString(payload))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)

		if attempt < maxPasswordResetAttempts && rec.Code != http.StatusBadRequest {
			t.Fatalf("attempt %d: expected 400, got %d", attempt, rec.Code)
		}
		if attempt == maxPasswordResetAttempts && rec.Code != http.StatusTooManyRequests {
			t.Fatalf("attempt %d: expected 429 lockout, got %d", attempt, rec.Code)
		}
	}

	// Code must now be invalidated even if the right code is provided
	validPayload := `{"email":"alice@example.com","code":"123456","new_password":"newpassword123"}`
	req := httptest.NewRequest(http.MethodPost, "/reset-password", bytes.NewBufferString(validPayload))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected invalidated code to return 400, got %d", rec.Code)
	}
}

func TestChatAndMessageOwnership(t *testing.T) {
	chatRepo := &mockChatRepo{
		chats: map[string]models.Chat{
			"chat-a": {ID: "chat-a", UserID: "user-a", Topic: "Alice Chat"},
			"chat-b": {ID: "chat-b", UserID: "user-b", Topic: "Bob Chat"},
		},
	}
	msgRepo := &mockMessageRepo{
		messages: map[string]models.Message{
			"msg-a": {ID: "msg-a", ChatID: "chat-a", Content: "Hi from Alice"},
			"msg-b": {ID: "msg-b", ChatID: "chat-b", Content: "Secret from Bob"},
		},
	}

	chatHandler := NewChatHandler(chatRepo, msgRepo)
	msgHandler := NewMessageHandler(msgRepo, chatRepo)

	router := gin.New()
	auth := withAuthUser("user-a")
	router.GET("/chat/", auth, chatHandler.GetChats)
	router.GET("/chat/:id", auth, chatHandler.GetChatById)
	router.PUT("/chat/:id", auth, chatHandler.UpdateChat)
	router.DELETE("/chat/:id", auth, chatHandler.DeleteChat)
	router.POST("/chat/send", auth, chatHandler.SendTurn)

	router.GET("/message", auth, msgHandler.GetMessages)
	router.GET("/message/:id", auth, msgHandler.GetMessageById)
	router.GET("/message/chat/:id", auth, msgHandler.GetMessagesByChatId)
	router.DELETE("/message/:id", auth, msgHandler.DeleteMessage)

	// GetChats must only return user-a's chats
	req := httptest.NewRequest(http.MethodGet, "/chat/", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || strings.Contains(rec.Body.String(), "Bob Chat") {
		t.Fatalf("GetChats leaked another user's chat: %d %s", rec.Code, rec.Body.String())
	}

	// Accessing Bob's chat must return 403
	for _, tc := range []struct {
		method string
		path   string
		body   string
	}{
		{http.MethodGet, "/chat/chat-b", ""},
		{http.MethodPut, "/chat/chat-b", `{"topic":"Hijacked"}`},
		{http.MethodDelete, "/chat/chat-b", ""},
		{http.MethodPost, "/chat/send", `{"chat_id":"chat-b","message":"hello"}`},
		{http.MethodGet, "/message/msg-b", ""},
		{http.MethodGet, "/message/chat/chat-b", ""},
		{http.MethodDelete, "/message/msg-b", ""},
	} {
		req := httptest.NewRequest(tc.method, tc.path, bytes.NewBufferString(tc.body))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		if rec.Code != http.StatusForbidden {
			t.Fatalf("%s %s as user-a: expected 403, got %d (%s)", tc.method, tc.path, rec.Code, rec.Body.String())
		}
	}

	// GetMessages must only return user-a's messages
	req = httptest.NewRequest(http.MethodGet, "/message", nil)
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || strings.Contains(rec.Body.String(), "Secret from Bob") {
		t.Fatalf("GetMessages leaked another user's messages: %d %s", rec.Code, rec.Body.String())
	}
}

func TestFlashcardHandlerUsesAuthUserAndEnforcesOwnership(t *testing.T) {
	fcRepo := &mockFlashcardRepo{
		cards: map[string]models.Flashcard{
			"fc-a": {ID: "fc-a", UserID: "user-a", Front: "Apple", Back: "Maçã"},
			"fc-b": {ID: "fc-b", UserID: "user-b", Front: "Secret", Back: "Segredo"},
		},
	}
	h := NewFlashcardHandler(fcRepo)

	router := gin.New()
	auth := withAuthUser("user-a")
	router.GET("/flashcards", auth, h.GetFlashcards)
	router.POST("/flashcards", auth, h.CreateFlashcard)
	router.POST("/flashcards/:id/review", auth, h.ReviewFlashcard)
	router.DELETE("/flashcards/:id", auth, h.DeleteFlashcard)

	// Spoofing X-User-ID header must NOT grant access to user-b's flashcards
	req := httptest.NewRequest(http.MethodGet, "/flashcards?user_id=user-b", nil)
	req.Header.Set("X-User-ID", "user-b")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || strings.Contains(rec.Body.String(), "Secret") {
		t.Fatalf("GetFlashcards respected spoofed header/query: %d %s", rec.Code, rec.Body.String())
	}

	// Reviewing or deleting user-b's flashcard must return 403
	req = httptest.NewRequest(http.MethodPost, "/flashcards/fc-b/review", bytes.NewBufferString(`{"rating":3}`))
	req.Header.Set("Content-Type", "application/json")
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("ReviewFlashcard on user-b card: expected 403, got %d", rec.Code)
	}

	req = httptest.NewRequest(http.MethodDelete, "/flashcards/fc-b", nil)
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("DeleteFlashcard on user-b card: expected 403, got %d", rec.Code)
	}

	// Invalid rating out of 1..4 must return 400
	req = httptest.NewRequest(http.MethodPost, "/flashcards/fc-a/review", bytes.NewBufferString(`{"rating":99}`))
	req.Header.Set("Content-Type", "application/json")
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("ReviewFlashcard with rating 99: expected 400, got %d", rec.Code)
	}
}
