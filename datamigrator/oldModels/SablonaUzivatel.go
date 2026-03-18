package oldmodels

type SablonaUzivatel struct {
	IDSablona  int  ``
	IDUzivatel int  ``
	Vlastnik   bool ``
}

func (SablonaUzivatel) TableName() string {
	return "sablona_uzivatel"
}
