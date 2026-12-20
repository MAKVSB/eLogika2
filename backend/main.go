package main

import (
	"context"
	"crypto/tls"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"
	_ "time/tzdata"

	"elogika.vsb.cz/backend/app"
	"elogika.vsb.cz/backend/docs"
	"elogika.vsb.cz/backend/initializers"
	"elogika.vsb.cz/backend/middlewares"
	"elogika.vsb.cz/backend/models"
	"elogika.vsb.cz/backend/modules/activities"
	"elogika.vsb.cz/backend/modules/announcements"
	"elogika.vsb.cz/backend/modules/auth"
	"elogika.vsb.cz/backend/modules/auth/tokens"
	"elogika.vsb.cz/backend/modules/autobonus"
	"elogika.vsb.cz/backend/modules/categories"
	"elogika.vsb.cz/backend/modules/chapters"
	"elogika.vsb.cz/backend/modules/classes"
	"elogika.vsb.cz/backend/modules/common"
	"elogika.vsb.cz/backend/modules/course_item_terms"
	"elogika.vsb.cz/backend/modules/course_items"
	"elogika.vsb.cz/backend/modules/courses"
	"elogika.vsb.cz/backend/modules/emails"
	"elogika.vsb.cz/backend/modules/export"
	"elogika.vsb.cz/backend/modules/files"
	"elogika.vsb.cz/backend/modules/maintenance"
	"elogika.vsb.cz/backend/modules/print"
	printCrons "elogika.vsb.cz/backend/modules/print/crons"
	"elogika.vsb.cz/backend/modules/questions"
	"elogika.vsb.cz/backend/modules/recognizer"
	"elogika.vsb.cz/backend/modules/support"
	"elogika.vsb.cz/backend/modules/templates"
	"elogika.vsb.cz/backend/modules/tests"
	"elogika.vsb.cz/backend/modules/users"
	helpers "elogika.vsb.cz/backend/services/auth"
	"elogika.vsb.cz/backend/utils/certstore"
	"elogika.vsb.cz/backend/utils/swagger"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/robfig/cron/v3"
)

func init() {
	initializers.LoadEnvVariables(nil)
	initializers.ConnectToDB(initializers.GlobalAppConfig.DB_DEBUG)
	if initializers.GlobalAppConfig.ACCESS_TOKEN_REVOKE_SYNC {
		helpers.StartRevokedTokenSync(initializers.DB, 10*time.Minute)
	}
}

// @title           eLogika public API
// @version         1.0
// @description     Public api for e-learning system eLogika developed at VŠB-TUO

// @contact.name   Daniel Makovský
// @contact.url    https://www.makovsky.dev/contact
// @contact.email  daniel@makovsky.dev

// @license.name  Apache 2.0
// @license.url   http://www.apache.org/licenses/LICENSE-2.0.html

// @host      localhost:9000

// @securityDefinitions.apikey ApiKeyAuth
// @in header
// @name Authorization

// @supportedSubmitMethods []
// @externalDocs.description  OpenAPI
// @externalDocs.url          https://swagger.io/resources/open-api/
func main() {
	if initializers.GlobalAppConfig.GIN_RELEASE_MODE {
		gin.SetMode(gin.ReleaseMode)
	}
	r := gin.New()
	r.Use(gin.Logger())
	r.Use(middlewares.CustomRecoveryMiddleware())
	r.Use(middlewares.AccessLogMiddleware())
	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"https://127.0.0.1:5173", "https://localhost:5173", "https://localhost:8000", "https://elogika.vsb.cz", "http://elogika.vsb.cz"},
		AllowMethods:     []string{"PUT", "PATCH", "POST", "GET", "DELETE"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization", "X-AS-ROLE", "X-URL", "Accept", "X-Requested-With"},
		ExposeHeaders:    []string{"Content-Length", "Content-Type", "Content-Disposition"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))
	r.SetTrustedProxies([]string{"127.0.0.1", "::1"})

	docs.SwaggerInfo.BasePath = ""

	app := app.CreateApp()

	app.TestSrv.ExpireReadyTests()
	app.TestSrv.FinishActiveTests()
	printCrons.ClearTempDir()
	app.MailSenderSrv.RunJanitor(context.Background())
	app.MailSenderSrv.RunSending(context.Background())
	app.NotificationSrv.SendBatch()

	c := cron.New()
	mustAddCron(c, "0 0 * * *", func() {
		log.Println("Running job: ClearTempDir")
		go printCrons.ClearTempDir()
	})
	mustAddCron(c, "*/5 * * * *", func() {
		log.Println("Running job: ExpireReadyTests")
		go app.TestSrv.ExpireReadyTests()
	})
	mustAddCron(c, "*/5 * * * *", func() {
		log.Println("Running job: FinishActiveTests")
		go app.TestSrv.FinishActiveTests()
	})
	mustAddCron(c, "*/5 * * * *", func() {
		log.Println("Running job: SendEmail")
		go app.MailSenderSrv.RunJanitor(context.Background())
	})
	mustAddCron(c, "*/10 * * * *", func() {
		log.Println("Running job: JanitorEmail")
		go app.MailSenderSrv.RunSending(context.Background())
	})
	mustAddCron(c, "* * * * *", func() {
		log.Println("Running job: SendNotification")
		go app.NotificationSrv.SendBatch()
	})
	c.Start()

	v2api := r.Group("/api/v2")
	{
		public := v2api.Group("")
		{
			auth.RegisterRoutesUnauth(app, public)
			files.RegisterRoutesUnauth(app, public)
		}
		private := v2api.Group("", middlewares.AuthMiddleware(app))
		{
			questions.RegisterRoutes(app, private)
			auth.RegisterRoutes(app, private)
			chapters.RegisterRoutes(app, private)
			files.RegisterRoutes(app, private)
			categories.RegisterRoutes(app, private)
			courses.RegisterRoutes(app, private)
			users.RegisterRoutes(app, private)
			templates.RegisterRoutes(app, private)
			course_items.RegisterRoutes(app, private)
			course_item_terms.RegisterRoutes(app, private)
			tests.RegisterRoutes(app, private)
			print.RegisterRoutes(app, private)
			classes.RegisterRoutes(app, private)
			activities.RegisterRoutes(app, private)
			recognizer.RegisterRoutes(app, private)
			support.RegisterRoutes(app, private)
			announcements.RegisterRoutes(app, private)
			autobonus.RegisterRoutes(app, private)
			export.RegisterRoutes(app, private)
			emails.RegisterRoutes(app, private)
			maintenance.RegisterRoutes(app, private)
		}
	}

	r.POST("/api/v2/track", func(c *gin.Context) {
		logEntry := models.GetAccesLogEntry(c)
		logEntry.Method = "TRACE"

		//Try to find user id
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(200, nil)
			return
		}

		if strings.HasPrefix(authHeader, "Bearer at_") {
			accessToken := tokens.AccessToken{}
			err := accessToken.Parse(strings.TrimPrefix(authHeader, "Bearer at_"), true)

			if err == nil {
				logEntry.TokenID = &accessToken.TokenID
				logEntry.UserID = &accessToken.UserID
			}
		}

		c.JSON(200, nil)
	})

	r.NoRoute(func(c *gin.Context) {
		err := common.ErrorResponse{
			Code:    404,
			Message: "Requested endpoint not found",
		}
		c.JSON(err.Code, err)
	})

	r.NoMethod(func(c *gin.Context) {
		err := common.ErrorResponse{
			Code:    405,
			Message: "Requested method not found",
		}
		c.JSON(err.Code, err)
	})

	swagger.RegisterSwagger(r)

	if initializers.GlobalAppConfig.PROTOCOL == "https" {
		addr := ":" + strconv.Itoa(int(initializers.GlobalAppConfig.PORT))
		cert, err := certstore.LoadCertCommon(initializers.GlobalAppConfig.CERTPATH, initializers.GlobalAppConfig.CERTPASS)
		if err != nil {
			panic(err.Error())
		}

		tlsConfig := &tls.Config{
			Certificates: []tls.Certificate{*cert},
		}

		server := &http.Server{
			Addr:      addr,
			Handler:   r,
			TLSConfig: tlsConfig,
		}

		log.Println("Listening and serving HTTPS on " + addr + "\n")
		if err := server.ListenAndServeTLS("", ""); err != nil {
			log.Fatalf("server failed: %v", err)
		}
	} else {
		r.Run()
	}
}

func mustAddCron(c *cron.Cron, spec string, cmd func()) {
	if _, err := c.AddFunc(spec, cmd); err != nil {
		log.Fatalf("invalid cron spec %q: %v", spec, err)
	}
}
