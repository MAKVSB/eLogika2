package handlers

import (
	"elogika.vsb.cz/backend/auth"
	"elogika.vsb.cz/backend/initializers"
	authdtos "elogika.vsb.cz/backend/modules/auth/dtos"
	"elogika.vsb.cz/backend/modules/common"
	"elogika.vsb.cz/backend/modules/common/enums"
	"elogika.vsb.cz/backend/modules/emails/dtos"
	"elogika.vsb.cz/backend/repositories"
	"elogika.vsb.cz/backend/services"
	"elogika.vsb.cz/backend/utils"
	"github.com/gin-gonic/gin"
)

// @Description Sent email
type EmailGetByIdResponse struct {
	Data dtos.EmailMessageDTO `json:"data"`
}

// @Summary Get sent email by id
// @Tags Emails
// @Security ApiKeyAuth
// @Produce  json
// @Param courseId path int true "ID of the course"
// @Param emailId path int true "ID of the email"
// @Success 200 {object} SupportTicketGetByIdResponse "Successful operation"
// @Failure 400 {object} common.ErrorResponse "Invalid resource or patch"
// @Failure 403 {object} common.ErrorResponse "Permission or atuhentication errors"
// @Failure 422 {object} common.ErrorResponse "Data validation errors"
// @Failure 500 {object} common.ErrorResponse "Fatal failure"
// @Router /api/v2/emails/{courseId}/{emailId} [get]
func EmailGetByID(c *gin.Context, userData authdtos.LoggedUserDTO, userRole enums.CourseUserRoleEnum) *common.ErrorResponse {
	// Load request data
	err, params, _ := utils.GetRequestData[
		struct {
			CourseID *uint `uri:"courseId"`
			EmailID  uint  `uri:"emailId" binding:"required"`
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

	emailSrv := services.NewMailService(repositories.NewEmailRepository())
	email, err := emailSrv.GetSentEmail(initializers.DB, params.EmailID, params.CourseID, userData.ID, userRole, nil, true)
	if err != nil {
		return err
	}

	c.JSON(200, EmailGetByIdResponse{
		Data: dtos.EmailMessageDTO{}.From(email),
	})

	return nil
}
