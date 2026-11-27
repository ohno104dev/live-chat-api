package httperror

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

const (
	errorTypeUsernameValidation = "USERNAME_VALIDATION_ERROR"
	errorTypeUsernameTaken      = "USERNAME_TAKEN"
)

func InternalServerError(c *gin.Context) {
	c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{
		"error": "internal server error",
	})
}

func BadRequest(c *gin.Context) {
	c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{
		"error": "invalid request format or fields",
	})
}

func UsernameValidationFailed(c *gin.Context, errMsg string) {
	c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{
		"type":  errorTypeUsernameValidation,
		"error": errMsg,
	})
}

func UsernameTaken(c *gin.Context) {
	c.AbortWithStatusJSON(http.StatusConflict, gin.H{
		"type":  errorTypeUsernameTaken,
		"error": "username is already in use",
	})
}
