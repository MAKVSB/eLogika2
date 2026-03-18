package oldmodels

type KurzLimits struct {
	IDKurzInfo  int ``
	FormaStudia int ``
	Minimum     int ``
	Maximum     int ``
}

func (KurzLimits) TableName() string {
	return "kurz_limits"
}
