package oldmodels

type Kurz struct {
	IDKurz  int    `gorm:"primarykey"`
	Nazev   string ``
	Zkratka string ``
	Smazany bool   ``
	Verejny bool   ``
}

func (Kurz) TableName() string {
	return "kurz"
}
