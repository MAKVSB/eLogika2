package handlers

import (
	"fmt"
	"strconv"

	"elogika.vsb.cz/backend/auth"
	"elogika.vsb.cz/backend/initializers"
	"elogika.vsb.cz/backend/models"
	authdtos "elogika.vsb.cz/backend/modules/auth/dtos"
	"elogika.vsb.cz/backend/modules/common"
	"elogika.vsb.cz/backend/modules/common/enums"
	"elogika.vsb.cz/backend/repositories"
	"elogika.vsb.cz/backend/services"
	"elogika.vsb.cz/backend/services/inbus"
	"elogika.vsb.cz/backend/utils"
	"github.com/gin-gonic/gin"
)

// @Description Updated list of tutors
type ClassImportClassesResponse struct {
	Success bool `json:"success"`
}

// @Summary Removes tutor from class
// @Tags Classes
// @Security ApiKeyAuth
// @Accept  json
// @Produce  json
// @Success 200 {object} ClassImportStudentsResponse "Successful operation"
// @Failure 400 {object} common.ErrorResponse "Invalid resource or patch"
// @Failure 403 {object} common.ErrorResponse "Permission or atuhentication errors"
// @Failure 422 {object} common.ErrorResponse "Data validation errors"
// @Failure 500 {object} common.ErrorResponse "Fatal failure"
// @Router /api/v2/courses/{courseId}/classes/import [post]
func ImportClasses(c *gin.Context, userData authdtos.LoggedUserDTO, userRole enums.CourseUserRoleEnum) *common.ErrorResponse {
	// Load request data
	err, params, _ := utils.GetRequestData[
		struct {
			CourseID uint `uri:"courseId" binding:"required"`
		},
		any,
	](c)
	if err != nil {
		return err
	}

	// TODO validate from here

	// Check role validity
	if err := auth.GetClaimCourseRole(userData, params.CourseID, userRole); err != nil {
		return err
	}
	if userRole != enums.CourseUserRoleAdmin && userRole != enums.CourseUserRoleGarant {
		return &common.ErrorResponse{
			Code:    403,
			Message: "Not enough permissions",
		}
	}

	courseService := services.NewCourseService(repositories.NewCourseRepository())
	course, err := courseService.GetCourseByID(initializers.DB, params.CourseID, userData.ID, userRole, nil, false, nil)
	if err != nil {
		return err
	}

	inbusClient := inbus.GetInbusClient()

	// Get set-up semester ID
	semester, err := inbusClient.GetSemesterFromDate(course.ImportOptions.Date)
	if err != nil {
		return err
	}

	// Get subject code
	subject, err := inbusClient.GetSubjectVersionFromcode(course.ImportOptions.Code)
	if err != nil {
		return err
	}

	// Get schedule activitity
	concreteActivities, err := inbusClient.GetConcreteActivities(subject.SubjectVersionId, &semester.SemesterId)
	if err != nil {
		return err
	}

	transaction := initializers.DB.Begin()

	// Already existing classes
	classRepo := repositories.ClassRepository{}
	existingClasses, _, err := classRepo.ListClasses(transaction, params.CourseID, userData.ID, nil, false, nil)
	if err != nil {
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

		if foundClass.ID == 0 {
			existingClasses = append(existingClasses, foundClass)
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
			{
				if err := transaction.
					Where("identity_provider_id = ?", teacherId).
					Find(&user).Error; err != nil {
					transaction.Rollback()
					return &common.ErrorResponse{
						Code:    500,
						Message: "Failed to load tutor user profile",
					}
				}
				if user.ID == 0 {
					// Create user
					inbusIdentity, err := inbusClient.GetUserIdentity(teacherId)
					if err != nil {
						return err
					}

					user.Version = user.Version + 1
					user.Username = inbusIdentity.Login
					user.DegreeBefore = inbusIdentity.DegreeBefore
					user.FirstName = inbusIdentity.FirstName
					user.FamilyName = inbusIdentity.SecondName
					user.DegreeAfter = inbusIdentity.DegreeAfter
					user.Email = inbusIdentity.Login + "@vsb.cz"
					user.IdentityProvider = enums.IdentityProviderVSB
					user.IdentityProviderID = strconv.Itoa(int(inbusIdentity.PersonId))
					user.Notification = models.UserNotification{
						Discord: models.NotificationDiscord{
							Level: models.NotificationLevel{
								Results:  false,
								Messages: false,
								Terms:    false,
							},
							UserID: "",
						},
						Email: models.NotificationEmail{
							Level: models.NotificationLevel{
								Results:  true,
								Messages: true,
								Terms:    true,
							},
						},
						Push: models.NotificationPush{
							Level: models.NotificationLevel{
								Results:  true,
								Messages: true,
								Terms:    true,
							},
						},
					}
					user.Type = enums.UserTypeNormal

					if err := transaction.
						Save(&user).Error; err != nil {
						transaction.Rollback()
						return &common.ErrorResponse{
							Code:    500,
							Message: "Failed to save new user",
						}
					}
				}
			}

			// Load CourseUser or create
			var courseUser models.CourseUser
			{
				if err := transaction.
					Where("course_id = ?", course.ID).
					Where("user_id = ?", user.ID).
					Find(&courseUser).Error; err != nil {
					transaction.Rollback()
					return &common.ErrorResponse{
						Code:    500,
						Message: "Failed to load tutor",
					}
				}

				if courseUser.ID == 0 {
					courseUser = models.CourseUser{
						CourseID:  course.ID,
						UserID:    user.ID,
						Roles:     []enums.CourseUserRoleEnum{enums.CourseUserRoleTutor},
						StudyForm: nil,
					}
				}

				if err := transaction.
					Save(&courseUser).Error; err != nil {
					transaction.Rollback()
					return &common.ErrorResponse{
						Code:    500,
						Message: "Failed to add tutor to course",
					}
				}
			}

			// Load ClassTutor or create
			{
				var classTutor models.ClassTutor
				if err := transaction.
					Where("class_id = ?", foundClass.ID).
					Where("user_id = ?", user.ID).
					Find(&classTutor).Error; err != nil {
					transaction.Rollback()
					return &common.ErrorResponse{
						Code:    500,
						Message: "Failed to load tutor from class",
					}
				}

				if classTutor.ID == 0 {
					classTutor = models.ClassTutor{
						UserID:  user.ID,
						ClassID: foundClass.ID,
					}
					if err := transaction.Save(&classTutor).Error; err != nil {
						transaction.Rollback()
						return &common.ErrorResponse{
							Code:    500,
							Message: "Failed to save tutor to class",
						}
					}
				}
			}
		}
	}

	// For each class import students
	existingClasses, _, err = classRepo.ListClasses(transaction, params.CourseID, userData.ID, nil, true, nil)
	if err != nil {
		return err
	}

	for _, class := range existingClasses {
		switch class.StudyForm {
		case enums.StudyFormFulltime:
			err = ImportByConcreteActivity(transaction, course, userRole, class)
			if err != nil {
				transaction.Rollback()
				return err
			}
		case enums.StudyFormCombined:
			err = ImportPartTimeStudents(transaction, course, userRole, class)
			if err != nil {
				transaction.Rollback()
				return err
			}
		default:
			panic(fmt.Sprintf("unexpected enums.ClassTypeEnum: %#v", class.Type))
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
		if class.StudyForm == studyForm {
			switch studyForm {
			case enums.StudyFormCombined:
				if class.Type == ctype {
					return class
				}
			case enums.StudyFormFulltime:
				if class.ImportOptions.Code == code && class.Type == ctype {
					return class
				}
			default:
				panic(fmt.Sprintf("unexpected enums.StudyFormEnum: %#v", studyForm))
			}
		}
	}
	return nil
}
