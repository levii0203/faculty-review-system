package db

import (
	"context"
	"fmt"
	"log"
	"time"
	"os"

	"github.com/levii0203/faculty-review/user-service/internal/config"
	"github.com/jackc/pgx/v5"
)

type DB struct {
	Client *pgx.Conn
	db_uri string
}

func NewPgDB() *DB {
	config.LoadEnv() 
	return &DB{
		Client:nil,
		db_uri: os.Getenv("DB_URI"),
	}
}

func (d *DB) CreateNewClient()  {
	ctx,cancel := context.WithTimeout(context.Background(),10*time.Second)
	defer cancel()

	if d.db_uri=="" {
		err := fmt.Errorf("database uri not set")
		log.Fatal(err)
	}

	conn,err := pgx.Connect(ctx,d.db_uri)
	if err!=nil {
		log.Fatalf("An error occurred: %s",err.Error())
	}
	d.Client = conn
}

func (d *DB) Initialize() {
	if d.Client==nil {
		log.Panicln("PostgresClient not set")
		return
	}
	ctx,cancel := context.WithTimeout(context.Background(),10*time.Second)
	defer cancel()

	_,err := d.Client.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS reviews (
			registration_number TEXT PRIMARY KEY,
			username TEXT,
			email TEXT NOT NULL,
			password TEXT NOT NULL, 
			avatar_url TEXT,
			batch INT NOT NULL,
			sem INT NOT NULL,
			phone_number TEXT,
			selected_faculties VARCHAR[] DEFAULT '{}',
			saved_faculties VARCHAR[] DEFAULT '{}',
			starred_faculties VARCHAR[] DEFAULT '{}',
			saved_chats UUID[] DEFAULT '{}',
			taken_subjects TEXT[] DEFAULT '{}',
			bio TEXT,
			created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
			updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
		);`)
		if err!=nil {
			log.Panic(err)
			return
		}
}

func (d *DB) Ping() {
	ctx,cancel := context.WithTimeout(context.Background(),10*time.Second)
	defer cancel()

	err := d.Client.Ping(ctx)
	if err!=nil {
		panic(err)
	}
}

func (d *DB) Close()  {
	ctx, cancel := context.WithTimeout(context.Background(),5*time.Second)
	defer cancel()

	err:=d.Client.Close(ctx)
	if err!=nil {
		panic(err)
	}
	d.Client = nil
}