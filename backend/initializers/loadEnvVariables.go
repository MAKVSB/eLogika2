package initializers

import (
	"log"
	"os"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

var GlobalAppConfig *AppConfig

type AppConfig struct {
	PORT                      int64
	MODE                      string
	PROTOCOL                  string
	CERTMODE                  string // "STORE" | "PFX" | "PAIR"
	CERTNAME                  *string
	CERTPATH                  *string
	CERTPASS                  *string
	PLATFORM                  string
	GIN_RELEASE_MODE          bool
	DB_URL                    string
	DB_DEBUG                  bool
	ACCESS_SECRET             []byte
	ACCESS_LENGTH             time.Duration
	REFRESH_SECRET            []byte
	REFRESH_LENGTH            time.Duration
	API_SECRET                []byte
	API_LENGTH                time.Duration
	ACCESS_TOKEN_REVOKE_SYNC  bool
	UPLOADS_DESTINATION       string
	INBUS_BASE_URL            string
	INBUS_CLIENT_ID           string
	INBUS_CLIENT_SECRET       string
	ATTENDANCE_BASE_URL       string
	ATTENDANCE_TOKEN          string
	MAX_COURSEITEM_TREE_DEPTH int
	UPDATER_PATH              string

	SMTP_HOST   string
	SMTP_PORT   int64
	SMTP_USER   string
	SMTP_PASS   string
	SMTP_FROM   string
	EMAIL_RPS   float64 //Rate limiting emails per second
	EMAIL_BURST int64   // How many at once
}

func LoadEnvVariables(filePaths *string) {
	if filePaths != nil {
		err := godotenv.Load(*filePaths)
		if err != nil {
			log.Println("Warning: .env file not found, continuing with system env vars")
		}
	} else {
		err := godotenv.Load()
		if err != nil {
			log.Println("Warning: .env file not found, continuing with system env vars")
		}
	}

	GlobalAppConfig = &AppConfig{
		PORT:                      getEnvInt("PORT", 8080),
		MODE:                      getEnv("MODE", "prod"),
		PROTOCOL:                  getEnv("PROTOCOL", "https"),
		CERTMODE:                  getEnv("CERTMODE", ""), // "STORE" | "PFX" | "PAIR"
		CERTNAME:                  getEnvNilable("CERTNAME"),
		CERTPATH:                  getEnvNilable("CERTPATH"),
		CERTPASS:                  getEnvNilable("CERTPASS"),
		PLATFORM:                  getEnvPlatform("PLATFORM"),
		GIN_RELEASE_MODE:          getEnvBool("GIN_RELEASE_MODE", false),
		DB_URL:                    getEnv("DB_URL", ""),
		DB_DEBUG:                  getEnvBool("DB_DEBUG", false),
		ACCESS_SECRET:             []byte(getEnv("ACCESS_SECRET", "")),
		ACCESS_LENGTH:             parseAdvancedDuration("ACCESS_LENGTH", time.Minute*15),
		REFRESH_SECRET:            []byte(getEnv("REFRESH_SECRET", "")),
		REFRESH_LENGTH:            parseAdvancedDuration("REFRESH_LENGTH", time.Hour*24*7),
		API_SECRET:                []byte(getEnv("REFRESH_SECRET", "")),
		API_LENGTH:                parseAdvancedDuration("API_LENGTH", time.Hour*24*30),
		ACCESS_TOKEN_REVOKE_SYNC:  getEnvBool("ACCESS_TOKEN_REVOKE_SYNC", false),
		UPLOADS_DESTINATION:       getEnv("UPLOADS_DESTINATION", "./uploads"),
		INBUS_BASE_URL:            getEnv("INBUS_BASE_URL", "https://inbus.vsb.cz/"),
		INBUS_CLIENT_ID:           getEnv("INBUS_CLIENT_ID", ""),
		INBUS_CLIENT_SECRET:       getEnv("INBUS_CLIENT_SECRET", ""),
		ATTENDANCE_BASE_URL:       getEnv("ATTENDANCE_BASE_URL", "https://elogika.vsb.cz/evidence/"),
		ATTENDANCE_TOKEN:          getEnv("ATTENDANCE_TOKEN", ""),
		MAX_COURSEITEM_TREE_DEPTH: 5,
		UPDATER_PATH:              getEnv("UPDATER_PATH", "../updater.exe"),

		SMTP_HOST:   getEnv("SMTP_HOST", ""),
		SMTP_PORT:   getEnvInt("SMTP_PORT", 587),
		SMTP_USER:   getEnv("SMTP_USER", ""),
		SMTP_PASS:   getEnv("SMTP_PASS", ""),
		SMTP_FROM:   getEnv("SMTP_FROM", ""),
		EMAIL_RPS:   getEnvFloat("EMAIL_RPS", 10),
		EMAIL_BURST: getEnvInt("EMAIL_BURST", 5),
	}

	loadServerTimezone()
}

// loadServerTimezone pins time.Local to the school's timezone, so time.Now()
// and .Local() produce consistent, deterministic results no matter what
// timezone the host OS/container happens to be configured with (dev machine,
// CI, prod server may all differ otherwise).
// appTimezone must stay fixed regardless of the ambient TZ env var the host
// OS/container may already export (common on deploy platforms/CI), otherwise
// time.Local silently diverges from the frontend's hardcoded APP_TIMEZONE
// ('Europe/Prague' in frontend/src/lib/utils.ts), causing printed times to
// disagree with what the app displays.
const appTimezone = "Europe/Prague"

func loadServerTimezone() {
	tzName := appTimezone
	loc, err := time.LoadLocation(tzName)
	if err != nil {
		log.Printf("Warning: could not load timezone %q, falling back to UTC: %v", tzName, err)
		loc = time.UTC
	}
	time.Local = loc
}

func getEnv(key string, fallback string) string {
	val := os.Getenv(key)
	if val == "" {
		return fallback
	}
	return val
}

func getEnvNilable(key string) *string {
	val := os.Getenv(key)
	if val == "" {
		return nil
	}
	return &val
}

func getEnvInt(key string, fallback int64) int64 {
	val := os.Getenv(key)
	if i, err := strconv.ParseInt(val, 10, 64); err == nil {
		return i
	}
	return fallback
}

func getEnvFloat(key string, fallback float64) float64 {
	val := os.Getenv(key)
	if i, err := strconv.ParseFloat(val, 64); err == nil {
		return i
	}
	return fallback
}

func getEnvBool(key string, fallback bool) bool {
	val := strings.ToLower(os.Getenv(key))
	if val == "true" || val == "1" {
		return true
	}
	if val == "false" || val == "0" {
		return false
	}
	return fallback
}

func getEnvPlatform(key string) string {
	val := os.Getenv(key)
	if val == "" || val == "AUTO" {
		return runtime.GOOS
	}
	return val
}

func parseAdvancedDuration(key string, fallback time.Duration) time.Duration {
	input := getEnv(key, "")

	re := regexp.MustCompile(`(?i)(\d+)([smhdw])`)
	matches := re.FindAllStringSubmatch(input, -1)

	var total time.Duration
	unitMap := map[string]time.Duration{
		"s": time.Second,
		"m": time.Minute,
		"h": time.Hour,
		"d": time.Hour * 24,
		"w": time.Hour * 24 * 7,
	}

	for _, match := range matches {
		val, err := strconv.Atoi(match[1])
		if err != nil {
			return fallback
		}
		unit := strings.ToLower(match[2])
		multiplier, ok := unitMap[unit]
		if !ok {
			return fallback
		}
		total += time.Duration(val) * multiplier
	}

	return total
}
