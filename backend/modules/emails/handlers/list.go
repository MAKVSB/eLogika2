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

type EmailListResponse struct {
	Items      []dtos.EmailMessageDTO `json:"items"`
	ItemsCount int64                  `json:"itemsCount"`
}

type EmailListRequest struct {
	common.SearchRequest
}

// @Summary List all emails sent by user
// @Tags Emails
// @Security ApiKeyAuth
// @Accept  json
// @Produce  json
// @Param courseId path int true "ID of the course (0 if global)"
// @Param body body EmailListRequest true "Ability to filter results"
// @Success 200 {object} EmailListResponse "Successful operation"
// @Failure 400 {object} common.ErrorResponse "Invalid resource or patch"
// @Failure 403 {object} common.ErrorResponse "Permission or atuhentication errors"
// @Failure 500 {object} common.ErrorResponse "Fatal failure"
// @Router /api/v2/emails/{courseId} [get]
func List(c *gin.Context, userData authdtos.LoggedUserDTO, userRole enums.CourseUserRoleEnum) *common.ErrorResponse {
	// Load request data
	err, params, _, searchParams := utils.GetRequestDataWithSearch[
		struct {
			CourseID *uint `uri:"courseId"`
		},
		any,
	](c, "search")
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
	emails, emailsCount, err := emailSrv.ListSentEmails(initializers.DB, params.CourseID, userData.ID, userRole, nil, false, searchParams)
	if err != nil {
		return err
	}

	dtoList := make([]dtos.EmailMessageDTO, len(emails))
	for i, q := range emails {
		dtoList[i] = dtos.EmailMessageDTO{}.From(q)
	}

	c.JSON(200, EmailListResponse{
		Items:      dtoList,
		ItemsCount: emailsCount,
	})

	return nil
}
