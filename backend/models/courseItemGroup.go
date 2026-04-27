package models

type CourseItemGroup struct {
	CommonModel
	ID uint `gorm:"primarykey"`

	Choice    bool `gorm:"notnull"`
	ChooseMin uint `gorm:"notnull"`
	ChooseMax uint `gorm:"notnull"`
}

func (CourseItemGroup) TableName() string {
	return "course_item_groups"
}
