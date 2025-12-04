package routes

import (
	"github.com/Alyfaraj/travel-booking-with-golang/controllers"
	"github.com/gin-gonic/gin"
)

func RegisterRoutes(r *gin.Engine) {
	api := r.Group("/api")

	// destinations
	api.GET("/destinations", controllers.GetDestinations)
	api.POST("/destinations", controllers.CreateDestination)
	api.GET("/destinations/:id", controllers.GetDestinationByID)

	// bookings
	api.POST("/bookings", controllers.CreateBooking)
	api.GET("/bookings", controllers.GetBookings)
	api.GET("/bookings/:id", controllers.GetBookingByID)
}