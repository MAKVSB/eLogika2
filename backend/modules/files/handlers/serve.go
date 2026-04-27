package handlers

import (
	"fmt"
	"path/filepath"
	"strings"

	"elogika.vsb.cz/backend/app"
	"elogika.vsb.cz/backend/initializers"
	"elogika.vsb.cz/backend/models"
	"elogika.vsb.cz/backend/modules/auth/tokens"
	"elogika.vsb.cz/backend/modules/common"
	"elogika.vsb.cz/backend/utils"
	"github.com/gin-gonic/gin"
)

// @Summary Gets a file
// @Tags Files
// @Security ApiKeyAuth
// @Param fileId path int true "ID of the requested file"
// @Failure 400 {object} common.ErrorResponse "Invalid resource or patch"
// @Failure 403 {object} common.ErrorResponse "Permission or atuhentication errors"
// @Failure 500 {object} common.ErrorResponse "Fatal failure"
// @Router /api/v2/courses/{courseId}/files/{fileId} [get]
func FileServe(app *app.App, c *gin.Context) *common.ErrorResponse {
	// Load request data
	err, params, _ := utils.GetRequestData[
		struct {
			CourseID *uint  `uri:"courseId"`
			FileID   string `uri:"fileId" binding:"required"`
		},
		any,
	](c)
	if err != nil {
		return err
	}
	var file models.File
	if err := initializers.DB.
		Where("stored_name = ?", params.FileID).
		First(&file).Error; err != nil {
		return &common.ErrorResponse{
			Code:    404,
			Message: "File not found",
		}
	}
	accessAllowed := false

	token := c.Query("token")
	if token != "" {
		accessAllowed = tokenValidation(token, file.ID)
	}
	if accessAllowed {
		c.Writer.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=\"%s\"", file.StoredName))
		filepath := filepath.Join(initializers.GlobalAppConfig.UPLOADS_DESTINATION, params.FileID)
		c.File(filepath)
		return nil
	} else {
		return &common.ErrorResponse{
			Code:    404,
			Message: "File not found",
		}
	}
}

func tokenValidation(token string, fileId uint) bool {
	// Token is assigned. Check validity and permission for specific file
	fileToken := &tokens.FileToken{}
	err := fileToken.Parse(strings.TrimPrefix(token, "f_"), false)
	if err != nil {
		return false
	}
	if fileToken.IsRevoked() {
		return false
	}
	utils.DebugPrintJSON(fileToken)
	matched := false
	for _, allowedFileId := range fileToken.Files {
		if allowedFileId == fileId {
			matched = true
			break
		}
	}
	if !matched {
		return false
	}
	return true
}
