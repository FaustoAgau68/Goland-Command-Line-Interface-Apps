// test_env.go
package main

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		fmt.Println("Gagal load .env:", err)
		return
	}
	fmt.Println("DB_USER:", os.Getenv("DB_USER"))
}
