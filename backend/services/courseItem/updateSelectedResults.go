package services_course_item

import (
	"time"

	"elogika.vsb.cz/backend/models"
	"elogika.vsb.cz/backend/modules/common"
	"elogika.vsb.cz/backend/modules/common/enums"
	"elogika.vsb.cz/backend/repositories"
	services_autobonus "elogika.vsb.cz/backend/services/autobonus"
	"elogika.vsb.cz/backend/utils"
	"gorm.io/gorm"
)

// #region CourseItemResult

type CourseItemResult struct {
	CourseItem      *models.CourseItem         `json:"courseItem"`
	Points          float64                    `json:"points"`
	RequirementsMet bool                       `json:"requirementsMet"`
	Results         []*models.CourseItemResult `json:"-"`
	Children        []*CourseItemResult        `json:"children"`
}

type CourseItemResultPoints struct {
	Points          float64
	RequirementsMet bool
}

func (res *CourseItemResult) Flatten() map[uint]CourseItemResultPoints {
	pointsPerItem := make(map[uint]CourseItemResultPoints)
	var walk func(n *CourseItemResult)
	walk = func(n *CourseItemResult) {
		pointsPerItem[n.CourseItem.ID] = CourseItemResultPoints{
			Points:          n.Points,
			RequirementsMet: n.RequirementsMet,
		}
		for _, c := range n.Children {
			walk(c)
		}
	}

	walk(res)
	return pointsPerItem
}

func (res *CourseItemResult) Find(searchedId uint) *CourseItemResult {
	if res.CourseItem.ID == searchedId {
		return res
	}

	for _, v := range res.Children {
		tmp := v.Find(searchedId)
		if tmp != nil {
			return tmp
		}
	}
	return nil
}

// #endregion CourseItemResult

func (cis courseItemService) RepickAllResults(dbRef *gorm.DB, courseId uint, userId uint) *common.ErrorResponse {
	var courseItemIDs []uint
	if err := dbRef.
		Model(&models.CourseItem{}).
		Where("course_id = ?", courseId).
		Pluck("id", &courseItemIDs).Error; err != nil {
		return &common.ErrorResponse{
			Code:    500,
			Message: "Failed to get course items",
			Details: err.Error(),
		}
	}

	if err := dbRef.
		Model(&models.CourseItemResult{}).
		Unscoped().
		Where("course_item_id in ?", courseItemIDs).
		Where("student_id = ?", userId).
		Omit("updated_at").
		Update("selected", false).Error; err != nil {
		return &common.ErrorResponse{
			Code:    500,
			Message: "Failed to unselect results",
			Details: err.Error(),
		}
	}

	globalResult, err := cis.PickResults(dbRef, courseId, userId, nil, nil)
	if err != nil {
		return err
	}

	for _, result := range globalResult.Results {
		if err := dbRef.
			Model(&result).
			Omit("updated_at").
			Update("selected", true).Error; err != nil {
			return &common.ErrorResponse{
				Code:    500,
				Message: "Failed to select result",
				Details: err.Error(),
			}
		}
	}

	autobonusService := services_autobonus.NewAutobonusService(repositories.NewAutobonusRepository())
	err = autobonusService.SplitBonusPoints(dbRef, courseId, userId)
	if err != nil {
		return &common.ErrorResponse{
			Code:    500,
			Message: "Failed to count bonus points",
			Details: "Answers have been correctly saved",
		}
	}

	return nil
}

func (cis courseItemService) PickResults(dbRef *gorm.DB, courseId uint, studentId uint, termId *uint, courseItemId *uint) (*CourseItemResult, *common.ErrorResponse) {
	termRepo := repositories.NewTermRepository()

	joinedTerms, err := termRepo.ListJoinedTermsIDs(dbRef, studentId)
	if err != nil {
		return nil, err
	}

	rootFilters := func(db *gorm.DB) *gorm.DB {
		return db.Preload("Terms", func(db *gorm.DB) *gorm.DB {
			query := db.Preload("Results", func(db *gorm.DB) *gorm.DB {
				return db.
					Where("student_id = ?", studentId).
					Preload("TestInstance").
					Preload("ActivityInstance")
			})

			if termId != nil {
				return query.
					Where("id = ?", termId)
			} else {
				return query.
					Where("id in ?", joinedTerms)
			}
		})
	}

	var rootItem *models.CourseItem

	if courseItemId == nil {
		rootItem, err = cis.LoadTreeCourse(dbRef, courseId, studentId, enums.CourseUserRoleStudent, &rootFilters, &rootFilters)
	} else {
		rootItem, err = cis.LoadTree(dbRef, courseId, *courseItemId, studentId, enums.CourseUserRoleStudent, &rootFilters, &rootFilters)
	}
	if err != nil {
		return nil, err
	}

	// Depth first unification of inner terms to the most outer one
	unifyTreeTerms(rootItem)

	return BuildResultTree(rootItem, studentId), nil
}

// kde potřebuju počítat body a jak upravit kód:
// 1. Přepočet bodů v pro všechny položku kurzu
// Základní kód
// 2. Výsledky termínu
// Při načítání přihlášených termínů přidat if aby načet pouze vybraný termín
// (optimalizace) Jako root item mi stačí použít item toho deného termínu
// Funkce pro výběr selected termínů nesmí žádný termín označovat

func BuildResultTree(courseItem *models.CourseItem, studentId uint) *CourseItemResult {
	if len(courseItem.Terms) != 0 {
		return pickTermResult(courseItem, studentId)
	} else if len(courseItem.Children) != 0 {
		itemResult := &CourseItemResult{
			CourseItem:      courseItem,
			Points:          0,
			RequirementsMet: true,
		}
		optionalItemsCompleted := uint(0)

		// If type == "group", children are not empty
		for _, childCourseItem := range courseItem.Children {
			childResult := BuildResultTree(childCourseItem, studentId)
			if childResult == nil {
				continue
			}
			// If not inner object requirements met, its parent reqiurements are also not met
			if !childResult.RequirementsMet {
				itemResult.RequirementsMet = false
			}
			if childCourseItem.IncludeInResults {
				itemResult.Points += childResult.Points
			}
			// If child is not mandatory and anyresult exists
			if !childCourseItem.Mandatory && childResult.Results != nil {
				optionalItemsCompleted++
			}
			itemResult.Children = append(itemResult.Children, childResult)
			itemResult.Results = append(itemResult.Results, childResult.Results...)
		}
		itemResult.Points = utils.Round(itemResult.Points, 2)
		itemResult.Points = clampNegative(itemResult.Points, courseItem.AllowNegative)
		itemResult.Points = min(itemResult.Points, float64(courseItem.PointsMax))

		// Minimum points not met
		if itemResult.Points < float64(courseItem.PointsMin) {
			itemResult.RequirementsMet = false
		}

		// Not enough optional items completed
		if courseItem.GroupDetail.Choice && optionalItemsCompleted < courseItem.GroupDetail.ChooseMin {
			itemResult.RequirementsMet = false
		}

		return itemResult
	} else {
		return &CourseItemResult{
			CourseItem:      courseItem,
			Points:          0,
			RequirementsMet: courseItem.PointsMin == 0 && !courseItem.Mandatory,
		}
	}
}

func pickTermResult(courseItem *models.CourseItem, studentId uint) *CourseItemResult {
	switch courseItem.EvaluateByAttempt {
	case enums.EvaluateByAttemptBest:
		var bestTerm *CourseItemResult
		var bestTermActiveFrom *time.Time

		for _, term := range courseItem.Terms {
			termResults := makeCourseItemResults(term.Results, courseItem, studentId)
			if termResults == nil {
				continue
			}

			if bestTerm == nil {
				bestTerm = termResults
				bestTermActiveFrom = &term.ActiveFrom
			} else {
				// Replace if points are better, or points are same at later term
				if termResults.Points > bestTerm.Points || (termResults.Points >= bestTerm.Points && term.ActiveFrom.After(*bestTermActiveFrom)) {
					// If already found term with met requirements, replace only if better also has requirements met
					if bestTerm.RequirementsMet {
						if !termResults.RequirementsMet {
							continue
						}
					}

					bestTerm = termResults
					bestTermActiveFrom = &term.ActiveFrom
				}
			}
		}

		if bestTerm != nil {
			return bestTerm
		}
	case enums.EvaluateByAttemptLast:
		var lastTerm *models.Term
		for _, term := range courseItem.Terms {
			if lastTerm == nil || term.ActiveFrom.After(lastTerm.ActiveFrom) {
				lastTerm = term
			}
		}

		if lastTerm != nil {
			return makeCourseItemResults(lastTerm.Results, courseItem, studentId)
		}
	}

	return makeCourseItemResults(nil, courseItem, studentId)
}

func makeCourseItemResults(termResults []*models.CourseItemResult, courseItem *models.CourseItem, studentId uint) *CourseItemResult {
	if courseItem == nil {
		return nil
	}

	tempTermResult := &CourseItemResult{
		CourseItem:      courseItem,
		Points:          0,
		RequirementsMet: true,
	}

	switch courseItem.Type {
	case enums.CourseItemTypeGroup:
		optionalItemsCompleted := uint(0)

		// If type == "group", children are not empty
		for _, childCourseItem := range courseItem.Children {
			innerTempTermResult := makeCourseItemResults(termResults, childCourseItem, studentId)
			if innerTempTermResult == nil {
				continue
			}
			// If not inner object requirements met, its parent reqiurements are also not met
			if !innerTempTermResult.RequirementsMet {
				tempTermResult.RequirementsMet = false
			}
			if childCourseItem.IncludeInResults {
				tempTermResult.Points += innerTempTermResult.Points
			}
			// If child is not mandatory and anyresult exists
			if !childCourseItem.Mandatory && innerTempTermResult.Results != nil {
				optionalItemsCompleted++
			}
			tempTermResult.Children = append(tempTermResult.Children, innerTempTermResult)
			tempTermResult.Results = append(tempTermResult.Results, innerTempTermResult.Results...)
		}

		tempTermResult.Points = utils.Round(tempTermResult.Points, 2)
		tempTermResult.Points = clampNegative(tempTermResult.Points, courseItem.AllowNegative)
		tempTermResult.Points = min(tempTermResult.Points, float64(courseItem.PointsMax))

		// Minimum points not met
		if tempTermResult.Points < float64(courseItem.PointsMin) {
			tempTermResult.RequirementsMet = false
		}

		// Not enough optional items completed
		if courseItem.GroupDetail.Choice && optionalItemsCompleted < courseItem.GroupDetail.ChooseMin {
			tempTermResult.RequirementsMet = false
		}
	case enums.CourseItemTypeActivity, enums.CourseItemTypeTest:
		pickedResult := pickResult(termResults, courseItem.ID, courseItem.EvaluateByAttempt, studentId)
		if pickedResult == nil {
			if courseItem.Mandatory {
				tempTermResult.RequirementsMet = false
			}
			tempTermResult.Points = 0.0
		} else {
			tempTermResult.Points = utils.Round(pickedResult.Points+pickedResult.BonusPoints, 2)
			tempTermResult.Points = clampNegative(tempTermResult.Points, courseItem.AllowNegative)
			tempTermResult.Points = min(tempTermResult.Points, float64(courseItem.PointsMax))
			if tempTermResult.Points < float64(courseItem.PointsMin) {
				tempTermResult.RequirementsMet = false
			}
			tempTermResult.Results = append(tempTermResult.Results, pickedResult)
		}
	}

	return tempTermResult
}

func pickResult(results []*models.CourseItemResult, courseItemID uint, strategy enums.EvaluateByAttemptEnum, studentId uint) *models.CourseItemResult {
	var pickedResult *models.CourseItemResult
	pickedResultPoints := 0.0

	for _, result := range results {
		if result.StudentID == studentId && result.CourseItemID == courseItemID {
			resultPoints := result.Points + result.BonusPoints
			if result.TestInstanceID != nil && !countsTowardsSelection(result.TestInstance) {
				continue
			}

			if pickedResult == nil {
				pickedResult = result
				pickedResultPoints = resultPoints
			} else {
				switch strategy {
				case enums.EvaluateByAttemptBest:
					if resultPoints > pickedResultPoints {
						pickedResult = result
						pickedResultPoints = resultPoints
					}
				case enums.EvaluateByAttemptLast:
					if result.TargetTime.After(pickedResult.TargetTime) {
						pickedResult = result
						pickedResultPoints = resultPoints
					}
				}
			}
		}
	}

	return pickedResult
}

// countsTowardsSelection reports whether a test attempt takes part in picking the counted
// result: only FINISHED and EXPIRED instances do. READY (e.g. a paper test nobody has saved
// yet) and ACTIVE (still being written) attempts are left out. Keep in sync with
// listForStudent, which hides the points of attempts that don't count.
func countsTowardsSelection(testInstance *models.TestInstance) bool {
	if testInstance == nil {
		return false
	}
	return testInstance.State == enums.TestInstanceStateFinished || testInstance.State == enums.TestInstanceStateExpired
}

func unifyTreeTerms(childItems *models.CourseItem) {
	if len(childItems.Terms) != 0 {
		for _, innerChild := range childItems.Children {
			unifyInnerTreeTerms(innerChild, &childItems.Terms)
		}
	} else {
		for _, innerChild := range childItems.Children {
			unifyTreeTerms(innerChild)
		}
	}
}

func unifyInnerTreeTerms(childItem *models.CourseItem, copyTo *[]*models.Term) {
	for _, childTerm := range childItem.Terms {
		nearestTerm := findNearestTerm(childTerm.ActiveFrom, copyTo)
		// Ošetření: Pokud termín nenajdeme, ignorujeme (podle zadání)
		if nearestTerm != nil {
			nearestTerm.Results = append(nearestTerm.Results, childTerm.Results...)
		}
	}
	for _, innerChild := range childItem.Children {
		unifyInnerTreeTerms(innerChild, copyTo)
	}
}

func findNearestTerm(attemptDate time.Time, groupTerms *[]*models.Term) *models.Term {
	var bestTerm *models.Term
	for _, term := range *groupTerms {
		// Hledáme nejpozdější termín, který je stále PŘED (nebo v den) pokusu
		if !term.ActiveFrom.After(attemptDate) {
			if bestTerm == nil || term.ActiveFrom.After(bestTerm.ActiveFrom) {
				bestTerm = term
			}
		}
	}
	return bestTerm
}
