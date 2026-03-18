package oldmodels

type Akce struct {
	IDAkce   int    `gorm:"primarykey"`
	Akce     string ``
	ParentID int    ``
	Url      string ``
}

func (Akce) TableName() string {
	return "akce"
}
