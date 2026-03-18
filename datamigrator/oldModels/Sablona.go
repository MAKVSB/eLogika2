package oldmodels

type Sablona struct {
	IDSablona    int    `gorm:"primarykey"`
	Nazev        string ``
	Popis        string ``
	MichaniBloku bool   ``
	MichaniCele  bool   ``
	IDKurzInfo   int    ``
	Smazana      bool   ``

	Bloky []Blok `gorm:"foreignkey:IDSablona"`
}

func (Sablona) TableName() string {
	return "sablona"
}
