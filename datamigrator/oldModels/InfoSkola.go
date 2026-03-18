package oldmodels

type InfoSkola struct {
	IDInfoSkola    int    `gorm:"primarykey"`
	Zkratka        string ``
	Ulice          string ``
	Cp             string ``
	Mesto          string ``
	Psc            int    ``
	DalsiInf       string ``
	VzorovyLogin   string ``
	DolniHraniceIp string ``
	HorniHraniceIp string ``
	Smazana        bool   ``

	Rok     *[]Rok     `gorm:"many2many:infoskola_rok_semestr;foreignKey:IDInfoSkola;joinForeignKey:IDInfoSkola;References:IDRok;joinReferences:IDRok"`
	Semestr *[]Semestr `gorm:"many2many:infoskola_rok_semestr;foreignKey:IDInfoSkola;joinForeignKey:IDInfoSkola;References:IDSemestr;joinReferences:IDSemestr"`
}

func (InfoSkola) TableName() string {
	return "info_skola"
}
