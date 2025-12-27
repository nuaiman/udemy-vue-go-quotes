package handlers

import (
	"backend/internal/models"
	"backend/internal/utils"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

func getUserId(c *gin.Context) (int64, bool) {
	userId, exists := c.Get("userId")
	if !exists {
		utils.JSON(c, http.StatusUnauthorized, false, "Unauthorized", nil)
		return 0, false
	}
	return userId.(int64), true
}

func CreatePost(c *gin.Context) {
	uid, ok := getUserId(c)
	if !ok {
		return
	}

	var req struct {
		Title string `json:"title" binding:"required"`
		Body  string `json:"body" binding:"required"`
	}

	err := c.ShouldBindJSON(&req)
	if err != nil {
		utils.JSON(c, http.StatusBadRequest, false, err.Error(), nil)
		return
	}

	post, err := models.CreatePost(uid, req.Title, req.Body)
	if err != nil {
		utils.JSON(c, http.StatusInternalServerError, false, "Failed to create post", nil)
		return
	}

	utils.JSON(c, http.StatusCreated, true, "Post created", post)
}

func UpdatePost(c *gin.Context) {
	uid, ok := getUserId(c)
	if !ok {
		return
	}

	postId, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		utils.JSON(c, http.StatusInternalServerError, false, "Invalid post id", nil)
		return
	}

	var req struct {
		Title *string `json:"title"`
		Body  *string `json:"body"`
	}

	err = c.ShouldBindJSON(&req)
	if err != nil {
		utils.JSON(c, http.StatusInternalServerError, false, err.Error(), nil)
		return
	}

	post, err := models.UpdatePostById(postId, uid, req.Title, req.Body)
	if err != nil {
		if err.Error() == "na" {
			utils.JSON(c, http.StatusForbidden, false, "Not Authorized", nil)
		} else {
			utils.JSON(c, http.StatusInternalServerError, false, "Update Failed", nil)
		}
		return
	}

	utils.JSON(c, http.StatusOK, true, "Post updated", post)
}

func DeletePost(c *gin.Context) {
	uid, ok := getUserId(c)
	if !ok {
		return
	}

	postId, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		utils.JSON(c, http.StatusInternalServerError, false, "Invalid post id", nil)
		return
	}

	err = models.DeletePost(postId, uid)
	if err != nil {
		if err.Error() == "na" {
			utils.JSON(c, http.StatusForbidden, false, "Not Authorized", nil)
		} else {
			utils.JSON(c, http.StatusInternalServerError, false, "Delete Failed", nil)
		}
		return
	}

	utils.JSON(c, http.StatusOK, true, "Post Deleted", nil)
}

func ToggleFavorite(c *gin.Context) {
	uId, ok := getUserId(c)
	if !ok {
		return
	}

	postId, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		utils.JSON(c, http.StatusInternalServerError, false, "Invalid post id", nil)
		return
	}

	post, err := models.ToggleFavorite(postId, uId)
	if err != nil {
		if err.Error() == "na" {
			utils.JSON(c, http.StatusForbidden, false, "Not Authorized", nil)
		} else {
			utils.JSON(c, http.StatusInternalServerError, false, "Favorite Failed", nil)
		}
		return
	}

	utils.JSON(c, http.StatusOK, true, "Favorited", post)
}

func GetMyPosts(c *gin.Context) {
	uId, ok := getUserId(c)
	if !ok {
		return
	}

	posts, err := models.GetPostByUserId(uId)
	if err != nil {
		utils.JSON(c, http.StatusInternalServerError, false, "Couldnot fetch your posts", nil)
		return
	}

	utils.JSON(c, http.StatusOK, true, "Your Posts Fetched", posts)
}

func GetAllPosts(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))

	if page < 1 {
		page = 1
	}

	if limit < 1 {
		limit = 10
	}

	offset := (page - 1) * limit

	posts, total, err := models.GetAllPosts(limit, offset)
	if err != nil {
		utils.JSON(c, http.StatusInternalServerError, false, "Could not fetch posts", nil)
		return
	}

	utils.JSON(c, http.StatusOK, true, "Posts Fetched", gin.H{
		"posts":       posts,
		"page":        page,
		"limit":       limit,
		"hasNextPage": (offset + len(posts)) < total,
		"hasPrevPage": page > 1,
		"total":       total,
	})
}

func GetPostById(c *gin.Context) {
	postId, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		utils.JSON(c, http.StatusInternalServerError, false, "Invalid post id", nil)
		return
	}

	post, err := models.GetPostById(postId)
	if err != nil {
		utils.JSON(c, http.StatusInternalServerError, false, "Couldnot fetch post", nil)
		return
	}

	utils.JSON(c, http.StatusOK, true, "Post Fetched", post)
}
