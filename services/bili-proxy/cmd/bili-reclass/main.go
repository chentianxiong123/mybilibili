package main

import (
	"database/sql"
	"fmt"
	"mybilibili/bili-proxy/internal/importer"

	_ "github.com/lib/pq"
)

func main() {
	db, err := sql.Open("postgres", "postgres://postgres:postgres@localhost:5432/mybilibili?sslmode=disable")
	if err != nil {
		panic(err)
	}
	defer db.Close()
	n, err := importer.New(db, importer.Config{}).ReclassifyAll()
	if err != nil {
		panic(err)
	}
	fmt.Printf("reclassified non-tech: %d\n", n)
}
