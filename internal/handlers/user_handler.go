package handlers

import (
	"net/http"
	"strconv"

	"otp-auth-service/internal/services"
	"otp-auth-service/internal/utils"

	"github.com/gin-gonic/gin"
)

type UserHandler struct {
	UserService *services.UserService
}

func NewUserHandler(userService *services.UserService) *UserHandler {
	return &UserHandler{UserService: userService}
}

func (h *UserHandler) GetUser(c *gin.Context) {
	id := c.Param("id")
	user, err := h.UserService.GetUserByID(id)
	if err != nil {
		utils.ErrorResponse(c, http.StatusNotFound, "user not found")
		return
	}
	utils.SuccessResponse(c, "User retrieved", user)
}

func (h *UserHandler) GetUsers(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	search := c.DefaultQuery("search", "")

	if page < 1 {
		page = 1
	}
	if limit <= 0 || limit > 100 {
		limit = 10
	}
	offset := (page - 1) * limit

	users, total, err := h.UserService.GetUsers(limit, offset, search)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "could not fetch users")
		return
	}

	utils.SuccessResponse(c, "Users retrieved", gin.H{
		"total": total,
		"page":  page,
		"data":  users,
	})
}

type createUserInput struct {
	Phone string `json:"phone" binding:"required"`
	Name  string `json:"name"`
}

func (h *UserHandler) CreateUser(c *gin.Context) {
	var in createUserInput
	if err := c.ShouldBindJSON(&in); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "invalid input")
		return
	}

	u, err := h.UserService.CreateUser(in.Phone, in.Name)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}
	utils.SuccessResponse(c, "User created", u)
}

type updateUserInput struct {
	Phone string `json:"phone"`
	Name  string `json:"name"`
}

func (h *UserHandler) UpdateUser(c *gin.Context) {
	id := c.Param("id")
	var in updateUserInput
	if err := c.ShouldBindJSON(&in); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "invalid input")
		return
	}

	u, err := h.UserService.UpdateUser(id, in.Phone, in.Name)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}
	utils.SuccessResponse(c, "User updated", u)
}

func (h *UserHandler) DeleteUser(c *gin.Context) {
	id := c.Param("id")
	if err := h.UserService.DeleteUser(id); err != nil {
		utils.ErrorResponse(c, http.StatusNotFound, err.Error())
		return
	}
	utils.SuccessResponse(c, "User deleted", nil)
}
