package utils

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

// creates pointer to Time field nullable in Kotlin..
func PtrTime(t time.Time) *time.Time { return &t }

var ErrNotFound = gin.Error{Err: http.ErrMissingFile}
