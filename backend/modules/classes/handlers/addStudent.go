package handlers

import (
	"elogika.vsb.cz/backend/auth"
	"elogika.vsb.cz/backend/initializers"
	authdtos "elogika.vsb.cz/backend/modules/auth/dtos"
	"elogika.vsb.cz/backend/modules/classes/dtos"
	"elogika.vsb.cz/backend/modules/common"
	"elogika.vsb.cz/backend/modules/common/enums"
	"elogika.vsb.cz/backend/repositories"
	"elogika.vsb.cz/backend/services"
	"elogika.vsb.cz/backend/utils"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// @Description Request to insert user into class as tutor
type AddStudentRequest struct {
	UserID uint `json:"userId" binding:"required"`
}

// @Description Updated list of students
type AddStudentResponse struct {
	Students []dtos.ClassUserDTO `json:"students"`
}

// @Summary Add student to class
// @Tags Classes
// @Security ApiKeyAuth
// @Accept  json
// @Produce  json
// @Param body body AddStudentRequest true "New data for class"
// @Success 200 {object} AddStudentResponse "Successful operation"
// @Failure 400 {object} common.ErrorResponse "Invalid resource or patch"
// @Failure 403 {object} common.ErrorResponse "Permission or atuhentication errors"
// @Failure 422 {object} common.ErrorResponse "Data validation errors"
// @Failure 500 {object} common.ErrorResponse "Fatal failure"
// @Router /api/v2/courses/{courseId}/classes/{classId}/students [post]
func AddStudent(c *gin.Context, userData authdtos.LoggedUserDTO, userRole enums.CourseUserRoleEnum) *common.ErrorResponse {
	// Load request data
	err, params, reqData := utils.GetRequestData[
		struct {
			CourseID uint `uri:"courseId" binding:"required"`
			ClassID  uint `uri:"classId" binding:"required"`
		},
		AddStudentRequest,
	](c)
	if err != nil {
		return err
	}

	// TODO validate from here

	// Check role validity
	if err := auth.GetClaimCourseRole(userData, params.CourseID, userRole); err != nil {
		return err
	}

	// If not admin or garant
	if userRole != enums.CourseUserRoleAdmin && userRole != enums.CourseUserRoleGarant {
		return &common.ErrorResponse{
			Code:    403,
			Message: "Not enough permissions",
		}
	}

	classRepo := repositories.NewClassRepository()
	classSrv := services.NewClassService(classRepo)

	err = utils.Transaction(initializers.DB, func(tx *gorm.DB) error {
		return classSrv.AddStudent(tx, params.CourseID, params.ClassID, reqData.UserID)
	})
	if err != nil {
		return err
	}

	classStudents, _, err := classRepo.ListClassStudents(initializers.DB, params.CourseID, params.ClassID, reqData.UserID, nil, true, nil)
	if err != nil {
		return err
	}

	// Convert to DTOs
	dtoList := make([]dtos.ClassUserDTO, len(classStudents))
	for i, c := range classStudents {
		dtoList[i] = dtos.ClassUserDTO{}.From(c)
	}

	c.JSON(200, AddStudentResponse{
		Students: dtoList,
	})
	return nil
}
