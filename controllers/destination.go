package controllers

import (
	"net/http"
	"strconv"

	"github.com/Alyfaraj/travel-booking-with-golang/models"
	"github.com/gin-gonic/gin"
)

var destinations = []models.Destination{}
var destinationID = 1

func GetDestinations(c *gin.Context) {
	c.JSON(http.StatusOK, destinations)
}

func CreateDestination(c *gin.Context) {
	var body models.Destination
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	body.ID = destinationID
	destinationID++
	destinations = append(destinations, body)
	c.JSON(http.StatusCreated, body)
}

func GetDestinationByID(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	for _, d := range destinations {
		if d.ID == id {
			c.JSON(http.StatusOK, d)
			return
		}
	}
	c.JSON(http.StatusNotFound, gin.H{"error": "Destination not found"})
}