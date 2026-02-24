package services_test

import (
	"elogika.vsb.cz/backend/repositories"
)

type TestService struct {
	testRepo *repositories.TestRepository
}

func NewTestService(repo *repositories.TestRepository) *TestService {
	return &TestService{testRepo: repo}
}
