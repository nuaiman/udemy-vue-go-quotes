package handlers

import (
	"backend/internal/models"
	"backend/internal/utils"
	"net/http"

	"github.com/gin-gonic/gin"
)

func Signup(c *gin.Context) {
	var req struct {
		Email    string `json:"email" binding:"required"`
		Password string `json:"password" binding:"required"`
	}

	err := c.ShouldBindJSON(&req)
	if err != nil {
		utils.JSON(c, http.StatusBadRequest, false, err.Error(), nil)
		return
	}

	existingUser, _ := models.GetUserByEmail(req.Email)
	if existingUser != nil {
		utils.JSON(c, http.StatusConflict, false, "User already exists", nil)
		return
	}

	user, err := models.CreateUser(req.Email, req.Password)
	if err != nil {
		utils.JSON(c, http.StatusInternalServerError, false, "Could not create user", nil)
		return
	}

	utils.JSON(c, http.StatusCreated, true, "Signup Successfull", gin.H{"id": user.ID, "email": user.Email})
}

func Login(c *gin.Context) {
	var req struct {
		Email    string `json:"email" binding:"required"`
		Password string `json:"password" binding:"required"`
	}

	err := c.ShouldBindJSON(&req)
	if err != nil {
		utils.JSON(c, http.StatusBadRequest, false, err.Error(), nil)
		return
	}

	existingUser, _ := models.GetUserByEmail(req.Email)
	if existingUser == nil || utils.CheckPassword(existingUser.Password, req.Password) != nil {
		utils.JSON(c, http.StatusConflict, false, "Invalid Credentials", nil)
		return
	}

	accessToken, err := utils.GenerateJWT(existingUser.ID)
	if err != nil {
		utils.JSON(c, http.StatusInternalServerError, false, "Something went wrong", nil)
		return
	}

	refreshToken, err := utils.GenerateRefreshToken()
	if err != nil {
		utils.JSON(c, http.StatusInternalServerError, false, "Something went wrong", nil)
		return
	}

	err = models.UpdateUserRefreshToken(existingUser.ID, refreshToken)
	if err != nil {
		utils.JSON(c, http.StatusInternalServerError, false, "Something went wrong", nil)
		return
	}

	utils.JSON(c, http.StatusOK, true, "Login Successful", gin.H{
		"user":          gin.H{"id": existingUser.ID, "email": existingUser.Email},
		"access_token":  accessToken,
		"refresh_token": refreshToken,
	})
}

func Logout(c *gin.Context) {
	userId, exists := c.Get("userId")
	if !exists {
		utils.JSON(c, http.StatusUnauthorized, false, "Unauthorized", nil)
		return
	}

	_ = models.DeleteRefreshToken(userId.(int64))
	utils.JSON(c, http.StatusOK, true, "Logged Out", nil)
}

func RefreshSession(c *gin.Context) {
	var req struct {
		RefreshToken string `json:"refresh_token" binding:"required"`
	}

	err := c.ShouldBindJSON(&req)
	if err != nil {
		utils.JSON(c, http.StatusBadRequest, false, err.Error(), nil)
		return
	}

	existingUser, err := models.GetUserByRefreshToken(req.RefreshToken)
	if err != nil {
		utils.JSON(c, http.StatusUnauthorized, false, err.Error(), nil)
		return
	}

	accessToken, err := utils.GenerateJWT(existingUser.ID)
	if err != nil {
		utils.JSON(c, http.StatusInternalServerError, false, "Something went wrong", nil)
		return
	}

	refreshToken, err := utils.GenerateRefreshToken()
	if err != nil {
		utils.JSON(c, http.StatusInternalServerError, false, "Something went wrong", nil)
		return
	}

	err = models.UpdateUserRefreshToken(existingUser.ID, refreshToken)
	if err != nil {
		utils.JSON(c, http.StatusInternalServerError, false, "Something went wrong", nil)
		return
	}

	utils.JSON(c, http.StatusOK, true, "Login Successful", gin.H{
		"user":          gin.H{"id": existingUser.ID, "email": existingUser.Email},
		"access_token":  accessToken,
		"refresh_token": refreshToken,
	})
}
