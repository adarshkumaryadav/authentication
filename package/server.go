package server

import (
	"net/http"
	"strconv"
	"sync"

	"github.com/gin-gonic/gin"
)

/////////////////////////////////////
// 1. Data Model - Student
/////////////////////////////////////

// Student represents the structure of our student record.
// In real-world applications, this model would be defined in a separate file/package (like models/student.go)
// and likely linked to a database table.

type Student struct {
	Id    int    `json:"id"`
	Name  string `json:"name"`
	Grade string `json:"grade"`
	Age   int    `json:"age"`
}

//////////////////////////////////////////////////////
// 2. In-Memory Store - Temporary Data Storage
//////////////////////////////////////////////////////

// For learning/demo purposes, we're storing data in memory using a map.
// This means all student data will be lost when the app restarts.
// ✅ Beginner Use Case: Simple to set up, easy to test logic
// ❌ Not for Production: You would use a real **database** in industry (e.g., PostgreSQL, MySQL, MongoDB).

var (
	Memory = make(map[int]Student)
	NextID = 1
	mu     sync.Mutex
)

//////////////////////////////////////////////////////
// 3. Basic Authentication Setup
//////////////////////////////////////////////////////

// We are using Gin's built-in BasicAuth middleware for simple authentication.
// ✅ Good for quick prototyping.
// ❌ Not secure or scalable for production. In a real-world system, you’d use:
//    - JWT (JSON Web Tokens)
//    - OAuth2 (Google, GitHub login)
//    - Session management

var authAccount = gin.Accounts{
	"admin": "password",
}

// ////////////////////////////////////////////////////
// 4. Start - Server Initialization & Route Setup
// ////////////////////////////////////////////////////
func Start() {
	// Create a new Gin router with default middleware:
	// - Logger: logs incoming HTTP requests
	// - Recovery: handles panics and returns 500 error
	router := gin.Default()
	// 🛠️ Industry Tip:
	// In a large app, you'd customize the router, use your own logging config,
	// CORS policies, metrics, etc. and set up the router in a separate "routes" file or folder.

	// Protect all routes using BasicAuth middleware
	auth := router.Group("/", gin.BasicAuth(authAccount))

	// Define routes for CRUD operations
	auth.GET("/students", getStudents)
	auth.GET("/students/:id", getStudent)
	auth.POST("/students", createStudent)
	auth.PUT("/students/:id", updateStudent)
	auth.PATCH("/students/:id", patchStudent)
	auth.DELETE("/students/:id", deleteStudent)

	// Start the server on port 8080
	// In production, you might get the port from environment variables or config files.
	router.Run(":8080")

}

//////////////////////////////////////////////////////
// 5. Handlers - CRUD Operations
//////////////////////////////////////////////////////

// GET /students - return all students
func getStudents(c *gin.Context) {
	mu.Lock()
	defer mu.Unlock()

	// Convert map values to a slice for JSON response
	result := make([]Student, 0, len(Memory))
	for _, v := range Memory {
		result = append(result, v)
	}
	c.JSON(http.StatusOK, result)
}

// GET /students/:id - return one student by ID
func getStudent(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID"})
		return
	}
	mu.Lock()
	defer mu.Unlock()
	student, exists := Memory[id]
	if !exists {
		c.JSON(http.StatusNotFound, gin.H{"error": "Student not found"})
		return
	}

	c.JSON(http.StatusOK, student)
}

// POST /students - create a new student
func createStudent(c *gin.Context) {
	var newStudent Student
	// Parse and validate the JSON body
	if err := c.ShouldBindJSON(&newStudent); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	mu.Lock()
	defer mu.Unlock()

	// Assign an auto-incremented ID
	newStudent.Id = NextID
	NextID++
	Memory[newStudent.Id] = newStudent

	c.JSON(http.StatusCreated, newStudent)
}

// PUT /students/:id - replace an entire student record
func updateStudent(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID"})
		return
	}

	var updated Student
	if err := c.ShouldBindJSON(&updated); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	mu.Lock()
	defer mu.Unlock()

	_, exists := Memory[id]
	if !exists {
		c.JSON(http.StatusNotFound, gin.H{"error": "Student not found"})
		return
	}

	updated.Id = id // Ensure the ID remains the same
	Memory[id] = updated

	c.JSON(http.StatusOK, updated)
}

// PATCH /students/:id - update partial fields of a student
func patchStudent(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID"})
		return
	}

	var patchData map[string]interface{}
	if err := c.ShouldBindJSON(&patchData); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	mu.Lock()
	defer mu.Unlock()

	student, exists := Memory[id]
	if !exists {
		c.JSON(http.StatusNotFound, gin.H{"error": "Student not found"})
		return
	}

	// Update only the fields provided in the patch
	if name, ok := patchData["name"].(string); ok {
		student.Name = name
	}
	if age, ok := patchData["age"].(float64); ok {
		student.Age = int(age)
	}
	if grade, ok := patchData["grade"].(string); ok {
		student.Grade = grade
	}

	Memory[id] = student
	c.JSON(http.StatusOK, student)
}

// DELETE /students/:id - remove a student
func deleteStudent(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID"})
		return
	}

	mu.Lock()
	defer mu.Unlock()

	_, exists := Memory[id]
	if !exists {
		c.JSON(http.StatusNotFound, gin.H{"error": "Student not found"})
		return
	}

	delete(Memory, id)
	c.Status(http.StatusNoContent) // 204 No Content (success, no response body)
}
