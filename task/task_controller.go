package task

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"example/task-server/utils"
)

// Request Objekt for deserialisation
type CreateTaskReq struct {
	Title       string `json:"title" binding:"required,min=1"`
	Description string `json:"description"`
}

type TaskController struct {
	store       TaskStore
	taskService TaskService
}

func NewTaskController(store TaskStore) *TaskController {
	return &TaskController{
		store:       store,
		taskService: *NewTaskService(store),
	}
}

func (c *TaskController) List(ctx *gin.Context) {
	items, _ := c.store.ListTasks()
	ctx.JSON(http.StatusOK, items)
}

func (c *TaskController) GetById(ctx *gin.Context) {
	id := ctx.Param("id")
	t, err := c.store.GetTask(id)
	if err != nil {
		if err == utils.ErrNotFound {
			ctx.JSON(http.StatusNotFound, gin.H{"error": "task not found"})
			return
		}
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get task"})
		return
	}
	ctx.JSON(http.StatusOK, t)
}

func (c *TaskController) CompleteTask(ctx *gin.Context) {
	id := ctx.Param("id")
	t, err := c.taskService.Complete(id)

	switch {
	case errors.Is(err, ErrTaskNotFound):
		ctx.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	case errors.Is(err, ErrTaskAlreadyClosed):
		ctx.JSON(http.StatusConflict, gin.H{"error": err.Error()})
		return
	case err != nil:
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, t)
}

func (c *TaskController) CreateTask(ctx *gin.Context) {
	var req CreateTaskReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	t, err := c.store.CreateTask(req.Title, req.Description)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create task"})
		return
	}
	ctx.JSON(http.StatusCreated, t)
}
