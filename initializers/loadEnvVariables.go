package initializers

import (
	"log"

	"github.com/joho/godotenv"
)

func Load_env_variables() {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Fatal error occured during oading env variables")
	}
}
