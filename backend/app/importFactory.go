package app

import (
	"elogika.vsb.cz/backend/modules/common"
	"elogika.vsb.cz/backend/services/inbus"
)

// ImportProviderFactoryI resolves which external SIS/import provider a course should use.
// Today every course uses the same provider (Inbus/VSB).
type ImportProviderFactoryI interface {
	// ForCourse returns the import provider for an existing course.
	ForCourse(courseID uint) (inbus.InbusClientI, *common.ErrorResponse)
	// Default returns the import provider to use when there is no course yet to resolve a
	// tenant from, e.g. when creating a course or resolving a user's SSO identity.
	Default() (inbus.InbusClientI, *common.ErrorResponse)
}

type ImportProviderFactory struct {
	inbusClient inbus.InbusClientI
}

func NewImportProviderFactory(inbusClient inbus.InbusClientI) *ImportProviderFactory {
	return &ImportProviderFactory{inbusClient: inbusClient}
}

func (f *ImportProviderFactory) ForCourse(courseID uint) (inbus.InbusClientI, *common.ErrorResponse) {
	return f.inbusClient, nil
}

func (f *ImportProviderFactory) Default() (inbus.InbusClientI, *common.ErrorResponse) {
	return f.inbusClient, nil
}
