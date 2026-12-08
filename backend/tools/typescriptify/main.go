package main

import (
	"fmt"
	"os"
	"reflect"
	"regexp"
	"time"

	"elogika.vsb.cz/backend/models"
	authDtos "elogika.vsb.cz/backend/modules/auth/dtos"
	authHandlers "elogika.vsb.cz/backend/modules/auth/handlers"
	"elogika.vsb.cz/backend/modules/common"
	"elogika.vsb.cz/backend/modules/course_items/dtos"
	auth_strategies "elogika.vsb.cz/backend/services/auth/strategies"

	"elogika.vsb.cz/backend/modules/common/enums"

	activityHandlers "elogika.vsb.cz/backend/modules/activities/handlers"
	announcementHandlers "elogika.vsb.cz/backend/modules/announcements/handlers"
	autobonusHandlers "elogika.vsb.cz/backend/modules/autobonus/handlers"
	categoryHandlers "elogika.vsb.cz/backend/modules/categories/handlers"
	chapterHandlers "elogika.vsb.cz/backend/modules/chapters/handlers"
	classHandlers "elogika.vsb.cz/backend/modules/classes/handlers"
	termsHandlers "elogika.vsb.cz/backend/modules/course_item_terms/handlers"
	courseItemsHandlers "elogika.vsb.cz/backend/modules/course_items/handlers"
	courseHandlers "elogika.vsb.cz/backend/modules/courses/handlers"
	emailHandlers "elogika.vsb.cz/backend/modules/emails/handlers"
	exportHandlers "elogika.vsb.cz/backend/modules/export/handlers"
	fileHandlers "elogika.vsb.cz/backend/modules/files/handlers"
	printHandlers "elogika.vsb.cz/backend/modules/print/handlers"
	questionHandlers "elogika.vsb.cz/backend/modules/questions/handlers"
	supportHandlers "elogika.vsb.cz/backend/modules/support/handlers"
	templateHandlers "elogika.vsb.cz/backend/modules/templates/handlers"
	testHandlers "elogika.vsb.cz/backend/modules/tests/handlers"
	userHandlers "elogika.vsb.cz/backend/modules/users/handlers"

	"github.com/hypersequent/zen"
	"github.com/tkrajina/typescriptify-golang-structs/typescriptify"
)

func main() {
	frontendPath := "./../frontend"

	converter := typescriptify.New()
	converter.Silent()
	converter.CreateInterface = true
	converter.BackupDir = ""

	converter.AddImport("import type { JSONContent } from '@tiptap/core';")
	converter.AddImport("import type { ZonedDateTime } from '@internationalized/date';")
	converter.AddImport("export type StringDate = string | Date")

	converter.ManageType(time.Time{}, typescriptify.TypeOptions{TSType: "StringDate", TSTransform: "new Date(__VALUE__)"})
	converter.ManageType([]time.Time{}, typescriptify.TypeOptions{TSType: "StringDate[]"})

	converter.ManageType(models.TipTapContent{}, typescriptify.TypeOptions{TSType: "JSONContent"})
	converter.ManageType([]enums.NotificationEventEnum{}, typescriptify.TypeOptions{TSType: "NotificationEventEnum[]"})

	converter.Add(questionHandlers.QuestionListResponse{}).
		Add(questionHandlers.QuestionListRequest{}).
		Add(questionHandlers.QuestionInsertRequest{}).
		Add(questionHandlers.QuestionInsertResponse{}).
		Add(questionHandlers.QuestionUpdateRequest{}).
		Add(questionHandlers.QuestionUpdateResponse{}).
		Add(questionHandlers.QuestionToggleActiveResponse{}).
		Add(questionHandlers.QuestionCheckResponse{}).
		Add(questionHandlers.QuestionGetByIdResponse{}).
		Add(questionHandlers.QuestionSelectVersionResponse{}).
		Add(authHandlers.LogoutResponse{}).
		Add(authHandlers.RefreshResponse{}).
		Add(authHandlers.PushTokenPutRequest{}).
		Add(authHandlers.PushTokenDeleteRequest{}).
		Add(authDtos.LoggedUserDTO{}).
		Add(chapterHandlers.ChapterListRequest{}).
		Add(chapterHandlers.ChapterListResponse{}).
		Add(chapterHandlers.ChapterListResponse{}).
		Add(chapterHandlers.ChapterGetByIdResponse{}).
		Add(chapterHandlers.ChapterInsertRequest{}).
		Add(chapterHandlers.ChapterInsertResponse{}).
		Add(chapterHandlers.ChapterMoveResponse{}).
		Add(chapterHandlers.ChapterUpdateRequest{}).
		Add(chapterHandlers.ChapterUpdateResponse{}).
		Add(courseHandlers.CourseListRequest{}).
		Add(courseHandlers.CourseListResponse{}).
		Add(courseHandlers.CourseGetByIdResponse{}).
		Add(courseHandlers.CourseInsertRequest{}).
		Add(courseHandlers.CourseInsertResponse{}).
		Add(courseHandlers.CourseUpdateRequest{}).
		Add(courseHandlers.CourseUpdateResponse{}).
		Add(courseHandlers.ListCourseUsersResponse{}).
		Add(courseHandlers.CourseAttendanceListResponse{}).
		Add(courseHandlers.UserCourseListResponse{}).
		Add(courseHandlers.AddCourseUserRequest{}).
		Add(courseHandlers.AddCourseUserResponse{}).
		Add(courseHandlers.RemoveCourseUserRequest{}).
		Add(courseHandlers.RemoveCourseUserResponse{}).
		Add(courseHandlers.CourseDuplicateRequest{}).
		Add(courseHandlers.CourseDuplicateResponse{}).
		Add(userHandlers.UserListRequest{}).
		Add(userHandlers.UserListResponse{}).
		Add(userHandlers.UserInsertRequest{}).
		Add(userHandlers.UserInsertResponse{}).
		Add(userHandlers.UserUpdateRequest{}).
		Add(userHandlers.UserUpdateResponse{}).
		Add(userHandlers.UserGetByIdResponse{}).
		Add(userHandlers.UserChangePassRequest{}).
		Add(userHandlers.TokenCreateRequest{}).
		Add(userHandlers.TokenCreateResponse{}).
		Add(categoryHandlers.CategoryListRequest{}).
		Add(categoryHandlers.CategoryListResponse{}).
		Add(categoryHandlers.CategoryInsertRequest{}).
		Add(categoryHandlers.CategoryInsertResponse{}).
		Add(categoryHandlers.CategoryUpdateRequest{}).
		Add(categoryHandlers.CategoryUpdateResponse{}).
		Add(categoryHandlers.CategoryGetByIdResponse{}).
		Add(templateHandlers.TemplateCreatorResponse{}).
		Add(templateHandlers.TemplateInsertRequest{}).
		Add(templateHandlers.TemplateInsertResponse{}).
		Add(templateHandlers.TemplateUpdateRequest{}).
		Add(templateHandlers.TemplateUpdateResponse{}).
		Add(templateHandlers.TemplateGetByIdResponse{}).
		Add(templateHandlers.TemplateListRequest{}).
		Add(templateHandlers.TemplateListResponse{}).
		Add(templateHandlers.TemplatePreviewRequest{}).
		Add(templateHandlers.TemplatePreviewResponse{}).
		Add(courseItemsHandlers.CourseItemInsertRequest{}).
		Add(courseItemsHandlers.CourseItemInsertResponse{}).
		Add(courseItemsHandlers.CourseItemUpdateRequest{}).
		Add(courseItemsHandlers.CourseItemUpdateResponse{}).
		Add(courseItemsHandlers.CourseItemListRequest{}).
		Add(courseItemsHandlers.CourseItemListResponse{}).
		Add(courseItemsHandlers.CourseItemGetByIdResponse{}).
		Add(courseItemsHandlers.StudentCourseItemListResponse{}).
		Add(courseItemsHandlers.CourseItemListResultsResponse{}).
		Add(courseItemsHandlers.CourseItemSelectResultResponse{}).
		Add(termsHandlers.TermsInsertRequest{}).
		Add(termsHandlers.TermsInsertResponse{}).
		Add(termsHandlers.TermsUpdateRequest{}).
		Add(termsHandlers.TermsUpdateResponse{}).
		Add(termsHandlers.TermsListRequest{}).
		Add(termsHandlers.TermsListResponse{}).
		Add(termsHandlers.TermsGetByIdResponse{}).
		Add(termsHandlers.StudentTermsListResponse{}).
		Add(termsHandlers.TermsJoinResponse{}).
		Add(termsHandlers.TermsLeaveResponse{}).
		Add(termsHandlers.TermsListRecursiveResponse{}).
		Add(termsHandlers.ListJoinedStudentsResponse{}).
		Add(termsHandlers.TermsLeaveMultiRequest{}).
		Add(termsHandlers.TermsLeaveMultiResponse{}).
		Add(termsHandlers.TermsJoinRequest{}).
		Add(termsHandlers.TermsLeaveRequest{}).
		Add(testHandlers.ListAvailableTestsResponse{}).
		Add(testHandlers.TestInstancePrepareRequest{}).
		Add(testHandlers.TestInstancePrepareResponse{}).
		Add(testHandlers.TestInstanceStartResponse{}).
		Add(testHandlers.TestInstanceGetResponse{}).
		Add(testHandlers.TestInstanceSaveResponse{}).
		Add(testHandlers.TestInstanceTutorSaveRequest{}).
		Add(testHandlers.TestInstanceTutorSaveResponse{}).
		Add(testHandlers.TestListResponse{}).
		Add(testHandlers.TestInstanceListResponse{}).
		Add(testHandlers.TestInstanceGetTelemetryResponse{}).
		Add(testHandlers.TestInstanceSaveRequest{}).
		Add(testHandlers.TestInstanceFinishRequest{}).
		Add(testHandlers.TestInstanceFinishResponse{}).
		Add(testHandlers.TestInstanceDeleteResponse{}).
		Add(testHandlers.TestGeneratorRequest{}).
		Add(testHandlers.TestGeneratorResponse{}).
		Add(testHandlers.TestInstanceCreateRequest{}).
		Add(testHandlers.TestInstanceCreateResponse{}).
		Add(testHandlers.TestInstanceTutorGetResponse{}).
		Add(testHandlers.TestEvaluationRequest{}).
		Add(testHandlers.TestEvaluationResponse{}).
		Add(testHandlers.TestInstanceGetRRWEBResponse{}).
		Add(testHandlers.TestInstanceRRWEBRequest{}).
		Add(testHandlers.TestInstanceRRWEBResponse{}).
		Add(classHandlers.ClassImportClassesResponse{}).
		Add(classHandlers.ClassUpdateRequest{}).
		Add(classHandlers.ClassUpdateResponse{}).
		Add(classHandlers.ClassInsertRequest{}).
		Add(classHandlers.ClassInsertResponse{}).
		Add(classHandlers.ClassListRequest{}).
		Add(classHandlers.ClassListResponse{}).
		Add(classHandlers.ClassGetByIdResponse{}).
		Add(classHandlers.AddStudentRequest{}).
		Add(classHandlers.AddStudentResponse{}).
		Add(classHandlers.ListStudentResponse{}).
		Add(classHandlers.RemoveStudentRequest{}).
		Add(classHandlers.RemoveStudentResponse{}).
		Add(classHandlers.AddTutorRequest{}).
		Add(classHandlers.AddTutorResponse{}).
		Add(classHandlers.ListTutorResponse{}).
		Add(classHandlers.RemoveTutorRequest{}).
		Add(classHandlers.RemoveTutorResponse{}).
		Add(classHandlers.ClassImportStudentsResponse{}).
		Add(classHandlers.ImportClassStudentsRequest{}).
		Add(classHandlers.ImportClassesRequest{}).
		Add(printHandlers.PrintTestRequest{}).
		Add(activityHandlers.ListAvailableActivitiesResponse{}).
		Add(activityHandlers.ActivityInstanceGetResponse{}).
		Add(activityHandlers.ActivityInstanceSaveRequest{}).
		Add(activityHandlers.ActivityInstanceSaveResponse{}).
		Add(activityHandlers.ActivityListResponse{}).
		Add(activityHandlers.ActivityInstanceSaveRequest{}).
		Add(activityHandlers.ActivityInstanceSaveResponse{}).
		Add(fileHandlers.FileUploadResponse{}).
		Add(supportHandlers.SupportTicketInsertRequest{}).
		Add(supportHandlers.SupportTicketInsertResponse{}).
		Add(supportHandlers.SupportTicketUpdateRequest{}).
		Add(supportHandlers.SupportTicketUpdateResponse{}).
		Add(supportHandlers.SupportTicketListRequest{}).
		Add(supportHandlers.SupportTicketListResponse{}).
		Add(supportHandlers.SupportTicketGetByIdResponse{}).
		Add(supportHandlers.SupportTicketCommentInsertRequest{}).
		Add(supportHandlers.SupportTicketCommentInsertResponse{}).
		Add(announcementHandlers.AnnouncementDeleteResponse{}).
		Add(announcementHandlers.AnnouncementGetByIdResponse{}).
		Add(announcementHandlers.AnnouncementInsertRequest{}).
		Add(announcementHandlers.AnnouncementInsertResponse{}).
		Add(announcementHandlers.AnnouncementUpdateRequest{}).
		Add(announcementHandlers.AnnouncementUpdateResponse{}).
		Add(announcementHandlers.AnnouncementListRequest{}).
		Add(announcementHandlers.AnnouncementListResponse{}).
		Add(autobonusHandlers.AutoBonusAsssignmentUpdateRequest{}).
		Add(autobonusHandlers.AutoBonusAsssignmentUpdateResponse{}).
		Add(autobonusHandlers.AutoBonusAssignmentListsResponse{}).
		Add(autobonusHandlers.AutoBonusGetCourseItemsResponse{}).
		Add(autobonusHandlers.AutoBonusSetCourseItemsRequest{}).
		Add(autobonusHandlers.AutoBonusSetCourseItemsResponse{}).
		Add(exportHandlers.GradeExportRequest{}).
		Add(exportHandlers.TermGradeExportRequest{}).
		Add(common.ErrorResponse{}).
		Add(emailHandlers.EmailListRequest{}).
		Add(emailHandlers.EmailListResponse{}).
		Add(emailHandlers.EmailGetByIdResponse{}).
		Add(emailHandlers.EmailCreatorResponse{}).
		Add(emailHandlers.EmailInsertRequest{}).
		Add(emailHandlers.EmailInsertResponse{}).
		Add(emailHandlers.EmailUpdateRequest{}).
		Add(emailHandlers.EmailUpdateResponse{}).
		Add(emailHandlers.EmailGetRecipientsRequest{}).
		Add(emailHandlers.EmailGetRecipientsResponse{}).
		Add(emailHandlers.EmailRetryResponse{}).
		Add(auth_strategies.AuthRequest{}).
		Add(auth_strategies.AuthResponse{})

	// TODO: maybe remove once handlers exists
	converter.Add(dtos.CourseItemDTO{})

	converter.AddEnum(enums.QuestionTypeEnumAll).
		AddEnum(enums.QuestionFormatEnumAll).
		AddEnum(enums.CourseUserRoleEnumAll).
		AddEnum(enums.SemesterEnumAll).
		AddEnum(enums.MoveDirectionEnumAll).
		AddEnum(enums.IdentityProviderEnumAll).
		AddEnum(enums.UserTypeEnumAll).
		AddEnum(enums.StudyFormEnumAll).
		AddEnum(enums.CourseItemTypeEnumAll).
		AddEnum(enums.StepSelectionEnumAll).
		AddEnum(enums.CategoryFilterEnumAll).
		AddEnum(enums.AnswerDistributionEnumAll).
		AddEnum(enums.TestInstanceStateEnumAll).
		AddEnum(enums.QuestionCheckedByFilterEnumAll).
		AddEnum(enums.TestInstanceEventTypeEnumAll).
		AddEnum(enums.ClassTypeEnumAll).
		AddEnum(enums.WeekDayEnumAll).
		AddEnum(enums.WeekParityEnumAll).
		AddEnum(enums.TestInstanceFormEnumAll).
		AddEnum(enums.EvaluateByAttemptEnumAll).
		AddEnum(enums.RoundingModeEnumAll).
		AddEnum(enums.PrintOrderingEnumAll).
		AddEnum(enums.TermLeaveMultiModeEnumAll).
		AddEnum(enums.EmailQueueStatusEnumAll).
		AddEnum(enums.NotificationEventEnumAll).
		AddEnum(enums.IdentityProviderEnumAll).
		AddEnum(enums.FileIntentEnumAll).
		AddEnum(enums.AttendanceRequirementUnitEnumAll)

	err := converter.ConvertToFile(frontendPath + "/src/lib/api_types.ts")
	if err != nil {
		panic(err.Error())
	}

	customTagHandlers := map[string]zen.CustomFn{
		"optional": func(c *zen.Converter, t reflect.Type, validate string, indent int) string {
			return ".optional()"
		},
	}
	customTypeHandlers := map[string]zen.CustomFn{
		"encoding/json.RawMessage": func(c *zen.Converter, t reflect.Type, v string, indent int) string {
			return "z.any()"
		},
		"elogika.vsb.cz/backend/models.TipTapContent": func(c *zen.Converter, t reflect.Type, v string, indent int) string {
			return "z.any().optional()"
		},
		"time.Time": func(c *zen.Converter, t reflect.Type, v string, indent int) string {
			if v == "optional" {
				return "z.union([z.iso.datetime({ offset: true }), z.date()]).optional()"
			}
			return "z.union([z.iso.datetime({ offset: true }), z.date()])"
		},
	}
	enums := []string{
		"enums.QuestionTypeEnum",
		"enums.QuestionFormatEnum",
		"enums.CourseUserRoleEnum",
		"enums.SemesterEnum",
		"enums.MoveDirectionEnum",
		"enums.IdentityProviderEnum",
		"enums.UserTypeEnum",
		"enums.StudyFormEnum",
		"enums.CourseItemTypeEnum",
		"enums.StepSelectionEnum",
		"enums.CategoryFilterEnum",
		"enums.AnswerDistributionEnum",
		"enums.TestInstanceStateEnum",
		"enums.QuestionCheckedByFilterEnum",
		"enums.TestInstanceEventTypeEnum",
		"enums.ClassTypeEnum",
		"enums.WeekDayEnum",
		"enums.WeekParityEnum",
		"enums.TestInstanceFormEnum",
		"enums.EvaluateByAttemptEnum",
		"enums.RoundingModeEnum",
		"enums.PrintOrderingEnum",
		"enums.TermLeaveMultiModeEnum",
		"enums.EmailQueueStatusEnum",
		"enums.NotificationEventEnum",
		"enums.FileIntentEnum",
		"enums.AttendanceRequirementUnitEnum",
	}
	for _, enumName := range enums {
		customTypeHandlers["elogika.vsb.cz/backend/modules/common/"+enumName] = func(c *zen.Converter, t reflect.Type, v string, indent int) string {
			return "z.enum(" + enumName + ")"
		}
	}

	c := zen.NewConverterWithOpts(
		zen.WithCustomTypes(customTypeHandlers),
		zen.WithCustomTags(customTagHandlers),
	)
	c.AddType(questionHandlers.QuestionInsertRequest{})
	c.AddType(questionHandlers.QuestionUpdateRequest{})

	c.AddType(auth_strategies.AuthRequest{})

	c.AddType(chapterHandlers.ChapterInsertRequest{})
	c.AddType(chapterHandlers.ChapterUpdateRequest{})

	c.AddType(categoryHandlers.CategoryInsertRequest{})
	c.AddType(categoryHandlers.CategoryUpdateRequest{})

	c.AddType(courseHandlers.CourseInsertRequest{})
	c.AddType(courseHandlers.CourseUpdateRequest{})
	c.AddType(courseHandlers.CourseDuplicateRequest{})

	c.AddType(courseItemsHandlers.CourseItemInsertRequest{})
	c.AddType(courseItemsHandlers.CourseItemUpdateRequest{})

	c.AddType(userHandlers.UserInsertRequest{})
	c.AddType(userHandlers.UserUpdateRequest{})
	c.AddType(userHandlers.TokenCreateRequest{})

	c.AddType(categoryHandlers.CategoryListResponse{})

	c.AddType(templateHandlers.TemplateInsertRequest{})
	c.AddType(templateHandlers.TemplateUpdateRequest{})

	c.AddType(termsHandlers.TermsInsertRequest{})
	c.AddType(termsHandlers.TermsUpdateRequest{})
	c.AddType(termsHandlers.TermsListRequest{})
	c.AddType(termsHandlers.TermsLeaveMultiRequest{})

	c.AddType(classHandlers.ClassUpdateRequest{})
	c.AddType(classHandlers.ClassInsertRequest{})
	c.AddType(classHandlers.ClassListRequest{})

	c.AddType(activityHandlers.ActivityInstanceSaveRequest{})

	c.AddType(supportHandlers.SupportTicketInsertRequest{})
	c.AddType(supportHandlers.SupportTicketUpdateRequest{})
	c.AddType(supportHandlers.SupportTicketCommentInsertRequest{})

	c.AddType(announcementHandlers.AnnouncementInsertRequest{})

	c.AddType(autobonusHandlers.AutoBonusAsssignmentUpdateRequest{})
	c.AddType(autobonusHandlers.AutoBonusSetCourseItemsRequest{})

	c.AddType(emailHandlers.EmailInsertRequest{})
	c.AddType(emailHandlers.EmailUpdateRequest{})

	c.AddType(exportHandlers.TermGradeExportRequest{})

	print := "import z from \"zod/v4\"; \n"
	print += "import { en, cs } from \"zod/v4/locales\"; \n"
	print += "import { getLocale } from '$lib/paraglide/runtime'; \n"
	print += "import * as enums from './api_types';"
	print += "let locale = getLocale(); \n"
	print += "if (locale === \"cs\") {; \n"
	print += "	z.config(cs()); \n"
	print += "} else {; \n"
	print += "	z.config(en()); \n"
	print += "}; \n\n"

	print += c.Export()

	re := regexp.MustCompile(`\.array\((.*?)\)\.nullable\(\)`)
	finalSchema := re.ReplaceAllString(print, ".array($1)")

	err = os.WriteFile(frontendPath+"/src/lib/schemas.ts", []byte(finalSchema), 0644)
	if err != nil {
		fmt.Println("Error writing to file:", err)
		return
	}
}
