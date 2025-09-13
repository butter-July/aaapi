package config

import (
	"database/sql"
	"fmt"

	_ "github.com/mattn/go-sqlite3"
)

func DatabaseInit() (*sql.DB, error) {

	db, err := sql.Open("sqlite3", "/home/butter-july/GolandProjects/aaapi/identifier.sqlite") //link database
	if err != nil {
		fmt.Println(11)
		panic(err)
	}
	err = db.Ping()
	if err != nil {
		panic(err)
	}
	fmt.Println("connect database success")
	return db, nil
}
