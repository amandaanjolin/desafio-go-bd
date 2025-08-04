package test

import (
	"database/sql"
	"sync"

	"github.com/DATA-DOG/go-txdb"
	"github.com/go-sql-driver/mysql"
	_ "github.com/go-sql-driver/mysql"
)

var (
	db       *sql.DB
	register sync.Once
)

func SetupTestDB() (*sql.DB, error) {
	register.Do(func() {
		cfg := mysql.Config{
			User:   "root",
			Passwd: "",
			Net:    "tcp",
			Addr:   "localhost:3306",
			DBName: "fantasy_products_test",
		}
		txdb.Register("txdb", "mysql", cfg.FormatDSN())
	})

	conn, err := sql.Open("txdb", "identifier")
	if err != nil {
		return nil, err
	}

	db = conn
	return db, nil
}

func GetDB() *sql.DB {
	return db
}
