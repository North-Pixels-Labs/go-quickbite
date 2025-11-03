package handlers

import (
	"net/http"
	"strings"

	"github.com/North-Pixels-Labs/quick-bite/internal/api/middleware"
	"github.com/North-Pixels-Labs/quick-bite/internal/services/auth"
	"github.com/North-Pixels-Labs/quick-bite/internal/utils"
	"github.com/gin-gonic/gin"
)

type AuthHandler struct {
	authService *auth.AuthService
}

func NewAuthHandler(authService *auth.AuthService) *AuthHandler {
	return &AuthHandler{
		authService: authService,
	}
}

// SendEmailOTP godoc
// @Summary Send email OTP
// @Description Send OTP code to email for verification
// @Tags auth
// @Accept json
// @Produce json
// @Param request body object{email=string} true "Email"
// @Success 200 {object} utils.Response
// @Router /auth/email/send-otp [post]
func (h *AuthHandler) SendEmailOTP(c *gin.Context) {
	var req struct {
		Email string `json:"email" binding:"required,email"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}

	if err := h.authService.SendEmailOTP(c.Request.Context(), req.Email); err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "OTP sent to email successfully", nil)
}

// VerifyEmailOTP godoc
// @Summary Verify email OTP
// @Description Verify OTP code sent to email
// @Tags auth
// @Accept json
// @Produce json
// @Param request body object{email=string,otp=string} true "Email and OTP"
// @Success 200 {object} utils.Response
// @Router /auth/email/verify-otp [post]
func (h *AuthHandler) VerifyEmailOTP(c *gin.Context) {
	var req struct {
		Email string `json:"email" binding:"required,email"`
		OTP   string `json:"otp" binding:"required,len=6"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}

	if err := h.authService.VerifyEmailOTP(c.Request.Context(), req.Email, req.OTP); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Email verified successfully", nil)
}

// SendPhoneOTP godoc
// @Summary Send phone OTP
// @Description Send OTP code to phone via SMS
// @Tags auth
// @Accept json
// @Produce json
// @Param request body object{phone=string} true "Phone"
// @Success 200 {object} utils.Response
// @Router /auth/phone/send-otp [post]
func (h *AuthHandler) SendPhoneOTP(c *gin.Context) {
	var req struct {
		Phone string `json:"phone" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}

	if err := h.authService.SendPhoneOTP(c.Request.Context(), req.Phone); err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "OTP sent to phone successfully", nil)
}

// VerifyPhoneOTP godoc
// @Summary Verify phone OTP
// @Description Verify OTP code sent to phone
// @Tags auth
// @Accept json
// @Produce json
// @Param request body object{phone=string,otp=string} true "Phone and OTP"
// @Success 200 {object} utils.Response
// @Router /auth/phone/verify-otp [post]
func (h *AuthHandler) VerifyPhoneOTP(c *gin.Context) {
	var req struct {
		Phone string `json:"phone" binding:"required"`
		OTP   string `json:"otp" binding:"required,len=6"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}

	if err := h.authService.VerifyPhoneOTP(c.Request.Context(), req.Phone, req.OTP); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Phone verified successfully", nil)
}

// Register godoc
// @Summary Register new user
// @Description Register a new user account
// @Tags auth
// @Accept json
// @Produce json
// @Param request body auth.RegisterRequest true "Registration data"
// @Success 201 {object} utils.Response
// @Router /auth/register [post]
func (h *AuthHandler) Register(c *gin.Context) {
	var req auth.RegisterRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}

	user, tokenPair, err := h.authService.Register(c.Request.Context(), &req)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusCreated, "Registration successful", gin.H{
		"user":          user,
		"access_token":  tokenPair.AccessToken,
		"refresh_token": tokenPair.RefreshToken,
		"expires_in":    tokenPair.ExpiresIn,
		"token_type":    "Bearer",
	})
}

// Login godoc
// @Summary Login user
// @Description Authenticate user and return JWT token
// @Tags auth
// @Accept json
// @Produce json
// @Param request body object{email=string,password=string} true "Login credentials"
// @Success 200 {object} utils.Response
// @Router /auth/login [post]
func (h *AuthHandler) Login(c *gin.Context) {
	var req struct {
		Email    string `json:"email" binding:"required,email"`
		Password string `json:"password" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}

	user, tokenPair, err := h.authService.Login(c.Request.Context(), req.Email, req.Password)
	if err != nil {
		utils.ErrorResponse(c, http.StatusUnauthorized, err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Login successful", gin.H{
		"user":          user,
		"access_token":  tokenPair.AccessToken,
		"refresh_token": tokenPair.RefreshToken,
		"expires_in":    tokenPair.ExpiresIn,
		"token_type":    "Bearer",
	})
}

// RefreshToken godoc
// @Summary Refresh access token
// @Description Get a new access token using refresh token
// @Tags auth
// @Accept json
// @Produce json
// @Param request body object{refresh_token=string} true "Refresh token"
// @Success 200 {object} utils.Response
// @Router /auth/refresh [post]
func (h *AuthHandler) RefreshToken(c *gin.Context) {
	var req struct {
		RefreshToken string `json:"refresh_token" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}

	tokenPair, err := h.authService.RefreshAccessToken(c.Request.Context(), req.RefreshToken)
	if err != nil {
		utils.ErrorResponse(c, http.StatusUnauthorized, err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Token refreshed successfully", gin.H{
		"access_token":  tokenPair.AccessToken,
		"refresh_token": tokenPair.RefreshToken,
		"expires_in":    tokenPair.ExpiresIn,
		"token_type":    "Bearer",
	})
}

// Logout godoc
// @Summary Logout user
// @Description Revoke all refresh tokens for the user
// @Tags auth
// @Accept json
// @Produce json
// @Success 200 {object} utils.Response
// @Router /auth/logout [post]
func (h *AuthHandler) Logout(c *gin.Context) {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		utils.ErrorResponse(c, http.StatusUnauthorized, "Unauthorized")
		return
	}

	if err := h.authService.Logout(c.Request.Context(), userID); err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Logged out successfully", nil)
}

// SendEmailLoginOTP godoc
// @Summary Send email OTP for login
// @Description Send OTP code to email for passwordless login
// @Tags auth
// @Accept json
// @Produce json
// @Param request body object{email=string} true "Email"
// @Success 200 {object} utils.Response
// @Router /auth/login/email/send-otp [post]
func (h *AuthHandler) SendEmailLoginOTP(c *gin.Context) {
	var req struct {
		Email string `json:"email" binding:"required,email"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}

	if err := h.authService.SendLoginOTP(c.Request.Context(), req.Email); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Login OTP sent to email successfully", nil)
}

// LoginWithEmailOTP godoc
// @Summary Login with email OTP
// @Description Authenticate using email and OTP code
// @Tags auth
// @Accept json
// @Produce json
// @Param request body object{email=string,otp=string} true "Email and OTP"
// @Success 200 {object} utils.Response
// @Router /auth/login/email/verify-otp [post]
func (h *AuthHandler) LoginWithEmailOTP(c *gin.Context) {
	var req struct {
		Email string `json:"email" binding:"required,email"`
		OTP   string `json:"otp" binding:"required,len=6"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}

	user, tokenPair, err := h.authService.LoginWithEmailOTP(c.Request.Context(), req.Email, req.OTP)
	if err != nil {
		utils.ErrorResponse(c, http.StatusUnauthorized, err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Login successful", gin.H{
		"user":          user,
		"access_token":  tokenPair.AccessToken,
		"refresh_token": tokenPair.RefreshToken,
		"expires_in":    tokenPair.ExpiresIn,
		"token_type":    "Bearer",
	})
}

// SendPhoneLoginOTP godoc
// @Summary Send phone OTP for login
// @Description Send OTP code to phone via SMS for passwordless login
// @Tags auth
// @Accept json
// @Produce json
// @Param request body object{phone=string} true "Phone"
// @Success 200 {object} utils.Response
// @Router /auth/login/phone/send-otp [post]
func (h *AuthHandler) SendPhoneLoginOTP(c *gin.Context) {
	var req struct {
		Phone string `json:"phone" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}

	if err := h.authService.SendPhoneLoginOTP(c.Request.Context(), req.Phone); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Login OTP sent to phone successfully", nil)
}

// LoginWithPhoneOTP godoc
// @Summary Login with phone OTP
// @Description Authenticate using phone and OTP code
// @Tags auth
// @Accept json
// @Produce json
// @Param request body object{phone=string,otp=string} true "Phone and OTP"
// @Success 200 {object} utils.Response
// @Router /auth/login/phone/verify-otp [post]
func (h *AuthHandler) LoginWithPhoneOTP(c *gin.Context) {
	var req struct {
		Phone string `json:"phone" binding:"required"`
		OTP   string `json:"otp" binding:"required,len=6"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}

	user, tokenPair, err := h.authService.LoginWithPhoneOTP(c.Request.Context(), req.Phone, req.OTP)
	if err != nil {
		utils.ErrorResponse(c, http.StatusUnauthorized, err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Login successful", gin.H{
		"user":          user,
		"access_token":  tokenPair.AccessToken,
		"refresh_token": tokenPair.RefreshToken,
		"expires_in":    tokenPair.ExpiresIn,
		"token_type":    "Bearer",
	})
}

// LogoutWithBlacklist godoc
// @Summary Logout user with token blacklisting
// @Description Revoke all refresh tokens and blacklist current access token
// @Tags auth
// @Accept json
// @Produce json
// @Success 200 {object} utils.Response
// @Router /auth/logout/blacklist [post]
func (h *AuthHandler) LogoutWithBlacklist(c *gin.Context) {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		utils.ErrorResponse(c, http.StatusUnauthorized, "Unauthorized")
		return
	}

	// Get access token from header
	authHeader := c.GetHeader("Authorization")
	if authHeader == "" {
		utils.ErrorResponse(c, http.StatusUnauthorized, "Authorization header required")
		return
	}

	parts := strings.Split(authHeader, " ")
	if len(parts) != 2 || parts[0] != "Bearer" {
		utils.ErrorResponse(c, http.StatusUnauthorized, "Invalid authorization header format")
		return
	}

	accessToken := parts[1]

	if err := h.authService.LogoutWithToken(c.Request.Context(), userID, accessToken); err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Logged out successfully", nil)
}
