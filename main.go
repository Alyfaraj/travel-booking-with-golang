package main

import (
	"github.com/Alyfaraj/travel-booking-with-golang/routes"
	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()
	routes.RegisterRoutes(r)
	r.Run(":8080") // listen and serve on 0.0.0.0:8080
}