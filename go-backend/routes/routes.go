package routes

import (
	"go-backend/controllers"
	"go-backend/middlewares"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(r *gin.Engine) {
	// Public routes
	r.POST("/api/login/", controllers.Login)
	r.POST("/api/obtain-token/", controllers.Login) // Alias for JWT obtain

	api := r.Group("/api")
	api.Use(middlewares.AuthMiddleware())
	{
		// Admin Routes
		admin := api.Group("/admin")
		{
			// Subjects
			admin.GET("/subject/", controllers.GetSubjects)
			admin.POST("/subject/input/", controllers.CreateSubject)

			// Classrooms
			admin.GET("/classrooms/", controllers.GetClassrooms)
			admin.GET("/classroom/:id/", controllers.GetClassroom)

			// Clients
			admin.GET("/clients/", controllers.GetClients)
			admin.GET("/client/:id/", controllers.GetClient)

			// Staffs
			admin.GET("/staffs/", controllers.GetStaffs)

			// Allocations
			admin.GET("/teacher_allocations/", controllers.GetTeacherAllocations)
			admin.GET("/student_allocations/", controllers.GetStudentAllocations)

			// Payments
			admin.GET("/payments/", controllers.GetPayments)

			// Gallery
			admin.GET("/gallery/", controllers.GetGallery)
		}

		// Teacher Routes
		teacher := api.Group("/teacher")
		{
			teacher.GET("/attendance/all/", controllers.GetAttendances)
			// Add more specific teacher endpoints here mapped to Python teacher_urls
		}
	}
}
