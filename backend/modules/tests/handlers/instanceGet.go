package handlers

import (
	"encoding/json"
	"time"

	"elogika.vsb.cz/backend/initializers"
	"elogika.vsb.cz/backend/models"
	authdtos "elogika.vsb.cz/backend/modules/auth/dtos"
	"elogika.vsb.cz/backend/modules/common"
	"elogika.vsb.cz/backend/modules/common/enums"
	"elogika.vsb.cz/backend/modules/tests/dtos"
	"elogika.vsb.cz/backend/modules/tests/helpers"
	"elogika.vsb.cz/backend/repositories"
	services_course_item "elogika.vsb.cz/backend/services/courseItem"
	services_test "elogika.vsb.cz/backend/services/test"
	"elogika.vsb.cz/backend/utils"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type TestInstanceGetResponse struct {
	InstanceData dtos.TestInstanceDTO `json:"instanceData"`
}

// @Summary Gets test instance for user during active test
// @Description Contain additional checks to prevent cheating. Use only for live tests
// @Tags Tests
// @Security ApiKeyAuth
// @Accept  json
// @Produce  json
// @Param courseId path int true "ID of the corresponding course"
// @Param instanceId path int true "ID of the corresponding test instance"
// @Success 200 {object} TestInstanceGetResponse "Successful operation"
// @Failure 400 {object} common.ErrorResponse "Invalid resource or patch"
// @Failure 403 {object} common.ErrorResponse "Permission or atuhentication errors"
// @Failure 500 {object} common.ErrorResponse "Fatal failure"
// @Router /api/v2/tests/{instanceId} [GET]
func TestInstanceGet(c *gin.Context, userData authdtos.LoggedUserDTO, userRole enums.CourseUserRoleEnum) *common.ErrorResponse {
	// Load request data
	err, params, _ := utils.GetRequestData[
		struct {
			InstanceID uint `uri:"instanceId" binding:"required"`
		},
		any,
	](c)
	if err != nil {
		return err
	}

	if userRole != enums.CourseUserRoleStudent {
		return &common.ErrorResponse{
			Code:    403,
			Message: "User is not a student",
		}
	}

	// TODO validate from here

	nowTime := time.Now()

	testRepo := repositories.NewTestRepository()

	var testInstance *models.TestInstance
	if err := utils.Transaction(initializers.DB, func(tx *gorm.DB) error {
		testInstance, err = testRepo.GetTestInstanceByID(tx, params.InstanceID, userData.ID, nil, true, true, nil, &userData.ID)
		if err != nil {
			return err
		}

		if testInstance.State == enums.TestInstanceStateActive && testInstance.CourseItem.TestDetail.IPRanges != "" {
			if !utils.IsIPAllowed(testInstance.CourseItem.TestDetail.IPRanges, c.ClientIP()) {
				if err := tx.Create(&models.TestInstanceEvent{
					TestInstanceID: params.InstanceID,
					UserID:         userData.ID,
					OccuredAt:      nowTime,
					ReceivedAt:     nowTime,
					EventSource:    enums.TestInstanceEventSourceServer,
					EventType:      enums.TestInstanceEventTypeInvalidIP,
					EventData:      json.RawMessage(c.ClientIP()),
				}).Error; err != nil {
					return &common.ErrorResponse{
						Code:    500,
						Message: "Failed to insert log report",
					}
				}
				return &common.ErrorResponse{
					Code:    403,
					Message: "IP is not in range of allowed IPs",
				}
			}
		}

		// If test active, append token
		if testInstance.State == enums.TestInstanceStateActive {
			testInstance.LastSessionToken = uuid.NewString()
			testInstance.SessionTokens = append(testInstance.SessionTokens, testInstance.LastSessionToken)

			eventData, _ := json.Marshal(map[string]interface{}{
				"IpAddr": c.ClientIP(),
				"Token":  testInstance.LastSessionToken,
			})

			if err := tx.Create(&models.TestInstanceEvent{
				TestInstanceID: params.InstanceID,
				UserID:         userData.ID,
				OccuredAt:      time.Now(),
				ReceivedAt:     time.Now(),
				EventSource:    enums.TestInstanceEventSourceServer,
				EventType:      enums.TestInstanceEventTypeTestOpenRequest,
				EventData:      eventData,
			}).Error; err != nil {
				return &common.ErrorResponse{
					Code:    500,
					Message: "Failed to insert log report",
				}
			}
			if err := tx.
				Select("last_session_token", "session_tokens").
				Save(&testInstance).Error; err != nil {
				return &common.ErrorResponse{
					Code:    500,
					Message: "Failed to generate session token",
				}
			}
		}

		return nil
	}); err != nil {
		return err
	}

	if testInstance.State == enums.TestInstanceStateActive && testInstance.IsExpired(time.Now()) {
		if err := utils.Transaction(initializers.DB, func(tx *gorm.DB) error {
			nowTime := time.Now()
			testInstance.State = enums.TestInstanceStateFinished
			testInstance.EndedAt = &nowTime

			if err := tx.Save(&testInstance).Error; err != nil {
				return &common.ErrorResponse{
					Code:    500,
					Message: "Failed to save answers for question",
					Details: err.Error(),
				}
			}

			// Sums all partial points
			courseItemService := services_course_item.NewCourseItemService(repositories.NewCourseItemRepository())
			testService := services_test.NewTestService(repositories.NewTestRepository(), courseItemService)
			_, _, err = testService.EvaluateInstance(tx, testInstance.ID, nil, true)
			if err != nil {
				return err
			}

			// The cron job only picks up ACTIVE tests, so once this request has finished the
			// instance nobody else would recompute the student's selected result.
			return courseItemService.RepickAllResults(tx, testInstance.CourseItem.CourseID, testInstance.ParticipantID)
		}); err != nil {
			return err
		}

		testInstance, err = testRepo.GetTestInstanceByID(initializers.DB, params.InstanceID, userData.ID, nil, true, true, nil, &userData.ID)
		if err != nil {
			return err
		}
	}

	filesToken, err := helpers.GetFilesTokenFromInstance(c, userData.ID, testInstance, false)
	if err != nil {
		return err
	}

	c.JSON(200, TestInstanceGetResponse{
		InstanceData: dtos.TestInstanceDTO{}.From(
			testInstance,
			filesToken,
			false,
		),
	})

	return nil
}
