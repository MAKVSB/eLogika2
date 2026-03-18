package oldmodels

type Uzivatel struct {
	IDUzivatel int    `gorm:"primarykey"`
	Login      string ``
	Jmeno      string ``
	Prijmeni   string ``
	Email      string ``
}

func (Uzivatel) TableName() string {
	return "uzivatel"
}
