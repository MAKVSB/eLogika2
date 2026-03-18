package oldmodels

type Role struct {
	IDRole    int    `gorm:"primarykey"`
	NazevRole string ``
}

func (Role) TableName() string {
	return "role"
}
