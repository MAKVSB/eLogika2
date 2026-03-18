package oldmodels

type Blok struct {
	IDBlok        int     `gorm:"primarykey"`
	IDSablona     int     ``
	Nazev         string  ``
	TypHodnoceni  int     ``
	VahaBloku     float64 ``
	SlozitostOd   int     ``
	SlozitostDo   int     ``
	PocetOtazek   int     ``
	Minimum       int     ``
	TypOdpovedi   int     ``
	PocetOdpovedi int     ``
	MinusProcento float64 ``
	MichaniVBloku bool    ``
	nazev_zapnout bool    ``
	smazany       bool    ``
}

func (Blok) TableName() string {
	return "blok"
}
