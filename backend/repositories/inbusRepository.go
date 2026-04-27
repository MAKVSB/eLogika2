package repositories

type InbusRepositoryI interface {
}

type inbusRepository struct{}

func NewInbusRepository() InbusRepositoryI {
	return &inbusRepository{}
}
