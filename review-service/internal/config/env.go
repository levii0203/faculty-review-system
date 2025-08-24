package config

import (
	"github.com/joho/godotenv"
)

func GetEnv() {
	e := godotenv.Load()
	if e!=nil {
		panic(e)
	}
}