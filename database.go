package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"
)

var DB *pgxpool.Pool

func InitDB() {
	var err error
	connStr:=os.Getenv("DATABASE_URL")
	if connStr==""{
		log.Fatal("DATABASE_URL not found")
	}

	DB, err = pgxpool.New(context.Background(), connStr)
	if err!=nil{
		log.Fatal("Error creating pool:", err)
	}
	if err=DB.Ping(context.Background()) ;err!=nil{
		log.Fatal("Error pinging database:", err)
	}
	fmt.Println("Database connected successfully")
	createTable()
}

func createTable(){
	query:=`CREATE TABLE IF NOT EXISTS posts (
		id SERIAL PRIMARY KEY,
		username VARCHAR(50) NOT NULL,
		email VARCHAR(50) NOT NULL,
		password VARCHAR(50) NOT NULL
	)`
	_,err:=DB.Exec(context.Background(),query)
	if err!=nil{
		log.Fatal("Error creating table:", err)
	}
	fmt.Println("Table created successfully")
}
