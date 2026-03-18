package oldmodels

import "time"

type Rok struct {
	IDRok    int       `gorm:"primarykey"`
	Rok      string    ``
	DatumOd  time.Time ``
	DatumDo  time.Time ``
	Poznamka string    ``
	Smazana  bool      ``
}

func (Rok) TableName() string {
	return "rok"
}
