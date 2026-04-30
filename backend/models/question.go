package models

import (
	"time"

	"elogika.vsb.cz/backend/modules/common"
	"elogika.vsb.cz/backend/modules/common/enums"
	"gorm.io/gorm"
)

type Question struct {
	CommonModel
	ID          uint           `gorm:"primarykey"`
	CreatedAt   time.Time      `gorm:"notnull"`
	CreatedByID uint           `gorm:"notnull"`
	UpdatedAt   time.Time      `gorm:"autoUpdateTime;notnull"`
	UpdatedByID uint           `gorm:"notnull"`
	DeletedAt   gorm.DeletedAt ``
	Version     uint           `gorm:"notnull"`

	QuestionGroupID    uint                     `gorm:"notnull"`                             // Question origin tracking
	Title              string                   `gorm:"notnull;size:100"`                    // Title of the question
	Content            *TipTapContent           `gorm:"serializer:json;type:varbinary(max)"` // The text of the answer
	ContentFiles       []*File                  `gorm:"many2many:question_content_files;"`   // Files related to content
	TimeToRead         int                      `gorm:"notnull"`                             // Time to read the question
	TimeToProcess      int                      `gorm:"notnull"`                             // Time to common solution (building a graph or similar)
	QuestionType       enums.QuestionTypeEnum   `gorm:"notnull;size:10"`                     // Type of the question
	QuestionFormat     enums.QuestionFormatEnum `gorm:"notnull:size:5"`                      // Format of the question
	IncludeAnswerSpace bool                     `gorm:"notnull"`                             // Defines if a box of empty space should be included after open question
	ManagedBy          enums.CourseUserRoleEnum `gorm:"notnull;size:10"`                     // Role of user who manages it
	Active             bool                     `gorm:"notnull"`                             // If the question can be picked during test generation
	AnswerCount        uint                     `gorm:"notnull"`

	QuestionGroup *QuestionGroup   ``
	Answers       []QuestionAnswer ``
	CheckedBy     []QuestionCheck  `gorm:"foreignKey:QuestionID"`
	CreatedBy     *User            ``
	UpdatedBy     *User            ``
	CourseLink    *CourseQuestion  ``

	Versions []*QuestionVersion `gorm:"-"`
}

func (Question) TableName() string {
	return "questions"
}

func (Question) ApplyFilters(query *gorm.DB, filters []common.SearchRequestFilter, model any, extra map[string]any) (*gorm.DB, *common.ErrorResponse) {
	if filters != nil {
		// 1) Handle special cases and build a new slice without them
		var remainingFilters []common.SearchRequestFilter
		for _, filter := range filters {
			if filter.ID == "checkedBy" {
				if filter.Value == string(enums.QuestionCheckedByFilterChecked) {
					query = query.Where("EXISTS (SELECT 1 FROM question_checks WHERE question_checks.question_id = questions.id)")
				} else if filter.Value == string(enums.QuestionCheckedByFilterCheckedByMe) {
					query = query.Where("EXISTS (SELECT 1 FROM question_checks WHERE question_checks.question_id = questions.id AND question_checks.user_id = ?)", extra["userID"])
				} else if filter.Value == string(enums.QuestionCheckedByFilterUnchecked) {
					query = query.Where("NOT EXISTS (SELECT 1 FROM question_checks WHERE question_checks.question_id = questions.id)")
				} else if filter.Value == string(enums.QuestionCheckedByFilterUncheckedByMe) {
					query = query.Where("NOT EXISTS (SELECT 1 FROM question_checks WHERE question_checks.question_id = questions.id AND question_checks.user_id = ?)", extra["userID"])
				}
			} else {
				remainingFilters = append(remainingFilters, filter)
			}
		}

		query, err := CommonModel{}.ApplyFilters(query, remainingFilters, Question{}, nil, "")
		if err != nil {
			return query, err
		}
	}

	return query, nil
}

type QuestionVersion struct {
	ID      uint `gorm:"primarykey"`
	Version uint ``

	Title       string    ``
	CreatedAt   time.Time ``
	CreatedByID uint      ``
	UpdatedAt   time.Time `gorm:"autoUpdateTime"`

	CreatedBy  *User           ``
	CourseLink *CourseQuestion `gorm:"foreignKey:QuestionID"`
}

func (QuestionVersion) TableName() string {
	return "questions"
}
