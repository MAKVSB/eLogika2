//go:build noswagger
// +build noswagger

package swagger

import "github.com/gin-gonic/gin"

func RegisterSwagger(r *gin.Engine) {
	// Does nothing in production. Mainly to lower executable size
}
