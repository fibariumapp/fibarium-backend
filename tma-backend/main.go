package main

import (
	"tma-backend/cmd"

	_ "github.com/jackc/pgx/v5/stdlib"
)

func main() {
	cmd.Execute()
}
