package app

import (
	"elogika.vsb.cz/backend/auth"
	"elogika.vsb.cz/backend/modules/auth/dtos"
	"elogika.vsb.cz/backend/modules/auth/tokens"
	"elogika.vsb.cz/backend/modules/common"
	"elogika.vsb.cz/backend/modules/common/enums"
	"elogika.vsb.cz/backend/repositories"
	"elogika.vsb.cz/backend/services"
	services_autobonus "elogika.vsb.cz/backend/services/autobonus"
	services_course_item "elogika.vsb.cz/backend/services/courseItem"
	"elogika.vsb.cz/backend/services/inbus"
	services_test "elogika.vsb.cz/backend/services/test"
	"github.com/gin-gonic/gin"
)

type App struct {
	// Repositories
	ActivityRepo      repositories.ActivityRepositoryI
	AnnouncementRepo  repositories.AnnouncementRepositoryI
	AutobonusRepo     repositories.AutobonusRepositoryI
	CategoryRepo      repositories.CategoryRepositoryI
	ChapterRepo       repositories.ChapterRepositoryI
	ClassRepo         repositories.ClassRepositoryI
	CourseItemRepo    repositories.CourseItemRepositoryI
	CourseRepo        repositories.CourseRepositoryI
	EmailRepo         repositories.EmailRepositoryI
	InbusRepo         repositories.InbusRepositoryI
	QuestionRepo      repositories.QuestionRepositoryI
	SupportTicketRepo repositories.SupportTicketRepositoryI
	TemplateRepo      repositories.TemplateRepositoryI
	TermRepo          repositories.TermRepositoryI
	TestRepo          repositories.TestRepositoryI
	NotificationRepo  repositories.NotificationRepositoryI

	// Services
	ActivitySrv      services.ActivityServiceI
	AnnouncementSrv  services.AnnouncementServiceI
	AutobonusSrv     services_autobonus.AutobonusServiceI
	CategorySrv      services.CategoryServiceI
	ChapterSrv       services.ChapterServiceI
	ClassSrv         services.ClassServiceI
	CourseItemSrv    services_course_item.CourseItemServiceI
	CourseSrv        services.CourseServiceI
	ImportFactory    ImportProviderFactoryI
	MailSenderSrv    services.MailSenderServiceI
	MailSrv          services.MailServiceI
	QuestionSrv      services.QuestionServiceI
	SupportTicketSrv services.SupportTicketServiceI
	TemplateSrv      services.TemplateServiceI
	TermSrv          services.TermServiceI
	TestSrv          services_test.TestServiceI
	UserSrv          services.UserServiceI
	NotificationSrv  services.NotificationServiceI
}

func CreateApp() *App {
	app := &App{
		// Repositories
		ActivityRepo:      repositories.NewActivityRepository(),
		AnnouncementRepo:  repositories.NewAnnouncementRepository(),
		AutobonusRepo:     repositories.NewAutobonusRepository(),
		CategoryRepo:      repositories.NewCategoryRepository(),
		ChapterRepo:       repositories.NewChapterRepository(),
		ClassRepo:         repositories.NewClassRepository(),
		CourseItemRepo:    repositories.NewCourseItemRepository(),
		CourseRepo:        repositories.NewCourseRepository(),
		EmailRepo:         repositories.NewEmailRepository(),
		InbusRepo:         repositories.NewInbusRepository(),
		QuestionRepo:      repositories.NewQuestionRepository(),
		SupportTicketRepo: repositories.NewSupportTicketRepository(),
		TemplateRepo:      repositories.NewTemplateRepository(),
		TermRepo:          repositories.NewTermRepository(),
		TestRepo:          repositories.NewTestRepository(),
		NotificationRepo:  repositories.NewNotificationRepository(),
	}

	// Services
	app.ActivitySrv = services.NewActivityService(app.ActivityRepo)
	app.AnnouncementSrv = services.NewAnnouncementService(app.AnnouncementRepo)
	app.AutobonusSrv = services_autobonus.NewAutobonusService(app.AutobonusRepo)
	app.CategorySrv = services.NewCategoryService(app.CategoryRepo)
	app.ChapterSrv = services.NewChapterService(app.ChapterRepo)
	app.ClassSrv = services.NewClassService(app.ClassRepo, app.CourseRepo)
	app.CourseItemSrv = services_course_item.NewCourseItemService(app.CourseItemRepo)
	app.CourseSrv = services.NewCourseService(app.CourseRepo)
	app.ImportFactory = NewImportProviderFactory(inbus.InitInbusClient())
	app.MailSenderSrv = services.NewMailSenderService(app.EmailRepo)
	app.MailSrv = services.NewMailService(app.EmailRepo)
	app.QuestionSrv = services.NewQuestionService(app.QuestionRepo)
	app.SupportTicketSrv = services.NewSupportTicketService(app.SupportTicketRepo)
	app.TemplateSrv = services.NewTemplateService(app.TemplateRepo)
	app.TermSrv = services.NewTermService(app.TermRepo, app.CourseItemSrv)
	app.TestSrv = services_test.NewTestService(app.TestRepo, app.CourseItemSrv)
	app.UserSrv = services.NewUserService(app.UserSrv)
	app.NotificationSrv = services.NewNotificationService(app.NotificationRepo)

	return app
}

type WithUserDataRoleParams struct {
	CourseID *uint `uri:"courseId"`
}

type HandlerWithUserDataRole func(app *App, c *gin.Context, userData dtos.LoggedUserDTO, role enums.CourseUserRoleEnum) *common.ErrorResponse

func (a *App) WithUserDataRole(handler HandlerWithUserDataRole) gin.HandlerFunc {
	return func(c *gin.Context) {
		val, ok := c.Get("user")
		if !ok {
			c.AbortWithStatusJSON(403, common.ErrorResponse{
				Code:    403,
				Message: "Access denied",
			})
			return
		}

		roleHeaderEnum, err := enums.CourseUserRoleEnumFromString(c.GetHeader("X-AS-ROLE"))
		if err != nil {
			c.AbortWithStatusJSON(403, common.ErrorResponse{
				Code:    403,
				Message: "Role does not exists",
			})
			return
		}

		var courseIdParam WithUserDataRoleParams
		err = c.ShouldBindUri(&courseIdParam)
		if err != nil {
			c.AbortWithStatusJSON(403, &common.ErrorResponse{
				Code:    403,
				Message: "Cannot verify course role",
			})
			return
		}
		if courseIdParam.CourseID != nil && *courseIdParam.CourseID == 0 {
			courseIdParam.CourseID = nil
		}

		switch v := val.(type) {
		case *tokens.AccessToken:
			if courseIdParam.CourseID == nil {
				err := common.ErrorResponse{
					Code:    403,
					Message: "Not enough permissions",
					Details: "Code: 1",
				}
				c.AbortWithStatusJSON(err.Code, err)
				return
			} else {
				if err := auth.GetClaimCourseRole(v.UserData, *courseIdParam.CourseID, roleHeaderEnum); err != nil {
					c.AbortWithStatusJSON(err.Code, err)
					return
				}
			}
			res := handler(a, c, v.UserData, roleHeaderEnum)
			if res != nil {
				c.AbortWithStatusJSON(res.Code, res)
				return
			}
		case *tokens.ApiToken:
			if courseIdParam.CourseID == nil {
				err := common.ErrorResponse{
					Code:    403,
					Message: "Not enough permissions",
					Details: "Code: 2",
				}
				c.AbortWithStatusJSON(err.Code, err)
				return
			} else {
				if err := auth.GetClaimCourseRole(v.UserData, *courseIdParam.CourseID, roleHeaderEnum); err != nil {
					c.AbortWithStatusJSON(err.Code, err)
					return
				}
			}
			res := handler(a, c, v.UserData, roleHeaderEnum)
			if res != nil {
				c.AbortWithStatusJSON(res.Code, res)
				return
			}
		default:
			c.AbortWithStatusJSON(403, common.ErrorResponse{
				Message: "Invalid user claims",
			})
			return
		}
	}
}

func (a *App) WithUserDataRoleWithoutCourse(handler HandlerWithUserDataRole) gin.HandlerFunc {
	return func(c *gin.Context) {
		val, ok := c.Get("user")
		if !ok {
			c.AbortWithStatusJSON(403, common.ErrorResponse{
				Code:    403,
				Message: "Access denied",
			})
			return
		}

		roleHeaderEnum, err := enums.CourseUserRoleEnumFromString(c.GetHeader("X-AS-ROLE"))
		if err != nil {
			c.AbortWithStatusJSON(403, common.ErrorResponse{
				Code:    403,
				Message: "Role does not exists",
			})
			return
		}

		var courseIdParam WithUserDataRoleParams
		err = c.ShouldBindUri(&courseIdParam)
		if err != nil {
			courseIdParam.CourseID = nil
		}

		if courseIdParam.CourseID == nil || *courseIdParam.CourseID == 0 {
			courseIdParam.CourseID = nil
		}

		switch v := val.(type) {
		case *tokens.AccessToken:
			if courseIdParam.CourseID == nil {
				if roleHeaderEnum == enums.CourseUserRoleAdmin && v.UserData.Type == enums.UserTypeAdmin {
					// pass
				} else {
					roleHeaderEnum = enums.CourseUserRoleStudent
				}
			} else {
				if err := auth.GetClaimCourseRole(v.UserData, *courseIdParam.CourseID, roleHeaderEnum); err != nil {
					c.AbortWithStatusJSON(err.Code, err)
					return
				}
			}
			res := handler(a, c, v.UserData, roleHeaderEnum)
			if res != nil {
				c.AbortWithStatusJSON(res.Code, res)
				return
			}
		case *tokens.ApiToken:
			if courseIdParam.CourseID == nil {
				if roleHeaderEnum == enums.CourseUserRoleAdmin && v.UserData.Type == enums.UserTypeAdmin {
					// pass
				} else {
					roleHeaderEnum = enums.CourseUserRoleStudent
				}
			} else {
				if err := auth.GetClaimCourseRole(v.UserData, *courseIdParam.CourseID, roleHeaderEnum); err != nil {
					c.AbortWithStatusJSON(err.Code, err)
					return
				}
			}
			res := handler(a, c, v.UserData, roleHeaderEnum)
			if res != nil {
				c.AbortWithStatusJSON(res.Code, res)
				return
			}
		default:
			c.AbortWithStatusJSON(403, common.ErrorResponse{
				Message: "Invalid user claims",
			})
			return
		}
	}
}

type HandlerWithUserDataType func(app *App, c *gin.Context, userData dtos.LoggedUserDTO, typ enums.UserTypeEnum) *common.ErrorResponse

func (a *App) WithUserDataType(handler HandlerWithUserDataType) gin.HandlerFunc {
	return func(c *gin.Context) {
		val, ok := c.Get("user")
		if !ok {
			c.AbortWithStatusJSON(403, common.ErrorResponse{
				Code:    403,
				Message: "Access denied",
			})
			return
		}

		switch v := val.(type) {
		case *tokens.AccessToken:
			res := handler(a, c, v.UserData, v.UserData.Type)

			if res != nil {
				c.AbortWithStatusJSON(res.Code, res)
				return
			}
		case *tokens.ApiToken:
			res := handler(a, c, v.UserData, v.UserData.Type)
			if res != nil {
				c.AbortWithStatusJSON(res.Code, res)
				return
			}
		default:
			c.AbortWithStatusJSON(403, common.ErrorResponse{
				Message: "Invalid user claims",
			})
			return
		}
	}
}

type HandlerWithUserData func(app *App, c *gin.Context, userData dtos.LoggedUserDTO) *common.ErrorResponse

func (a *App) WithUserData(handler HandlerWithUserData) gin.HandlerFunc {
	return func(c *gin.Context) {
		val, ok := c.Get("user")
		if !ok {
			c.AbortWithStatusJSON(403, common.ErrorResponse{
				Code:    403,
				Message: "Access denied",
			})
			return
		}

		switch v := val.(type) {
		case *tokens.AccessToken:
			res := handler(a, c, v.UserData)

			if res != nil {
				c.AbortWithStatusJSON(res.Code, res)
				return
			}
		case *tokens.ApiToken:
			res := handler(a, c, v.UserData)
			if res != nil {
				c.AbortWithStatusJSON(res.Code, res)
				return
			}
		default:
			c.AbortWithStatusJSON(403, common.ErrorResponse{
				Message: "Invalid user claims",
			})
			return
		}
	}
}

type HandlerWithouAuth func(app *App, c *gin.Context) *common.ErrorResponse

func (a *App) WithoutAuth(handler HandlerWithouAuth) gin.HandlerFunc {
	return func(c *gin.Context) {
		res := handler(a, c)
		if res != nil {
			c.AbortWithStatusJSON(res.Code, res)
			return
		}
	}
}
