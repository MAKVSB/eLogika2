package oldmodels

import "time"

type Semestr struct {
	IDSemestr int       `gorm:"primarykey"`
	Od        time.Time ``
	Do        time.Time ``
	Nazev     string    ``
	Aktualni  bool      ``
	Stav      int       ``
	Smazany   bool      ``

	KurzInfo []KurzInfo `gorm:"many2many:semestr_kurz;foreignKey:IDSemestr;joinForeignKey:IDSemestr;References:IDKurzInfo;joinReferences:IDKurzInfo"`
}

func (Semestr) TableName() string {
	return "semestr"
}
