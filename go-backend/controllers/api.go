package controllers

import (
	"net/http"

	"go-backend/config"
	"go-backend/models"

	"github.com/gin-gonic/gin"
)

// --- Subjects ---

func GetSubjects(c *gin.Context) {
	var subjects []models.Subject
	if err := config.DB.Find(&subjects).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, subjects)
}

func CreateSubject(c *gin.Context) {
	var subject models.Subject
	if err := c.ShouldBindJSON(&subject); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := config.DB.Create(&subject).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, subject)
}

// --- Classrooms ---

func GetClassrooms(c *gin.Context) {
	var classrooms []models.Classrooms
	if err := config.DB.Preload("Subjects").Find(&classrooms).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, classrooms)
}

func GetClassroom(c *gin.Context) {
	id := c.Param("id")
	var classroom models.Classrooms
	if err := config.DB.Preload("Subjects").First(&classroom, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Classroom not found"})
		return
	}
	c.JSON(http.StatusOK, classroom)
}

// --- Clients (Students) ---

func GetClients(c *gin.Context) {
	var clients []models.Client
	if err := config.DB.Preload("Admin").Find(&clients).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, clients)
}

func GetClient(c *gin.Context) {
	id := c.Param("id")
	var client models.Client
	if err := config.DB.Preload("Admin").First(&client, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Client not found"})
		return
	}
	c.JSON(http.StatusOK, client)
}

// --- Staffs ---

func GetStaffs(c *gin.Context) {
	var staffs []models.Staff
	if err := config.DB.Preload("Admin").Find(&staffs).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, staffs)
}

// --- Teacher Allocations ---

func GetTeacherAllocations(c *gin.Context) {
	var allocations []models.TeacherAllocation
	if err := config.DB.Preload("Staff").Preload("Staff.Admin").Preload("Classroom").Preload("Subjects").Find(&allocations).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, allocations)
}

// --- Student Allocations ---

func GetStudentAllocations(c *gin.Context) {
	var allocations []models.StudentAllocation
	if err := config.DB.Preload("Student").Preload("Student.Admin").Preload("Classroom").Find(&allocations).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, allocations)
}

// --- Payments ---

func GetPayments(c *gin.Context) {
	var payments []models.Payments
	if err := config.DB.Preload("Student").Preload("Student.Admin").Preload("ClassPackage").Find(&payments).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, payments)
}

// --- Gallery ---

func GetGallery(c *gin.Context) {
	var items []models.Gallery
	if err := config.DB.Order("\"order\" ASC").Find(&items).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, items)
}

// --- Attendance ---

func GetAttendances(c *gin.Context) {
	var attendances []models.Attendance
	if err := config.DB.Preload("Student").Preload("Student.Admin").Preload("Teacher").Preload("Teacher.Admin").Preload("Classroom").Find(&attendances).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, attendances)
}
