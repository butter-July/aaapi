package config

import (
	"database/sql"
	"fmt"

	_ "github.com/mattn/go-sqlite3"
)

var DB *sql.DB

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
	/*var err error
	DB, err = sql.Open("sqlite3", "./identifier.sqlite")
	if err != nil {
		log.Fatal(err)
	}
	DB.SetMaxOpenConns(1)
	err = DB.Ping()
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("connect database success")
	*/
}
