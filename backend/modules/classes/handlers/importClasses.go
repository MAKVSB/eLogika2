package handlers

import (
	"errors"
	"strconv"

	"elogika.vsb.cz/backend/app"
	"elogika.vsb.cz/backend/initializers"
	"elogika.vsb.cz/backend/models"
	authdtos "elogika.vsb.cz/backend/modules/auth/dtos"
	"elogika.vsb.cz/backend/modules/common"
	"elogika.vsb.cz/backend/modules/common/enums"
	"elogika.vsb.cz/backend/utils"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// @Description Updated list of tutors
type ClassImportClassesResponse struct {
	Success bool `json:"success"`
}

type ImportClassesRequest struct{}

// @Summary Removes tutor from class
// @Tags Classes
// @Security ApiKeyAuth
// @Accept  json
// @Produce  json
// @Param body body ImportClassesRequest true "Request parameters"
// @Success 200 {object} ClassImportStudentsResponse "Successful operation"
// @Failure 400 {object} common.ErrorResponse "Invalid resource or patch"
// @Failure 403 {object} common.ErrorResponse "Permission or atuhentication errors"
// @Failure 422 {object} common.ErrorResponse "Data validation errors"
// @Failure 500 {object} common.ErrorResponse "Fatal failure"
// @Router /api/v2/courses/{courseId}/classes/import [post]
func ImportClasses(app *app.App, c *gin.Context, userData authdtos.LoggedUserDTO, userRole enums.CourseUserRoleEnum) *common.ErrorResponse {
	// Load request data
	err, params, _ := utils.GetRequestData[
		struct {
			CourseID uint `uri:"courseId" binding:"required"`
		},
		ImportClassesRequest,
	](c)
	if err != nil {
		return err
	}

	// TODO validate from here
	if userRole != enums.CourseUserRoleAdmin && userRole != enums.CourseUserRoleGarant {
		return &common.ErrorResponse{
			Code:    403,
			Message: "Not enough permissions",
			Details: "Code: 24",
		}
	}

	course, err := app.CourseSrv.GetCourseByID(initializers.DB, params.CourseID, userData.ID, userRole, nil, false, nil)
	if err != nil {
		return err
	}

	// Get set-up semester ID
	semester, err := app.InbusSrv.GetSemesterFromDate(course.ImportOptions.Date)
	if err != nil {
		return err
	}

	// Get subject code
	subject, err := app.InbusSrv.GetSubjectVersionFromcode(course.ImportOptions.Code)
	if err != nil {
		return err
	}

	// Get schedule activitity
	concreteActivities, err := app.InbusSrv.GetConcreteActivities(subject.SubjectVersionId, &semester.SemesterId)
	if err != nil {
		return err
	}

	transaction := initializers.DB.Begin()

	// Already existing classes
	existingClasses, _, err := app.ClassRepo.ListClasses(transaction, params.CourseID, userData.ID, nil, false, nil)
	if err != nil {
		transaction.Rollback()
		return err
	}

	// Create or update classes
	for _, concreteActivity := range *concreteActivities {
		importCode := concreteActivity.ImportCode()
		ctype, form := concreteActivity.ClassType()
		day, _ := concreteActivity.Day()

		foundClass := GetClassIfExists(existingClasses, importCode, form, ctype)
		if foundClass == nil {
			foundClass = &models.Class{
				Version:      1,
				CourseID:     params.CourseID,
				StudentLimit: 40,
			}
			existingClasses = append(existingClasses, foundClass)
		}

		foundClass.Name = concreteActivity.ClassName()
		foundClass.Room = concreteActivity.RoomName()
		foundClass.Type = ctype
		foundClass.StudyForm = form
		foundClass.TimeFrom = concreteActivity.BeginTime[:5]
		foundClass.TimeTo = concreteActivity.EndTime[:5]
		foundClass.Day = day
		foundClass.WeekParity = concreteActivity.WeekParity()
		foundClass.ImportOptions = models.ClassImportOptions{
			Code: concreteActivity.ImportCode(),
		}

		if err := transaction.Save(&foundClass).Error; err != nil {
			transaction.Rollback()
			return &common.ErrorResponse{
				Code:    500,
				Message: "Failed to create or update class",
			}
		}

		// Sync tutors
		for _, teacherId := range concreteActivity.TeacherIds {
			// Load user or create
			var user models.User
			err := transaction.
				Where("identity_provider = ?", enums.IdentityProviderVSB).
				Where("identity_provider_id = ?", strconv.Itoa(int(teacherId))).
				First(&user).Error

			switch {
			case err == nil:
				// Existing user - nothing to update here, UpsertCourseUser/UpsertClassTutor below handle membership
			case errors.Is(err, gorm.ErrRecordNotFound):
				inbusIdentity, errResp := app.InbusSrv.GetUserIdentity(teacherId)
				if errResp != nil {
					transaction.Rollback()
					return errResp
				}

				user = models.User{
					Version:            1,
					Username:           inbusIdentity.Login,
					DegreeBefore:       inbusIdentity.DegreeBefore,
					FirstName:          inbusIdentity.FirstName,
					FamilyName:         inbusIdentity.SecondName,
					DegreeAfter:        inbusIdentity.DegreeAfter,
					Email:              inbusIdentity.Login + "@vsb.cz",
					IdentityProvider:   enums.IdentityProviderVSB,
					IdentityProviderID: strconv.Itoa(int(inbusIdentity.PersonId)),
					Notification:       models.DefaultNotificationSettings,
					Type:               enums.UserTypeNormal,
				}
				if err := transaction.Create(&user).Error; err != nil {
					transaction.Rollback()
					return &common.ErrorResponse{
						Code:    500,
						Message: "Failed to save new user",
					}
				}
			default:
				transaction.Rollback()
				return &common.ErrorResponse{
					Code:    500,
					Message: "Failed to load tutor user profile",
				}
			}

			// Add tutor role to the course, keeping any roles they already have
			if _, err := UpsertCourseUser(transaction, course.ID, user.ID, enums.CourseUserRoleTutor, nil); err != nil {
				transaction.Rollback()
				return err
			}

			// Add tutor to the class if not already a member
			if _, err := UpsertClassTutor(transaction, &user, foundClass); err != nil {
				transaction.Rollback()
				return err
			}
		}
	}

	// For each class import students
	existingClasses, _, err = app.ClassRepo.ListClasses(transaction, params.CourseID, userData.ID, nil, true, nil)
	if err != nil {
		transaction.Rollback()
		return err
	}

	for _, class := range existingClasses {
		if err := ImportClassStudents(app, transaction, course, class, false); err != nil {
			transaction.Rollback()
			return err
		}
	}

	if err := transaction.Commit().Error; err != nil {
		transaction.Rollback()
		return &common.ErrorResponse{
			Code:    500,
			Message: "Failed to commit changes",
		}
	}

	c.JSON(200, ClassImportStudentsResponse{
		Success: true,
	})
	return nil
}

func GetClassIfExists(classes []*models.Class, code string, studyForm enums.StudyFormEnum, ctype enums.ClassTypeEnum) *models.Class {
	for _, class := range classes {
		if class.ImportOptions.Code == code && class.StudyForm == studyForm && class.Type == ctype {
			return class
		}
	}
	return nil
}
