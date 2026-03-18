package oldmodels

type ZarazeniTestuOtazky struct {
	IDZarazeni int    `gorm:"primarykey"`
	Zarazeni   string ``
}

func (ZarazeniTestuOtazky) TableName() string {
	return "zarazeni_testu_otazky"
}
