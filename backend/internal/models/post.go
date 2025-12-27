package models

import (
	"backend/internal/db"
	"database/sql"
	"fmt"
	"strings"
	"time"
)

type Post struct {
	ID        int64     `json:"id"`
	UserID    int64     `json:"user_id"`
	Title     string    `json:"title"`
	Body      string    `json:"body"`
	Favorites []int64   `json:"favorites"`
	CreatedAt time.Time `json:"created_at"`
}

func getFavoritesForPost(postId int64) ([]int64, error) {
	rows, err := db.DB.Query("SELECT user_id FROM post_likes WHERE post_id=?", postId)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	favs := make([]int64, 0)
	for rows.Next() {
		var uid int64
		err := rows.Scan(&uid)
		if err != nil {
			return nil, err
		}
		favs = append(favs, uid)
	}
	return favs, nil
}

func GetPostById(postId int64) (*Post, error) {
	p := &Post{}

	row := db.DB.QueryRow("SELECT id, user_id, title, body, created_at FROM posts WHERE id=?", postId)

	err := row.Scan(&p.ID, &p.UserID, &p.Title, &p.Body, &p.CreatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}

	p.Favorites, _ = getFavoritesForPost(p.ID)
	return p, nil
}

func CreatePost(userId int64, title, body string) (*Post, error) {
	res, err := db.DB.Exec("INSERT INTO posts (user_id, title, body) VALUES (?,?,?)", userId, title, body)
	if err != nil {
		return nil, err
	}

	id, _ := res.LastInsertId()

	return GetPostById(id)
}

func UpdatePostById(postId, userId int64, title, body *string) (*Post, error) {
	var dbUserId int64
	row := db.DB.QueryRow("SELECT user_id FROM posts WHERE id=?", postId)
	err := row.Scan(&dbUserId)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}

	if dbUserId != userId {
		return nil, fmt.Errorf("na")
	}

	if title != nil {
		_, err := db.DB.Exec("UPDATE posts SET title=? WHERE id=?", title, postId)
		if err != nil {
			return nil, err
		}
	}

	if body != nil {
		_, err := db.DB.Exec("UPDATE posts SET body=? WHERE id=?", body, postId)
		if err != nil {
			return nil, err
		}
	}

	return GetPostById(postId)
}

func DeletePost(postId, userId int64) error {
	p := &Post{}

	row := db.DB.QueryRow("SELECT id, user_id FROM posts WHERE id=?", postId)
	err := row.Scan(&p.ID, &p.UserID)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil
		}
		return err
	}

	if p.UserID != userId {
		return fmt.Errorf("na")
	}

	_, err = db.DB.Exec("DELETE from posts WHERE id=?", postId)
	return err
}

func ToggleFavorite(postId, userId int64) (*Post, error) {
	res, err := db.DB.Exec("DELETE FROM post_likes WHERE post_id=? AND user_id=?", postId, userId)
	if err != nil {
		return nil, err
	}

	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return nil, err
	}

	if rowsAffected == 0 {
		_, err := db.DB.Exec("INSERT INTO post_likes (post_id, user_id) VALUES (?,?)", postId, userId)
		if err != nil {
			return nil, err
		}
	}

	return GetPostById(postId)
}

func getFavoritesForPosts(postIDs []int64) (map[int64][]int64, error) {
	result := make(map[int64][]int64, len(postIDs))
	if len(postIDs) == 0 {
		return result, nil
	}

	args := make([]interface{}, len(postIDs))
	for i, id := range postIDs {
		args[i] = id
		result[id] = []int64{}
	}

	query := "SELECT post_id, user_id FROM post_likes WHERE post_id IN (?" + strings.Repeat(",?", len(postIDs)-1) + ")"

	rows, err := db.DB.Query(query, args...)
	if err != nil {
		return result, err
	}
	defer rows.Close()

	for rows.Next() {
		var postId, userId int64

		err := rows.Scan(&postId, &userId)
		if err != nil {
			return result, err
		}

		result[postId] = append(result[postId], userId)
	}

	return result, nil
}

func GetPostByUserId(userId int64) ([]*Post, error) {
	rows, err := db.DB.Query("SELECT id, user_id, title, body, created_at FROM posts WHERE user_id=? ORDER BY created_at DESC", userId)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var posts []*Post
	postIDs := []int64{}

	for rows.Next() {
		p := &Post{}

		err := rows.Scan(&p.ID, &p.UserID, &p.Title, &p.Body, &p.CreatedAt)
		if err != nil {
			return nil, err
		}
		posts = append(posts, p)
		postIDs = append(postIDs, p.ID)
	}

	favMap, _ := getFavoritesForPosts(postIDs)
	for _, p := range posts {
		p.Favorites = favMap[p.ID]
	}

	return posts, nil
}

func GetAllPosts(limit, offset int) ([]*Post, int, error) {
	rows, err := db.DB.Query("SELECT id, user_id, title, body, created_at FROM posts ORDER BY created_at DESC LIMIT ? OFFSET ?", limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var posts []*Post
	postIDs := []int64{}

	for rows.Next() {
		p := &Post{}
		err := rows.Scan(&p.ID, &p.UserID, &p.Title, &p.Body, &p.CreatedAt)
		if err != nil {
			return nil, 0, err
		}
		posts = append(posts, p)
		postIDs = append(postIDs, p.ID)
	}

	favMap, _ := getFavoritesForPosts(postIDs)
	for _, p := range posts {
		p.Favorites = favMap[p.ID]
	}

	var total int
	row := db.DB.QueryRow("SELECT COUNT(*) FROM posts")
	row.Scan(&total)

	return posts, total, nil
}
