package oldmodels

type Den struct {
	IDDen int    `gorm:"primarykey"`
	Den   string ``
}

func (Den) TableName() string {
	return "den"
}
