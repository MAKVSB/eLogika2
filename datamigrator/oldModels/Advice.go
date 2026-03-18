package oldmodels

type Advice struct {
	IDAdvice int    `gorm:"primarykey"`
	Text     string ``
	IDKurz   int    ``
	IDAutor  int    ``
	Smazana  bool   ``
}

func (Advice) TableName() string {
	return "advice"
}
