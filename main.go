package main

import (
	"database/sql"
	"log"

	"github.com/gin-gonic/gin"
	_ "github.com/lib/pq"
)

// connection to database
func Connection() *sql.DB {
	db, err := sql.Open("postgres", "host=localhost port=5432 dbname=todo user=postgres password=12345678 sslmode=disable")

	if err != nil {
		log.Fatal(err)
	}
	err = db.Ping()
	if err != nil {
		log.Fatal(err)
	}
	return db
}

func main() {
	db := Connection()
	defer db.Close()
	Models(db)
	r := gin.Default()

	r.GET("/todo", GetData(db))
	r.GET("/todo/:id", getDataById(db))
	r.POST("/todo", CreateData(db))
	r.POST("/todo/:id/action", updateStatusById(db))
	r.PUT("todo/:id", updateDataById(db))
	r.DELETE("/todo/:id", deleteDataByid(db))
	r.Run("localhost:8080")
}
