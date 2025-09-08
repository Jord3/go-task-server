package main

import (
	"example/task-server/event"
	"example/task-server/task"

	"github.com/gin-gonic/gin"
)

func main() {
	store := task.TaskStoreWithContent()

	taskController := task.NewTaskController(store)

	r := gin.New()
	r.Use(gin.Logger(), gin.Recovery())

	v1 := r.Group("/api/v1")

	// add referenct to task-controller
	v1.GET("/tasks", taskController.List)
	v1.GET("/tasks/:id", taskController.GetById)
	v1.POST("/tasks", taskController.CreateTask)
	v1.POST("/tasks/:id/complete", taskController.CompleteTask)

	// mock should be an other service
	eventController := event.NewEventController()
	v1.POST("/events", eventController.HandleEvent)

	_ = r.Run(":8080")
}
