package handlers

import (
	"elogika.vsb.cz/backend/auth"
	"elogika.vsb.cz/backend/initializers"
	authdtos "elogika.vsb.cz/backend/modules/auth/dtos"
	"elogika.vsb.cz/backend/modules/common"
	"elogika.vsb.cz/backend/modules/common/enums"
	"elogika.vsb.cz/backend/modules/emails/dtos"
	"elogika.vsb.cz/backend/utils"
	"github.com/gin-gonic/gin"
)

type EmailCreatorResponse struct {
	Courses []dtos.EmailCourseDTO `json:"courses,omitempty"`
	Classes []dtos.EmailClassDTO  `json:"classes,omitempty"`
}

// @Summary Get data required to load UI
// @Tags Emails
// @Security ApiKeyAuth
// @Produce  json
// @Param courseId path int false "ID of the course"
// @Success 200 {object} EmailCreatorResponse "Successful operation"
// @Failure 400 {object} common.ErrorResponse "Invalid resource or patch"
// @Failure 403 {object} common.ErrorResponse "Permission or atuhentication errors"
// @Failure 422 {object} common.ErrorResponse "Data validation errors"
// @Failure 500 {object} common.ErrorResponse "Fatal failure"
// @Router /api/v2/emails/{courseId} [get]
func Creator(c *gin.Context, userData authdtos.LoggedUserDTO, userRole enums.CourseUserRoleEnum) *common.ErrorResponse {
	// Load request data
	err, params, _ := utils.GetRequestData[
		struct {
			CourseID *uint `uri:"courseId"`
		},
		any,
	](c)
	if err != nil {
		return err
	}
	if *params.CourseID == 0 {
		params.CourseID = nil
	}

	// TODO validate from here

	// Check role validity
	if params.CourseID == nil {
		if userData.Type != enums.UserTypeAdmin {
			return &common.ErrorResponse{
				Code:    403,
				Message: "Not enough permissions",
			}
		}
	} else {
		if err := auth.GetClaimCourseRole(userData, *params.CourseID, userRole); err != nil {
			return err
		}
	}

	if userRole == enums.CourseUserRoleStudent {
		return &common.ErrorResponse{
			Code:    403,
			Message: "Not enough permissions",
		}
	}

	var courses []dtos.EmailCourseDTO
	var classes []dtos.EmailClassDTO

	if params.CourseID == nil {
		if userRole != enums.CourseUserRoleAdmin {
			return &common.ErrorResponse{
				Code:    403,
				Message: "Not enough permissions",
			}
		}

		if err := initializers.DB.Find(&courses).Error; err != nil {
			return &common.ErrorResponse{
				Code:    403,
				Message: "Failed to list courses",
			}
		}
	} else {
		if err := initializers.DB.First(&courses, params.CourseID).Error; err != nil {
			return &common.ErrorResponse{
				Code:    403,
				Message: "Failed to list courses",
			}
		}
		if err := initializers.DB.Where("course_id = ?", params.CourseID).Find(&classes).Error; err != nil {
			return &common.ErrorResponse{
				Code:    403,
				Message: "Failed to list classes",
			}
		}
	}

	c.JSON(200, EmailCreatorResponse{
		Courses: courses,
		Classes: classes,
	})

	return nil
}
