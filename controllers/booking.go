package controllers

import (
	"net/http"
	"strconv"

	"github.com/Alyfaraj/travel-booking-with-golang/models"
	"github.com/gin-gonic/gin"
)

var bookings = []models.Booking{}
var bookingID = 1

func CreateBooking(c *gin.Context) {
	var body models.Booking
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// verify destination exists
	found := false
	for _, d := range destinations {
		if d.ID == body.DestinationID {
			found = true
			break
		}
	}
	if !found {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid destination"})
		return
	}

	body.ID = bookingID
	bookingID++
	bookings = append(bookings, body)
	c.JSON(http.StatusCreated, body)
}

func GetBookings(c *gin.Context) {
	c.JSON(http.StatusOK, bookings)
}

func GetBookingByID(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	for _, b := range bookings {
		if b.ID == id {
			c.JSON(http.StatusOK, b)
			return
		}
	}
	c.JSON(http.StatusNotFound, gin.H{"error": "booking not found"})
}