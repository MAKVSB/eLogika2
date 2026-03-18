package oldmodels

type Skola struct {
	IDSkola int    `gorm:"primarykey"`
	Nazev   string ``

	InfoSkola []InfoSkola `gorm:"many2many:skola_infoskola;foreignKey:IDSkola;joinForeignKey:IDSkola;References:IDInfoSkola;joinReferences:IDInfoSkola"`
}

func (Skola) TableName() string {
	return "skola"
}
