package main

import (
	"database/sql"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

type Response struct {
	Message string      `json: "message"`
	Data    interface{} `json: "data,omitempty"`
	Error   string      `json: "error,omitempty"`
}

func Success(c *gin.Context, message string, data interface{}) {
	c.JSON(http.StatusOK, gin.H{"Message": message, "data": data})
}

func formatDate(t time.Time) string {
	return t.Format("02-01-2006, 15:04")
}

func CreateData(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		type todo_data struct {
			Title string `json:"title"`
		}

		var input todo_data

		if err := c.ShouldBindJSON(&input); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		if len(input.Title) == 0 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "field must add character"})
			return
		}

		_, err := db.Exec("INSERT INTO todos (title) VALUES ($1)", input.Title)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		Success(c, "Successfully created todo", nil)
	}
}

func GetData(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		rows, err := db.Query(`SELECT id, title, action, createdat, updatedat FROM todos ORDER BY id`)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		defer rows.Close()
		type todo_data struct {
			ID        int       `json:"id"`
			Title     string    `json:"title"`
			Action    string    `json:"action"`
			CreatedAt time.Time `json:"createdAt"`
			UpatedAt  time.Time `json:"updatedAt"`
		}
		type todo_response struct {
			ID        int    `json:"id"`
			Title     string `json:"title"`
			Action    string `json:"action"`
			CreatedAt string `json:"createdAt"`
			UpdatedAt string `json:"updatedAt"`
		}
		var data []todo_response

		for rows.Next() {
			var t todo_data
			err := rows.Scan(&t.ID, &t.Title, &t.Action, &t.CreatedAt, &t.UpatedAt)
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
				return
			}

			data = append(data, todo_response{
				ID:        t.ID,
				Title:     t.Title,
				Action:    t.Action,
				CreatedAt: formatDate(t.CreatedAt),
				UpdatedAt: formatDate(t.UpatedAt),
			})
		}

		Success(c, "Successfuly get data", data)
	}
}

func getDataById(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		idParam := c.Param("id")
		id, err := strconv.Atoi(idParam)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "not invalid id"})
		}
		type todo_data struct {
			ID        int       `json:"id"`
			Title     string    `json:"title"`
			UpdatedAt time.Time `json:"updatedAt"`
		}
		type todo_response struct {
			ID        int    `json:"id"`
			Title     string `json:"title"`
			UpdatedAt string `json:"updatedAt"`
		}
		var todo todo_data
		err = db.QueryRow("SELECT id, title, updatedat FROM todos WHERE id=$1", id).Scan(&todo.ID, &todo.Title, &todo.UpdatedAt)
		if err != nil {
			if err == sql.ErrNoRows {
				c.JSON(http.StatusNotFound, gin.H{"error": "data not found"})
				return
			}
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		response := todo_response{
			ID:        todo.ID,
			Title:     todo.Title,
			UpdatedAt: formatDate(todo.UpdatedAt),
		}
		Success(c, "successful get data", response)
	}
}

func updateDataById(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		idParam := c.Param("id")
		id, err := strconv.Atoi(idParam)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "not valid id"})
			return
		}
		type todo struct {
			ID        int       `json:"id"`
			Title     string    `json:"title"`
			UpdatedAt time.Time `json:"updatedAt"`
		}

		type todoInput struct {
			Title string `json:"title"`
		}
		var input todoInput
		if err := c.ShouldBindJSON(&input); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		var updated todo
		err = db.QueryRow(`UPDATE todos SET title=$1, updatedat=now() WHERE id=$2 RETURNING id, title, updatedat`,
			input.Title, id).Scan(&updated.ID, &updated.Title, &updated.UpdatedAt)
		if err != nil {
			if err == sql.ErrNoRows {
				c.JSON(http.StatusNotFound, gin.H{"error": "can't find data"})
				return
			}
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		Success(c, "successfuly update data", updated)
	}
}

func updateStatusById(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		idParam := c.Param("id")
		id, err := strconv.Atoi(idParam)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "not invalid Id"})
		}
		type todo_input struct {
			Action bool `json:"action"`
		}
		type todo_update struct {
			ID        int       `json:"id"`
			Action    bool      `json:"action"`
			UpdatedAt time.Time `json:"updatedat"`
		}

		var input todo_input

		if err := c.ShouldBindJSON(&input); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		}
		var updated todo_update
		err = db.QueryRow(`UPDATE todos SET action=$1, updatedat=NOW() WHERE id=$2 RETURNING id, action, updatedat`,
			input.Action, id).Scan(&updated.ID, &updated.Action, &updated.UpdatedAt)
		if err != nil {
			if err == sql.ErrNoRows {
				c.JSON(http.StatusNotFound, gin.H{"error": "Cant found data"})
				return
			}
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		Success(c, "successfuly update todo activity", updated)
	}
}

func deleteDataByid(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		idParam := c.Param("id")
		id, err := strconv.Atoi(idParam)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "not valid id"})
		}
		result, err := db.Exec(`DELETE FROM todos WHERE id=$1`, id)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		rowAffected, _ := result.RowsAffected()
		if rowAffected == 0 {
			c.JSON(http.StatusNotFound, gin.H{"error": "can't find data"})
			return
		}
		Success(c, "successfuly delete data", nil)
	}
}
