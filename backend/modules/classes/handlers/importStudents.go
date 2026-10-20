package handlers

import (
	"errors"
	"fmt"
	"strconv"
	"strings"

	"elogika.vsb.cz/backend/app"
	"elogika.vsb.cz/backend/initializers"
	"elogika.vsb.cz/backend/models"
	authdtos "elogika.vsb.cz/backend/modules/auth/dtos"
	"elogika.vsb.cz/backend/modules/common"
	"elogika.vsb.cz/backend/modules/common/enums"
	"elogika.vsb.cz/backend/services/inbus"
	"elogika.vsb.cz/backend/utils"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// @Description Updated list of tutors
type ClassImportStudentsResponse struct {
	Success bool `json:"success"`
}

type ImportClassStudentsRequest struct{}

// @Summary Removes tutor from class
// @Tags Classes
// @Security ApiKeyAuth
// @Accept  json
// @Produce  json
// @Param body body ImportClassStudentsRequest true "Request parameters"
// @Success 200 {object} ClassImportStudentsResponse "Successful operation"
// @Failure 400 {object} common.ErrorResponse "Invalid resource or patch"
// @Failure 403 {object} common.ErrorResponse "Permission or atuhentication errors"
// @Failure 422 {object} common.ErrorResponse "Data validation errors"
// @Failure 500 {object} common.ErrorResponse "Fatal failure"
// @Router /api/v2/courses/{courseId}/classes/{classId}/students/import [post]
func ImportStudents(app *app.App, c *gin.Context, userData authdtos.LoggedUserDTO, userRole enums.CourseUserRoleEnum) *common.ErrorResponse {
	// Load request data
	err, params, _ := utils.GetRequestData[
		struct {
			CourseID uint `uri:"courseId" binding:"required"`
			ClassID  uint `uri:"classId"  binding:"required"`
		},
		ImportClassStudentsRequest,
	](c)
	if err != nil {
		return err
	}

	// TODO validate from here
	if userRole != enums.CourseUserRoleAdmin && userRole != enums.CourseUserRoleGarant {
		return &common.ErrorResponse{
			Code:    403,
			Message: "Not enough permissions",
			Details: "Code: 31",
		}
	}

	course, err := app.CourseSrv.GetCourseByID(initializers.DB, params.CourseID, userData.ID, userRole, nil, false, nil)
	if err != nil {
		return err
	}

	class, err := app.ClassSrv.GetClassByID(initializers.DB, params.CourseID, params.ClassID, userData.ID, userRole, nil, false, nil)
	if err != nil {
		return err
	}

	if err := utils.Transaction(initializers.DB, func(tx *gorm.DB) error {
		return ImportClassStudents(app, tx, course, class)
	}); err != nil {
		return err
	}

	c.JSON(200, ClassImportStudentsResponse{
		Success: true,
	})
	return nil
}

func ResolveConcreteActivity(concreteActivities []*inbus.ConcreteActivity, class *models.Class) (*inbus.ConcreteActivity, *common.ErrorResponse) {
	if class.ImportOptions.Code != "" {
		for _, concreteActivity := range concreteActivities {
			if concreteActivity.ImportCode() == class.ImportOptions.Code {
				return concreteActivity, nil
			}
		}
	}

	return GetMatchingActivity(concreteActivities, class)
}

func ImportClassStudents(app *app.App, dbRef *gorm.DB, course *models.Course, class *models.Class) *common.ErrorResponse {
	switch class.StudyForm {
	case enums.StudyFormFulltime:
		return ImportByConcreteActivity(app, dbRef, course, class)
	case enums.StudyFormCombined:
		return ImportPartTimeStudents(app, dbRef, course, class)
	default:
		panic(fmt.Sprintf("unexpected enums.StudyFormEnum: %#v", class.StudyForm))
	}
}

func ImportByConcreteActivity(app *app.App, dbRef *gorm.DB, course *models.Course, class *models.Class) *common.ErrorResponse {
	var courseClasses []*models.Class
	if err := dbRef.
		Where("course_id = ?", course.ID).
		Where("type != ?", enums.ClassTypeP).
		Where("id != ?", class.ID).
		Find(&courseClasses).
		Error; err != nil {
		return &common.ErrorResponse{
			Code:    500,
			Message: "Failed to list classes (1)",
		}
	}

	courseClassesIDs := make([]uint, 0, len(courseClasses))
	for _, courseClass := range courseClasses {
		courseClassesIDs = append(courseClassesIDs, courseClass.ID)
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

	// Get schedule activities
	concreteActivities, err := app.InbusSrv.GetConcreteActivities(subject.SubjectVersionId, &semester.SemesterId)
	if err != nil {
		return err
	}
	if concreteActivities == nil || len(*concreteActivities) == 0 {
		return &common.ErrorResponse{
			Code:    0,
			Message: "Failed load information from inbus",
			Details: "Schedule is missing",
		}
	}

	concreteActivity, err := ResolveConcreteActivity(*concreteActivities, class)
	if err != nil {
		return err
	}

	if class.ImportOptions.Code != concreteActivity.ImportCode() {
		class.ImportOptions.Code = concreteActivity.ImportCode()
		if err := dbRef.Save(class).Error; err != nil {
			return &common.ErrorResponse{
				Code:    500,
				Message: "Failed to link class to schedule item",
			}
		}
	}

	concreteActivityStudents, err := app.InbusSrv.GetConcreteActivityStudents(concreteActivity.ConcreteActivityId)
	if err != nil {
		return &common.ErrorResponse{
			Code:    409,
			Message: "Failed to get students assigned to schedule item",
		}
	}

	for _, activityStudent := range *concreteActivityStudents {
		// If user does not exist in the entire system, create. If it does, update
		user, err := UpsertUser(dbRef, activityStudent)
		if err != nil {
			return err
		}

		// Check if user is already in the course. If not add
		_, err = UpsertCourseUser(dbRef, course.ID, user.ID, enums.CourseUserRoleStudent, studyFormFromCode(activityStudent.StudyFormCode))
		if err != nil {
			return err
		}

		// Check if user is already in the class. If not, add him and remove him from any other class of the same type
		_, err = UpsertClassStudent(dbRef, user, courseClassesIDs, class)
		if err != nil {
			return err
		}
	}
	return nil
}

func ImportPartTimeStudents(app *app.App, dbRef *gorm.DB, course *models.Course, class *models.Class) *common.ErrorResponse {
	var courseClasses []*models.Class
	if err := dbRef.
		Where("course_id = ?", course.ID).
		Where("type != ?", enums.ClassTypeP).
		Where("study_form = ?", enums.StudyFormCombined).
		Where("id != ?", class.ID).
		Find(&courseClasses).
		Error; err != nil {
		return &common.ErrorResponse{
			Code:    500,
			Message: "Failed to list classes (2)",
			Details: err.Error(),
		}
	}

	courseClassesIDs := make([]uint, 0, len(courseClasses))
	for _, courseClass := range courseClasses {
		courseClassesIDs = append(courseClassesIDs, courseClass.ID)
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

	subjectVersionStudents, err := app.InbusSrv.GetSubjectVersionStudents(subject.SubjectVersionId, semester.SemesterId)
	if err != nil {
		return err
	}

	for _, courseStudent := range *subjectVersionStudents {
		if courseStudent.StudyFormCode != "K" {
			continue
		}
		// If user does not exist in the entire system, create. If it does, update
		user, err := UpsertUser(dbRef, courseStudent)
		if err != nil {
			return err
		}

		// Check if user is already in the course. If not add
		_, err = UpsertCourseUser(dbRef, course.ID, user.ID, enums.CourseUserRoleStudent, studyFormFromCode(courseStudent.StudyFormCode))
		if err != nil {
			return err
		}

		// Check if user is already in the class. If not, add him and remove him from any other class of the same type
		_, err = UpsertClassStudent(dbRef, user, courseClassesIDs, class)
		if err != nil {
			return err
		}
	}

	return nil
}

func UpsertUser(dbRef *gorm.DB, activityStudent *inbus.StudyRelation) (*models.User, *common.ErrorResponse) {
	// If user does not exist in the entire system, create. If it does, update.
	var user models.User
	err := dbRef.
		Where("identity_provider = ?", enums.IdentityProviderVSB).
		Where("identity_provider_id = ?", strconv.Itoa(int(activityStudent.PersonId))).
		First(&user).Error

	switch {
	case err == nil:
		user.Version = user.Version + 1
	case errors.Is(err, gorm.ErrRecordNotFound):
		user = models.User{
			Version:      1,
			Notification: models.DefaultNotificationSettings,
			Type:         enums.UserTypeNormal,
		}
	default:
		return nil, &common.ErrorResponse{
			Code:    500,
			Message: "Failed to load user",
		}
	}

	user.Username = activityStudent.Login
	user.DegreeBefore = activityStudent.DegreeBefore
	user.FirstName = activityStudent.FirstName
	user.FamilyName = activityStudent.SecondName
	user.DegreeAfter = activityStudent.DegreeAfter
	user.Email = activityStudent.Login + "@vsb.cz"
	user.IdentityProvider = enums.IdentityProviderVSB
	user.IdentityProviderID = strconv.Itoa(int(activityStudent.PersonId))

	if err := dbRef.
		Save(&user).Error; err != nil {
		return nil, &common.ErrorResponse{
			Code:    500,
			Message: "Failed to save new user",
		}
	}

	return &user, nil
}

func studyFormFromCode(studyFormCode string) *enums.StudyFormEnum {
	studyForm := enums.StudyFormCombined
	if studyFormCode == "P" {
		studyForm = enums.StudyFormFulltime
	}
	return &studyForm
}

func UpsertCourseUser(dbRef *gorm.DB, courseId uint, userId uint, role enums.CourseUserRoleEnum, studyForm *enums.StudyFormEnum) (*models.CourseUser, *common.ErrorResponse) {
	var courseUser models.CourseUser
	err := dbRef.
		Where("user_id = ?", userId).
		Where("course_id = ?", courseId).
		First(&courseUser).Error

	switch {
	case err == nil:
		if courseUser.HasRole(role) {
			return &courseUser, nil
		}
		courseUser.Roles = append(courseUser.Roles, role)
		if err := dbRef.Save(&courseUser).Error; err != nil {
			return nil, &common.ErrorResponse{
				Code:    500,
				Message: "Failed to add role to course user",
			}
		}
	case errors.Is(err, gorm.ErrRecordNotFound):
		courseUser = models.CourseUser{
			CourseID:  courseId,
			UserID:    userId,
			Roles:     []enums.CourseUserRoleEnum{role},
			StudyForm: studyForm,
		}
		if err := dbRef.Create(&courseUser).Error; err != nil {
			return nil, &common.ErrorResponse{
				Code:    500,
				Message: "Failed to add user to course",
			}
		}
	default:
		return nil, &common.ErrorResponse{
			Code:    500,
			Message: "Failed to load course user",
		}
	}

	return &courseUser, nil
}

func UpsertClassStudent(dbRef *gorm.DB, user *models.User, courseClassIDs []uint, currentClass *models.Class) (*models.ClassStudent, *common.ErrorResponse) {
	// Already a member of the target class -> nothing to do
	var classUser models.ClassStudent
	err := dbRef.
		Where("user_id = ?", user.ID).
		Where("class_id = ?", currentClass.ID).
		First(&classUser).Error
	if err == nil {
		return &classUser, nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, &common.ErrorResponse{
			Code:    500,
			Message: "Failed to load class student",
		}
	}

	// Not a member yet -> remove from any other class of the same type
	var conflicting []*models.ClassStudent
	if err := dbRef.
		Where("user_id = ?", user.ID).
		Where("class_id in ?", courseClassIDs).
		Find(&conflicting).Error; err != nil {
		return nil, &common.ErrorResponse{
			Code:    500,
			Message: "Failed to find class students",
		}
	}

	for _, uc := range conflicting {
		if err := dbRef.Delete(uc).Error; err != nil {
			return nil, &common.ErrorResponse{
				Code:    500,
				Message: "Failed to remove student from class",
			}
		}
	}

	classUser = models.ClassStudent{
		UserID:  user.ID,
		ClassID: currentClass.ID,
	}
	if err := dbRef.Create(&classUser).Error; err != nil {
		return nil, &common.ErrorResponse{
			Code:    500,
			Message: "Failed to add user to class",
		}
	}

	return &classUser, nil
}

func UpsertClassTutor(dbRef *gorm.DB, user *models.User, class *models.Class) (*models.ClassTutor, *common.ErrorResponse) {
	var classTutor models.ClassTutor
	err := dbRef.
		Where("user_id = ?", user.ID).
		Where("class_id = ?", class.ID).
		First(&classTutor).Error
	if err == nil {
		return &classTutor, nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, &common.ErrorResponse{
			Code:    500,
			Message: "Failed to load class tutor",
		}
	}

	classTutor = models.ClassTutor{
		UserID:  user.ID,
		ClassID: class.ID,
	}
	if err := dbRef.Create(&classTutor).Error; err != nil {
		return nil, &common.ErrorResponse{
			Code:    500,
			Message: "Failed to add tutor to class",
		}
	}

	return &classTutor, nil
}

func GetMatchingActivity(concreteActivities []*inbus.ConcreteActivity, class *models.Class) (*inbus.ConcreteActivity, *common.ErrorResponse) {
	// Day of the week
	weekDayId := uint(0)
	switch class.Day {
	case enums.WeekDayMonday:
		weekDayId = 1
	case enums.WeekDayTuesday:
		weekDayId = 2
	case enums.WeekDayWednesday:
		weekDayId = 3
	case enums.WeekDayThursday:
		weekDayId = 4
	case enums.WeekDayFriday:
		weekDayId = 5
	case enums.WeekDaySaturday:
		weekDayId = 6
	case enums.WeekDaySunday:
		weekDayId = 7
	default:
		panic(fmt.Sprintf("unexpected enums.WeekDayEnum: %#v", class.Day))
	}

	room := class.Room
	if !strings.HasPrefix(room, "POR") {
		room = "POR" + room
	}

	// Class type (fulltime only - combined classes aren't split by activity type)
	classTypeId := ""
	if class.StudyForm == enums.StudyFormFulltime {
		switch class.Type {
		case enums.ClassTypeC:
			classTypeId = "C"
		case enums.ClassTypeP:
			classTypeId = "P"
		default:
			panic(fmt.Sprintf("unexpected enums.ClassTypeEnum: %#v", class.Type))
		}
	}

	var matchingActivity *inbus.ConcreteActivity
	for _, concreteActivity := range concreteActivities {
		if concreteActivity.WeekDayId != weekDayId {
			continue
		}
		if !strings.Contains(concreteActivity.RoomFullcodes, room) {
			continue
		}
		if class.TimeFrom+":00" != concreteActivity.BeginTime {
			continue
		}
		if class.TimeTo+":00" != concreteActivity.EndTime {
			continue
		}
		if classTypeId != "" && classTypeId != concreteActivity.EducationTypeAbbrev {
			continue
		}

		if matchingActivity != nil {
			return nil, &common.ErrorResponse{
				Code:    409,
				Message: "Multiple schedule items matched",
			}
		}
		matchingActivity = concreteActivity
	}

	if matchingActivity == nil {
		return nil, &common.ErrorResponse{
			Code:    409,
			Message: "No schedule item matched",
		}
	}
	return matchingActivity, nil
}
