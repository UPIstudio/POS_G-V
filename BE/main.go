package main

import (
	"github.com/gin-gonic/gin"
	"github.com/luthfi/Pos_G-V/config"
)

func main() {
	config.ConnectDB()

	r := gin.Default()
	r.Run(":8080")

}
