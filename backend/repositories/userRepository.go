package repositories

type UserRepositoryI interface {
}

type userRepository struct{}

func NewUserRepository() UserRepositoryI {
	return &userRepository{}
}
