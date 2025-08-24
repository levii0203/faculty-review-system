package db

import (
	"context"
	"fmt"
	"log"
	"time"
	"os"

	"github.com/levii0203/faculty-review/review-service/internal/config"
	"github.com/jackc/pgx/v5"
)

type DB struct {
	Client *pgx.Conn
	db_uri string
}

func NewPgDB() *DB {
	config.GetEnv()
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
		CREATE TABLE IF NOT EXISTS faculties (
			id VARCHAR NOT NULL PRIMARY KEY
		);
		CREATE TABLE IF NOT EXISTS reviews (
			id UUID NOT NULL PRIMARY KEY,
			to_faculty VARCHAR NOT NULL REFERENCES faculties(id),
			from_user VARCHAR NOT NULL REFERENCES users(registration_number),
			message TEXT NOT NULL,
			course_id VARCHAR,
			likes INTEGER DEFAULT 0,
			comments INTEGER[],
			shared INTEGER DEFAULT 0,
			rating DOUBLE PRECISION,
			batch INTEGER,
			created_at TIMESTAMPTZ DEFAULT NOW()
		);
		CREATE TABLE IF NOT EXISTS likes (
			review_id UUID NOT NULL REFERENCES reviews(id),
			from_user VARCHAR NOT NULL REFERENCES users(registration_number)
		);
		`)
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