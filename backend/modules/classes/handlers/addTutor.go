package handlers

import (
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
type AddTutorRequest struct {
	UserID uint `json:"userId" binding:"required"`
}

// @Description Updated list of tutors
type AddTutorResponse struct {
	Tutors []dtos.ClassUserDTO `json:"tutors"`
}

// @Summary Add tutor to class
// @Tags Classes
// @Security ApiKeyAuth
// @Accept  json
// @Produce  json
// @Param body body AddTutorRequest true "New data for class"
// @Success 200 {object} AddTutorResponse "Successful operation"
// @Failure 400 {object} common.ErrorResponse "Invalid resource or patch"
// @Failure 403 {object} common.ErrorResponse "Permission or atuhentication errors"
// @Failure 422 {object} common.ErrorResponse "Data validation errors"
// @Failure 500 {object} common.ErrorResponse "Fatal failure"
// @Router /api/v2/courses/{courseId}/classes/{classId}/tutors [post]
func AddTutor(c *gin.Context, userData authdtos.LoggedUserDTO, userRole enums.CourseUserRoleEnum) *common.ErrorResponse {
	// Load request data
	err, params, reqData := utils.GetRequestData[
		struct {
			CourseID uint `uri:"courseId" binding:"required"`
			ClassID  uint `uri:"classId" binding:"required"`
		},
		AddTutorRequest,
	](c)
	if err != nil {
		return err
	}

	// TODO validate from here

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
		return classSrv.AddTutor(tx, params.CourseID, params.ClassID, reqData.UserID)
	})
	if err != nil {
		return err
	}

	classTutors, _, err := classRepo.ListClassTutors(initializers.DB, params.CourseID, params.ClassID, userData.ID, nil, true, nil)
	if err != nil {
		return err
	}

	// Convert to DTOs
	dtoList := make([]dtos.ClassUserDTO, len(classTutors))
	for i, c := range classTutors {
		dtoList[i] = dtos.ClassUserDTO{}.From(c)
	}

	c.JSON(200, AddTutorResponse{
		Tutors: dtoList,
	})
	return nil
}
