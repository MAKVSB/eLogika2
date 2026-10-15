package handlers

import (
	"elogika.vsb.cz/backend/app"
	"elogika.vsb.cz/backend/initializers"
	authdtos "elogika.vsb.cz/backend/modules/auth/dtos"
	"elogika.vsb.cz/backend/modules/common"
	"elogika.vsb.cz/backend/modules/common/enums"
	"elogika.vsb.cz/backend/modules/emails/dtos"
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
func List(app *app.App, c *gin.Context, userData authdtos.LoggedUserDTO, userRole enums.CourseUserRoleEnum) *common.ErrorResponse {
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
	if userRole == enums.CourseUserRoleStudent {
		return &common.ErrorResponse{
			Code:    403,
			Message: "Not enough permissions",
			Details: "Code: 61",
		}
	}

	emails, emailsCount, err := app.MailSrv.ListSentEmails(initializers.DB, params.CourseID, userData.ID, userRole, nil, false, searchParams)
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
