package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"

	_ "github.com/lib/pq"
	db "github.com/yclw/keivei/internal/db/sqlc"
)

func main() {
	conn, err := sql.Open("postgres", "user=postgres password=postgres dbname=keivei port=5432 host=localhost sslmode=disable")
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close()

	db := db.New(conn)

	user, err := db.GetUserByUsername(context.Background(), "keivei")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(user)
}
