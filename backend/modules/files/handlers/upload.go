package handlers

import (
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"elogika.vsb.cz/backend/app"
	"elogika.vsb.cz/backend/initializers"
	"elogika.vsb.cz/backend/models"
	authdtos "elogika.vsb.cz/backend/modules/auth/dtos"
	"elogika.vsb.cz/backend/modules/common"
	"elogika.vsb.cz/backend/modules/common/enums"
	"elogika.vsb.cz/backend/utils"
	"github.com/gin-gonic/gin"
)

const (
	// MaxFileSize is the maximum allowed file size (20MB)
	MaxFileSize = 20 << 20 // 20 * 1024 * 1024 = 20,971,520 bytes
)

// AllowedExtensions maps file extensions to their allowed MIME types
var AllowedExtensions = map[string][]string{
	// Images
	".jpg":  {"image/jpeg"},
	".jpeg": {"image/jpeg"},
	".png":  {"image/png"},
	".gif":  {"image/gif"},
	".webp": {"image/webp"},
	".svg":  {"image/svg+xml"},
	".bmp":  {"image/bmp"},
	".ico":  {"image/x-icon"},
	".tiff": {"image/tiff"},
	".tif":  {"image/tiff"},
	// Documents
	".pdf":  {"application/pdf"},
	".doc":  {"application/msword"},
	".docx": {"application/vnd.openxmlformats-officedocument.wordprocessingml.document"},
	".xls":  {"application/vnd.ms-excel"},
	".xlsx": {"application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"},
	".ppt":  {"application/vnd.ms-powerpoint"},
	".pptx": {"application/vnd.openxmlformats-officedocument.presentationml.presentation"},
	".odt":  {"application/vnd.oasis.opendocument.text"},
	".ods":  {"application/vnd.oasis.opendocument.spreadsheet"},
	".odp":  {"application/vnd.oasis.opendocument.presentation"},
	".rtf":  {"application/rtf"},
	// Text
	".txt":  {"text/plain"},
	".csv":  {"text/csv"},
	".json": {"application/json"},
	".xml":  {"application/xml", "text/xml"},
	".html": {"text/html"},
	".htm":  {"text/html"},
	".css":  {"text/css"},
	".js":   {"application/javascript", "text/javascript"},
	// Archives
	".zip": {"application/zip", "application/x-zip-compressed"},
	".rar": {"application/x-rar-compressed", "application/vnd.rar"},
	".7z":  {"application/x-7z-compressed"},
	".tar": {"application/x-tar"},
	".gz":  {"application/gzip"},
	".bz2": {"application/x-bzip2"},
	".xz":  {"application/x-xz"},
	// Audio
	".mp3":  {"audio/mpeg"},
	".wav":  {"audio/wav"},
	".ogg":  {"audio/ogg"},
	".flac": {"audio/flac"},
	".aac":  {"audio/aac"},
	".m4a":  {"audio/mp4", "audio/x-m4a"},
	".wma":  {"audio/x-ms-wma"},
	// Video
	".mp4":  {"video/mp4"},
	".avi":  {"video/x-msvideo"},
	".mov":  {"video/quicktime"},
	".wmv":  {"video/x-ms-wmv"},
	".webm": {"video/webm"},
	".mkv":  {"video/x-matroska"},
	// Code / Data
	".go":   {"text/x-go", "text/plain"},
	".py":   {"text/x-python", "text/plain"},
	".java": {"text/x-java-source", "text/plain"},
	".c":    {"text/x-c", "text/plain"},
	".cpp":  {"text/x-c++", "text/plain"},
	".h":    {"text/x-c", "text/plain"},
	".rs":   {"text/rust", "text/plain"},
	".ts":   {"application/typescript", "text/plain"},
	".tsx":  {"application/typescript", "text/plain"},
	".jsx":  {"text/jsx", "text/plain"},
	".sql":  {"application/sql", "text/plain"},
	".md":   {"text/markdown", "text/plain"},
	".yaml": {"application/x-yaml", "text/plain"},
	".yml":  {"application/x-yaml", "text/plain"},
	".toml": {"application/toml", "text/plain"},
	".pl":   {"application/prolog", "text/plain"},
}

// AllowedMimeTypes is a set of all allowed MIME types for quick lookup
var AllowedMimeTypes map[string]bool

func init() {
	AllowedMimeTypes = make(map[string]bool)
	for _, mimeTypes := range AllowedExtensions {
		for _, mimeType := range mimeTypes {
			AllowedMimeTypes[mimeType] = true
		}
	}
}

// validateFileExtension checks if the file extension is allowed
func validateFileExtension(ext string) bool {
	_, ok := AllowedExtensions[ext]
	return ok
}

// validateMimeType checks if the MIME type matches the file extension
func validateMimeType(ext, mimeType string) bool {
	allowedTypes, ok := AllowedExtensions[ext]
	if !ok {
		return false
	}
	for _, allowed := range allowedTypes {
		if strings.EqualFold(allowed, mimeType) {
			return true
		}
	}
	return false
}

// detectMimeType detects the actual MIME type from file content
func detectMimeType(file multipart.File) (string, error) {
	// Read first 512 bytes for MIME detection
	buffer := make([]byte, 512)
	_, err := file.Read(buffer)
	if err != nil && err != io.EOF {
		return "", err
	}
	// Reset file pointer to beginning
	_, err = file.Seek(0, io.SeekStart)
	if err != nil {
		return "", err
	}
	// Detect content type
	contentType := http.DetectContentType(buffer)
	return strings.Split(contentType, ";")[0], nil
}

// @Description Request to upload a file
type FileUploadRequest struct {
	ReferencingEntityType string `json:"referencingEntityType"` // Type of the resource the file is connected to
	ReferencingEntity     uint   `json:"referencingEntity"`     // ID of the resource the file is connected to
}

// @Description Reference to uploaded file
type FileUploadResponse struct {
	ID           uint   `json:"id"`
	Filename     string `json:"filename"`
	OriginalName string `json:"originalName"`
	FileToken    string `json:"fileToken"`
}

// @Summary Upload new file
// @Tags Files
// @Security ApiKeyAuth
// @Accept  json
// @Produce  json
// @Param body body FileUploadRequest true "New data for chapter"
// @Success 200 {object} FileUploadResponse "Successful operation"
// @Failure 400 {object} common.ErrorResponse "Invalid resource or patch"
// @Failure 403 {object} common.ErrorResponse "Permission or atuhentication errors"
// @Failure 422 {object} common.ErrorResponse "Data validation errors"
// @Failure 500 {object} common.ErrorResponse "Fatal failure"
// @Router /api/v2/courses/{courseId}/files [post]
func FileUpload(app *app.App, c *gin.Context, userData authdtos.LoggedUserDTO, role enums.CourseUserRoleEnum) *common.ErrorResponse {
	if role == enums.CourseUserRoleStudent {
		// Special check for students which can only upload to activities
		// Intent and ResourceID must be specified in searchParams
		errRet := common.ErrorResponse{
			Code:    403,
			Message: "Not enough permissions",
			Details: "Code: 63",
		}

		intent := c.Query("intent")
		resourceId := c.Query("resourceid")
		switch enums.FileIntentEnum(intent) {
		case enums.FileIntentActivityResult:
			if resourceId != "" && resourceId != "0" {
				var activityInstance models.ActivityInstance
				if err := initializers.DB.
					Preload("Term").
					Where("id = ?", resourceId).
					Find(&activityInstance).Error; err != nil {
					return &errRet
				}

				if activityInstance.ParticipantID != userData.ID {
					return &errRet
				}
				if activityInstance.Term == nil {
					return &errRet
				}
				if activityInstance.Term.ActiveFrom.After(time.Now()) || activityInstance.Term.ActiveTo.Before(time.Now()) {
					return &errRet
				}
			} else if err := checkActivityUploadWithoutInstance(app, c, userData.ID, role); err != nil {
				return err
			}
		case enums.FileIntentQuestionAnswer:
			var testInstance models.TestInstance
			if err := initializers.DB.Where("id", resourceId).Find(&testInstance).Error; err != nil {
				return &errRet
			}
			if testInstance.ParticipantID != userData.ID {
				return &errRet
			}
			if testInstance.IsExpired(time.Now()) {
				return &errRet
			}
		case enums.FileIntentSupport:

		default:
			return &errRet
		}
	}

	// TODO validate from here

	// Handle file upload itself
	file, header, err2 := c.Request.FormFile("file")
	if err2 != nil {
		return &common.ErrorResponse{
			Code:    400,
			Message: "Invalid file",
		}
	}
	defer file.Close()

	// Check file size (20MB limit)
	if header.Size > MaxFileSize {
		return &common.ErrorResponse{
			Code:    400,
			Message: "File size exceeds the maximum allowed size of 20MB",
		}
	}

	// Check file extension
	ext := strings.ToLower(filepath.Ext(header.Filename))
	if ext == "" || len(ext) > 10 {
		return &common.ErrorResponse{
			Code:    400,
			Message: "Invalid file extension",
		}
	}

	// Validate extension is in allowed list
	if !validateFileExtension(ext) {
		return &common.ErrorResponse{
			Code:    400,
			Message: "File type not allowed",
		}
	}

	// Detect actual MIME type from file content
	detectedMime, err := detectMimeType(file)
	if err != nil {
		return &common.ErrorResponse{
			Code:    400,
			Message: "Could not determine file type",
		}
	}

	// Validate detected MIME type matches extension
	if !validateMimeType(ext, detectedMime) {
		return &common.ErrorResponse{
			Code:    400,
			Message: "File content does not match its extension",
		}
	}

	// Generate a random UUID filename
	newFileName, err := utils.GenerateFileName(initializers.DB, ext)
	if err != nil {
		return &common.ErrorResponse{
			Code:    500,
			Message: "Failed to generate filename",
		}
	}

	// Create file
	out, err2 := os.Create(filepath.Join(initializers.GlobalAppConfig.UPLOADS_DESTINATION, newFileName))
	if err2 != nil {
		return &common.ErrorResponse{
			Code:    500,
			Message: "Could not save file to storage",
		}
	}
	defer out.Close()

	// Copy data
	size, err2 := io.Copy(out, file)
	if err2 != nil {
		return &common.ErrorResponse{
			Code:    500,
			Message: "Could not save file to storage",
		}
	}

	// Save to database for later linking
	uploaded := models.File{
		UserID:       userData.ID,
		OriginalName: header.Filename,
		StoredName:   newFileName,
		MIMEType:     header.Header.Get("Content-Type"),
		SizeBytes:    size,
		UploadedAt:   time.Now(),
	}

	if err := initializers.DB.Create(&uploaded).Error; err != nil {
		return &common.ErrorResponse{
			Code:    500,
			Message: "Could not save file to storage",
		}
	}

	filesToken, err3 := utils.GetFilesToken(c, userData.ID, []*models.File{&uploaded})
	if err3 != nil {
		return &common.ErrorResponse{
			Code:    500,
			Message: "Could not generate token",
		}
	}

	c.JSON(200, FileUploadResponse{
		ID:           uploaded.ID,
		Filename:     uploaded.StoredName,
		OriginalName: uploaded.OriginalName,
		FileToken:    filesToken,
	})

	return nil
}

// checkActivityUploadWithoutInstance authorises a student attaching a file to an activity they
// have not saved yet. Until the first save there is no ActivityInstance to own, so the upload
// carries the course item instead of an instance id and is checked against the student's active,
// joined terms - the same set the "available activities" list is built from. Creating the
// instance here is deliberately avoided: ActivityInstancePrepare spends one of the student's
// attempts, which attaching a file must not do.
func checkActivityUploadWithoutInstance(app *app.App, c *gin.Context, userID uint, userRole enums.CourseUserRoleEnum) *common.ErrorResponse {
	errRet := common.ErrorResponse{
		Code:    403,
		Message: "Not enough permissions",
		Details: "Code: 63",
	}

	courseID, err := strconv.ParseUint(c.Param("courseId"), 10, 64)
	if err != nil {
		return &errRet
	}
	courseItemID, err := strconv.ParseUint(c.Query("courseitemid"), 10, 64)
	if err != nil {
		return &errRet
	}

	terms, errResp := app.TermSrv.GetJoinedActiveTerms(initializers.DB, uint(courseID), userID)
	if errResp != nil {
		return errResp
	}

	// A term hangs off the course item the student signed up for, which is regularly a group
	// holding the activity rather than the activity itself, so the item has to be resolved
	// through the tree - exactly how ActivityInstancePrepare and the available-activities list
	// resolve it. Comparing term.CourseItemID directly would reject every nested activity.
	for _, term := range terms {
		itemTree, errResp := app.CourseItemSrv.LoadTree(initializers.DB, uint(courseID), term.CourseItemID, userID, userRole, nil, nil)
		if errResp != nil {
			// Not visible to this student (e.g. owned by a tutor that is not theirs); skip it
			// rather than failing the upload, same as ListAvailable does.
			if errResp.Code == 404 {
				continue
			}
			return errResp
		}

		if app.CourseItemSrv.FindInTree(itemTree, uint(courseItemID)) != nil {
			return nil
		}
	}

	return &errRet
}
