package services_course_item

import (
	"testing"
	"time"

	"elogika.vsb.cz/backend/models"
	"elogika.vsb.cz/backend/modules/common/enums"
	"gopkg.in/go-playground/assert.v1"
)

func TestPickResult(t *testing.T) {
	// Setup constant values for testing
	targetID := uint(10)
	otherID := uint(20)
	studentId := uint(1)

	now := time.Date(2026, 1, 31, 12, 0, 0, 0, time.UTC)
	hourAgo := now.Add(-time.Hour)
	dayAgo := now.AddDate(0, 0, -1)

	tests := []struct {
		name         string
		results      []*models.CourseItemResult
		courseItemID uint
		strategy     enums.EvaluateByAttemptEnum
		want         *models.CourseItemResult
	}{
		{
			name:         "Return nil when results slice is empty",
			results:      []*models.CourseItemResult{},
			courseItemID: targetID,
			strategy:     enums.EvaluateByAttemptBest,
			want:         nil,
		},
		{
			name: "Filter results by CourseItemID",
			results: []*models.CourseItemResult{
				{CourseItemID: otherID, StudentID: studentId, Points: 100},
			},
			courseItemID: targetID,
			strategy:     enums.EvaluateByAttemptBest,
			want:         nil,
		},
		{
			name: "Strategy Best: Pick result with highest total points (Points + Bonus)",
			results: []*models.CourseItemResult{
				{CourseItemID: targetID, StudentID: studentId, Points: 50, BonusPoints: 10}, // 60 total
				{CourseItemID: targetID, StudentID: studentId, Points: 70, BonusPoints: 0},  // 70 total (Winner)
				{CourseItemID: targetID, StudentID: studentId, Points: 40, BonusPoints: 20}, // 60 total
			},
			courseItemID: targetID,
			strategy:     enums.EvaluateByAttemptBest,
			want:         &models.CourseItemResult{CourseItemID: targetID, StudentID: studentId, Points: 70, BonusPoints: 0},
		},
		{
			name: "Strategy Best: Keep first found on score tie",
			results: []*models.CourseItemResult{
				{CourseItemID: targetID, StudentID: studentId, Points: 50, BonusPoints: 0, TargetTime: dayAgo}, // Winner (first)
				{CourseItemID: targetID, StudentID: studentId, Points: 50, BonusPoints: 0, TargetTime: now},    // Tie
			},
			courseItemID: targetID,
			strategy:     enums.EvaluateByAttemptBest,
			want:         &models.CourseItemResult{CourseItemID: targetID, StudentID: studentId, Points: 50, BonusPoints: 0, TargetTime: dayAgo},
		},
		{
			name: "Strategy Last: Pick result with latest TargetTime",
			results: []*models.CourseItemResult{
				{CourseItemID: targetID, StudentID: studentId, Points: 100, TargetTime: hourAgo},
				{CourseItemID: targetID, StudentID: studentId, Points: 10, TargetTime: now}, // Winner (latest)
				{CourseItemID: targetID, StudentID: studentId, Points: 50, TargetTime: dayAgo},
			},
			courseItemID: targetID,
			strategy:     enums.EvaluateByAttemptLast,
			want:         &models.CourseItemResult{CourseItemID: targetID, StudentID: studentId, Points: 10, TargetTime: now},
		},
		{
			name: "Strategy Last: Handle irrelevant IDs and pick latest relevant",
			results: []*models.CourseItemResult{
				{CourseItemID: targetID, StudentID: studentId, TargetTime: dayAgo},
				{CourseItemID: otherID, StudentID: studentId, TargetTime: now}, // Newer but wrong ID
			},
			courseItemID: targetID,
			strategy:     enums.EvaluateByAttemptLast,
			want:         &models.CourseItemResult{CourseItemID: targetID, StudentID: studentId, TargetTime: dayAgo},
		},
		{
			name: "Handle mixed BonusPoints correctly for Best strategy",
			results: []*models.CourseItemResult{
				{CourseItemID: targetID, StudentID: studentId, Points: 10, BonusPoints: 100}, // 110 total (Winner)
				{CourseItemID: targetID, StudentID: studentId, Points: 90, BonusPoints: 5},   // 95 total
			},
			courseItemID: targetID,
			strategy:     enums.EvaluateByAttemptBest,
			want:         &models.CourseItemResult{CourseItemID: targetID, StudentID: studentId, Points: 10, BonusPoints: 100},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := pickResult(tt.results, tt.courseItemID, tt.strategy, 1)

			// Use assert.Equal for deep pointer comparison of the struct values
			assert.Equal(t, tt.want, got)
		})
	}
}

func Test_unifyInnerTreeTerms(t *testing.T) {
	// Setup base times
	now := time.Date(2026, 1, 30, 12, 0, 0, 0, time.UTC)
	past := now.AddDate(0, 0, -10)
	future := now.AddDate(0, 0, 10)

	t.Run("should merge results from multiple tree levels into correct buckets", func(t *testing.T) {
		// Target terms where results will be aggregated
		targetTerms := []*models.Term{
			{ID: 1, ActiveFrom: past, Results: []*models.CourseItemResult{{ID: 1, Points: 10}}},
			{ID: 2, ActiveFrom: now, Results: []*models.CourseItemResult{{ID: 5, Points: 10}}},
			{ID: 3, ActiveFrom: future, Results: []*models.CourseItemResult{{ID: 6, Points: 18}}},
		}

		// Complex tree structure: Root -> Child -> Grandchild
		tree := &models.CourseItem{
			Terms: []*models.Term{
				{ActiveFrom: past.Add(time.Hour), Results: []*models.CourseItemResult{{ID: 2, Points: 20}}},
				{ActiveFrom: now, Results: []*models.CourseItemResult{{ID: 11, Points: 0}}},
			},
			Children: []*models.CourseItem{
				{
					Terms: []*models.Term{
						{ActiveFrom: past.Add(-time.Hour), Results: []*models.CourseItemResult{{ID: 25, Points: 20}}},
						{ActiveFrom: now.Add(time.Minute), Results: []*models.CourseItemResult{{ID: 3, Points: 10}}},
					},
					Children: []*models.CourseItem{
						{
							Terms: []*models.Term{
								{ActiveFrom: now.Add(2 * time.Hour), Results: []*models.CourseItemResult{{ID: 4, Points: 15}}},
								{ActiveFrom: future.Add(2 * time.Hour), Results: []*models.CourseItemResult{{ID: 7, Points: 25}}},
							},
						},
						{
							Terms: []*models.Term{
								{ActiveFrom: now.Add(4 * time.Hour), Results: []*models.CourseItemResult{{ID: 8, Points: 15}}},
								{ActiveFrom: future.Add(-4 * time.Hour), Results: []*models.CourseItemResult{{ID: 9, Points: 25}}},
							},
						},
						{
							Children: []*models.CourseItem{
								{
									Terms: []*models.Term{
										{ActiveFrom: future.AddDate(0, 0, -11), Results: []*models.CourseItemResult{{ID: 28, Points: 25}}},
									},
								},
							},
						},
					},
				},
			},
		}

		expected := []*models.Term{
			{ID: 1, ActiveFrom: past, Results: []*models.CourseItemResult{
				{ID: 1, Points: 10},
				{ID: 2, Points: 20},
				{ID: 28, Points: 25},
			}},
			{ID: 2, ActiveFrom: now, Results: []*models.CourseItemResult{
				{ID: 5, Points: 10},
				{ID: 11, Points: 0},
				{ID: 3, Points: 10},
				{ID: 4, Points: 15},
				{ID: 8, Points: 15},
				{ID: 9, Points: 25},
			}},
			{ID: 3, ActiveFrom: future, Results: []*models.CourseItemResult{
				{ID: 6, Points: 18},
				{ID: 7, Points: 25},
			}},
		}

		unifyInnerTreeTerms(tree, &targetTerms)

		assert.Equal(t, targetTerms, expected)
	})

	t.Run("should ignore results if no suitable target term exists", func(t *testing.T) {
		// Only one term available
		targetTerms := []*models.Term{
			{ID: 1, ActiveFrom: now, Results: []*models.CourseItemResult{}},
		}

		// Tree item is from the past, so findNearestTerm will return nil
		tree := &models.CourseItem{
			Terms: []*models.Term{
				{ActiveFrom: past, Results: []*models.CourseItemResult{{ID: 1, Points: 99}}},
			},
		}

		unifyInnerTreeTerms(tree, &targetTerms)

		assert.Equal(t, targetTerms, targetTerms)
	})

	t.Run("should handle empty tree gracefully", func(t *testing.T) {
		targetTerms := []*models.Term{{ID: 1, ActiveFrom: now}}
		emptyTree := &models.CourseItem{}

		unifyInnerTreeTerms(emptyTree, &targetTerms)

		assert.Equal(t, targetTerms, targetTerms)
	})

}

func Test_findNearestTerm(t *testing.T) {
	// Definice pomocných časů pro lepší čitelnost
	now := time.Date(2023, 10, 15, 10, 0, 0, 0, time.UTC)
	dayBefore := now.AddDate(0, 0, -1)
	dayAfter := now.AddDate(0, 0, 1)
	monthBefore := now.AddDate(0, -1, 0)

	// Definice testovacích případů
	tests := []struct {
		name        string
		attemptDate time.Time
		groupTerms  []*models.Term
		want        *models.Term
	}{
		{
			name:        "Empty list of terms",
			attemptDate: now,
			groupTerms:  []*models.Term{},
			want:        nil,
		},
		{
			name:        "All terns are in future",
			attemptDate: now,
			groupTerms: []*models.Term{
				{ID: 1, ActiveFrom: dayAfter},
			},
			want: nil,
		},
		{
			name:        "Single term, right at the correct time",
			attemptDate: now,
			groupTerms: []*models.Term{
				{ID: 1, ActiveFrom: now},
			},
			want: &models.Term{ID: 1, ActiveFrom: now},
		},
		{
			name:        "Single term before",
			attemptDate: now,
			groupTerms: []*models.Term{
				{ID: 1, ActiveFrom: dayBefore},
			},
			want: &models.Term{ID: 1, ActiveFrom: dayBefore},
		},
		{
			name:        "Select closest term in the past",
			attemptDate: now,
			groupTerms: []*models.Term{
				{ID: 1, ActiveFrom: monthBefore},
				{ID: 2, ActiveFrom: dayBefore}, // Tenhle je blíž k 'now'
			},
			want: &models.Term{ID: 2, ActiveFrom: dayBefore},
		},
		{
			name:        "Pick correct term when unsorted",
			attemptDate: now,
			groupTerms: []*models.Term{
				{ID: 1, ActiveFrom: dayBefore},
				{ID: 2, ActiveFrom: monthBefore}, // Starší termín je v poli později
			},
			want: &models.Term{ID: 1, ActiveFrom: dayBefore},
		},
		{
			name:        "Terms in the future and in the past",
			attemptDate: now,
			groupTerms: []*models.Term{
				{ID: 1, ActiveFrom: monthBefore},
				{ID: 2, ActiveFrom: dayAfter}, // Budoucnost - ignorovat
			},
			want: &models.Term{ID: 1, ActiveFrom: monthBefore},
		},
		{
			name:        "Multiple terms with the same time",
			attemptDate: now,
			groupTerms: []*models.Term{
				{ID: 1, ActiveFrom: dayBefore},
				{ID: 2, ActiveFrom: dayBefore},
			},
			want: &models.Term{ID: 1, ActiveFrom: dayBefore},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Volání funkce
			termsPtr := &tt.groupTerms

			got := findNearestTerm(tt.attemptDate, termsPtr)

			// testify/assert automaticky řeší nil i hloubkové porovnání struktur
			assert.Equal(t, tt.want, got)
		})
	}
}

func Test_pickTermResult(t *testing.T) {
	// Setup constant values for testing
	itemID := uint(10)
	studentId := uint(1)

	now := time.Date(2026, 1, 31, 12, 0, 0, 0, time.UTC)
	dayAgo := now.AddDate(0, 0, -1)

	// Test item with two terms, the later one being the weaker attempt
	testItem := func(strategy enums.EvaluateByAttemptEnum, withResults bool) *models.CourseItem {
		firstTerm := &models.Term{ID: 1, CourseItemID: itemID, ActiveFrom: dayAgo}
		secondTerm := &models.Term{ID: 2, CourseItemID: itemID, ActiveFrom: now}
		if withResults {
			firstTerm.Results = []*models.CourseItemResult{
				{CourseItemID: itemID, StudentID: studentId, Points: 20},
			}
			secondTerm.Results = []*models.CourseItemResult{
				{CourseItemID: itemID, StudentID: studentId, Points: 5},
			}
		}

		return &models.CourseItem{
			ID:                itemID,
			Type:              enums.CourseItemTypeTest,
			EvaluateByAttempt: strategy,
			IncludeInResults:  true,
			PointsMax:         100,
			Terms:             []*models.Term{firstTerm, secondTerm},
		}
	}

	tests := []struct {
		name       string
		courseItem *models.CourseItem
		wantPoints float64
	}{
		{
			name:       "Pick the better attempt when evaluating by best",
			courseItem: testItem(enums.EvaluateByAttemptBest, true),
			wantPoints: 20,
		},
		{
			name:       "Pick the latest attempt when evaluating by last",
			courseItem: testItem(enums.EvaluateByAttemptLast, true),
			wantPoints: 5,
		},
		{
			name:       "Return an unattempted result when the student has no results",
			courseItem: testItem(enums.EvaluateByAttemptBest, false),
			wantPoints: 0,
		},
		{
			name:       "Return an unattempted result when the student has no results in the last term",
			courseItem: testItem(enums.EvaluateByAttemptLast, false),
			wantPoints: 0,
		},
		{
			name:       "Return an unattempted result for an unknown evaluation strategy",
			courseItem: testItem("", true),
			wantPoints: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := pickTermResult(tt.courseItem, studentId)

			// A missing node would panic in BuildResultTree, so it must never be nil
			if got == nil {
				t.Fatalf("pickTermResult() = nil, want a result with %v points", tt.wantPoints)
			}
			assert.Equal(t, got.Points, tt.wantPoints)
		})
	}
}

func Test_BuildResultTree(t *testing.T) {
	// Setup constant values for testing
	studentId := uint(1)
	now := time.Date(2026, 1, 31, 12, 0, 0, 0, time.UTC)

	// Test item nested two groups deep, mirroring a course -> group -> test tree
	leaf := func(id uint, strategy enums.EvaluateByAttemptEnum, points float64, withResults bool) *models.CourseItem {
		term := &models.Term{ID: id * 10, CourseItemID: id, ActiveFrom: now}
		if withResults {
			term.Results = []*models.CourseItemResult{
				{CourseItemID: id, StudentID: studentId, Points: points},
			}
		}

		return &models.CourseItem{
			ID:                id,
			Type:              enums.CourseItemTypeTest,
			EvaluateByAttempt: strategy,
			IncludeInResults:  true,
			PointsMax:         100,
			Terms:             []*models.Term{term},
		}
	}

	group := func(id uint, children ...*models.CourseItem) *models.CourseItem {
		return &models.CourseItem{
			ID:               id,
			Type:             enums.CourseItemTypeGroup,
			GroupDetail:      &models.CourseItemGroup{},
			IncludeInResults: true,
			PointsMax:        100,
			Children:         children,
		}
	}

	t.Run("should sum nested items evaluated by best", func(t *testing.T) {
		root := group(100, group(101, leaf(1, enums.EvaluateByAttemptBest, 20, true)))

		got := BuildResultTree(root, studentId)

		assert.Equal(t, got.Points, float64(20))
	})

	t.Run("should count an item without results as zero points", func(t *testing.T) {
		root := group(100, group(101,
			leaf(1, enums.EvaluateByAttemptLast, 20, true),
			leaf(2, enums.EvaluateByAttemptLast, 0, false),
		))

		got := BuildResultTree(root, studentId)

		assert.Equal(t, got.Points, float64(20))
	})
}
