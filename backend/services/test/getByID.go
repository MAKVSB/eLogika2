package services_test

// func (r *TestService) GetTestByID(
// 	dbRef *gorm.DB,
// 	courseID uint,
// 	testID uint,
// 	userID uint,
// 	userRole enums.CourseUserRoleEnum,
// 	filters *(func(*gorm.DB) *gorm.DB),
// 	full bool,
// 	version *uint,
// ) (*models.Test, *common.ErrorResponse) {
// 	if userRole == enums.CourseUserRoleAdmin {
// 		return r.testRepo.GetTestByIDAdmin(dbRef, courseID, testID, userID, full, version)
// 	} else if userRole == enums.CourseUserRoleGarant {
// 		return r.testRepo.GetTestByIDGarant(dbRef, courseID, testID, userID, full, version)
// 	} else if userRole == enums.CourseUserRoleTutor {
// 		return r.testRepo.GetTestByIDTutor(dbRef, courseID, testID, userID, full, version)
// 	} else {
// 		return nil, &common.ErrorResponse{
// 			Code:    403,
// 			Message: "Not enough permissions",
// 			Details: "Code: 112",
// 		}
// 	}
// }
