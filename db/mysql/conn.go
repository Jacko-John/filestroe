package mysql

import (
	"database/sql"
	"fmt"

	_ "github.com/go-sql-driver/mysql"
)

var db *sql.DB

func init() {
	var err error
	db, err = sql.Open("mysql", "root:123456@tcp(127.0.0.1:3306)/filestore?charset=utf8")
	if err != nil {
		panic(err)
	}
	db.SetMaxOpenConns(1024)
	db.SetMaxIdleConns(32)
	err = db.Ping()
	if err != nil {
		panic(err)
	}
	fmt.Println("mysql connect success")
}

func GetDB() *sql.DB {
	return db
}

func CloseDB() {
	db.Close()
	// fmt.Println("mysql close success")
}
