package handlers

import (
	"net/http"
	"regexp"

	"otp-auth-service/internal/services"
	"otp-auth-service/internal/utils"

	"github.com/gin-gonic/gin"
)

type AuthHandler struct {
	AuthService *services.AuthService
}

func NewAuthHandler(authService *services.AuthService) *AuthHandler {
	return &AuthHandler{AuthService: authService}
}

type requestOTPInput struct {
	Phone string `json:"phone" example:"+123456789"`
}

type verifyOTPInput struct {
	Phone string `json:"phone" example:"+123456789"`
	OTP   string `json:"otp" example:"123456"`
}

// RequestOTP godoc
// @Summary Request an OTP
// @Description Sends OTP to user's phone (printed in console)
// @Tags Auth
// @Accept json
// @Produce json
// @Param request body requestOTPInput true "Phone number"
// @Success 200 {object} utils.Response
// @Failure 400 {object} utils.Response
// @Router /auth/request-otp [post]
func (h *AuthHandler) RequestOTP(c *gin.Context) {
	var input requestOTPInput
	if err := c.ShouldBindJSON(&input); err != nil || input.Phone == "" {
		utils.ErrorResponse(c, http.StatusBadRequest, "invalid phone number")
		return
	}
	// Basic phone validation
	re := regexp.MustCompile(`^[+0-9][0-9]{5,}$`)
	if !re.MatchString(input.Phone) {
		utils.ErrorResponse(c, http.StatusBadRequest, "invalid phone format")
		return
	}

	if err := h.AuthService.RequestOTP(input.Phone); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}

	utils.SuccessResponse(c, "OTP sent successfully", nil)
}

// VerifyOTP godoc
// @Summary Verify OTP and login/register
// @Description Verifies OTP and returns JWT token
// @Tags Auth
// @Accept json
// @Produce json
// @Param request body verifyOTPInput true "Phone number and OTP"
// @Success 200 {object} utils.Response
// @Failure 400 {object} utils.Response
// @Router /auth/verify-otp [post]
func (h *AuthHandler) VerifyOTP(c *gin.Context) {
	var input verifyOTPInput
	if err := c.ShouldBindJSON(&input); err != nil || input.Phone == "" || input.OTP == "" {
		utils.ErrorResponse(c, http.StatusBadRequest, "invalid input")
		return
	}

	token, err := h.AuthService.VerifyOTP(input.Phone, input.OTP)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}

	utils.SuccessResponse(c, "Login successful", gin.H{"token": token})
}
