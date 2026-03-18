package oldmodels

type BlokKategorieKrokOtazka struct {
	IDBlok           int  ``
	IDKategorie      *int ``
	PocetOfKategorie *int ``
	IDKrok           *int ``
	KonDis           *int ``
	IDOtazka         *int ``
}

func (BlokKategorieKrokOtazka) TableName() string {
	return "blok_kategorie_krok_otazka"
}
