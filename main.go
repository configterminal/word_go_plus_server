package main

import (
    "word_go_plus_server/internal/db"
    "word_go_plus_server/internal/router"
)

func main() {
    db.InitDB()
    r := router.SetupRouter()
    r.Run(":8080")
} 