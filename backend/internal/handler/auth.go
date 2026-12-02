package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/narxoz-diploma/expedition-management-system/backend/internal/dto"
	"github.com/narxoz-diploma/expedition-management-system/backend/internal/service"
)

type AuthHandler struct {
	auth *service.AuthService
}

func NewAuthHandler(auth *service.AuthService) *AuthHandler {
	return &AuthHandler{auth: auth}
}

func tokensResponse(t *service.Tokens) dto.TokensResponse {
	return dto.TokensResponse{
		AccessToken: t.AccessToken, AccessExpiresAt: t.AccessExpiresAt,
		RefreshToken: t.RefreshToken, RefreshExpiresAt: t.RefreshExpiresAt,
		User: dto.NewUserBrief(t.User),
	}
}

// Register godoc
// @Summary      Регистрация
// @Description  Создаёт пользователя с ролью платформы user и сразу выдаёт пару токенов. Пароль хранится хешем bcrypt.
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        body  body      dto.RegisterRequest  true  "Email, пароль от 8 символов, имя"
// @Success      201   {object}  dto.TokensResponse
// @Failure      400   {object}  dto.ErrorResponse  "VALIDATION_ERROR"
// @Failure      409   {object}  dto.ErrorResponse  "EMAIL_TAKEN"
// @Router       /auth/register [post]
func (h *AuthHandler) Register(c *gin.Context) {
	var req dto.RegisterRequest
	if !bind(c, &req) {
		return
	}
	tokens, err := h.auth.Register(c.Request.Context(), service.RegisterInput{
		Email: req.Email, Password: req.Password, FullName: req.FullName,
	})
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusCreated, tokensResponse(tokens))
}

// Login godoc
// @Summary      Вход
// @Description  Проверяет email и пароль и выдаёт access-токен (15 минут) и refresh-токен (7 дней).
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        body  body      dto.LoginRequest  true  "Email и пароль"
// @Success      200   {object}  dto.TokensResponse
// @Failure      401   {object}  dto.ErrorResponse  "INVALID_CREDENTIALS"
// @Router       /auth/login [post]
func (h *AuthHandler) Login(c *gin.Context) {
	var req dto.LoginRequest
	if !bind(c, &req) {
		return
	}
	tokens, err := h.auth.Login(c.Request.Context(), req.Email, req.Password)
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusOK, tokensResponse(tokens))
}

// Refresh godoc
// @Summary      Обновить токены
// @Description  Меняет refresh-токен на новую пару. Старый отзывается, повторное его предъявление гасит все сессии пользователя.
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        body  body      dto.RefreshRequest  true  "Refresh-токен"
// @Success      200   {object}  dto.TokensResponse
// @Failure      401   {object}  dto.ErrorResponse  "INVALID_TOKEN"
// @Router       /auth/refresh [post]
func (h *AuthHandler) Refresh(c *gin.Context) {
	var req dto.RefreshRequest
	if !bind(c, &req) {
		return
	}
	tokens, err := h.auth.Refresh(c.Request.Context(), req.RefreshToken)
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusOK, tokensResponse(tokens))
}

// Logout godoc
// @Summary      Выход
// @Description  Отзывает refresh-токен. Access-токен доживает свои минуты, поэтому фронт удаляет его у себя.
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        body  body      dto.RefreshRequest  true  "Refresh-токен"
// @Success      200   {object}  dto.OKResponse
// @Router       /auth/logout [post]
func (h *AuthHandler) Logout(c *gin.Context) {
	var req dto.RefreshRequest
	if !bind(c, &req) {
		return
	}
	if err := h.auth.Logout(c.Request.Context(), req.RefreshToken); err != nil {
		fail(c, err)
		return
	}
	ok(c)
}

// ChangePassword godoc
// @Summary      Сменить пароль
// @Description  Требует текущий пароль. После смены все остальные сессии завершаются.
// @Tags         auth
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        body  body      dto.ChangePasswordRequest  true  "Текущий и новый пароль"
// @Success      200   {object}  dto.OKResponse
// @Failure      400   {object}  dto.ErrorResponse  "VALIDATION_ERROR"
// @Failure      401   {object}  dto.ErrorResponse  "NOT_AUTHENTICATED"
// @Router       /auth/password [put]
func (h *AuthHandler) ChangePassword(c *gin.Context) {
	var req dto.ChangePasswordRequest
	if !bind(c, &req) {
		return
	}
	if err := h.auth.ChangePassword(c.Request.Context(), actor(c), req.CurrentPassword, req.NewPassword); err != nil {
		fail(c, err)
		return
	}
	ok(c)
}
