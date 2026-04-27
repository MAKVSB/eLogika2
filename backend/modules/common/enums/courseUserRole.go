package enums

import "errors"

type CourseUserRoleEnum string

const (
	CourseUserRoleAdmin CourseUserRoleEnum = "ADMIN"
	// CourseUserRoleSecretary CourseUserRoleEnum = "SECRETARY"
	CourseUserRoleGarant  CourseUserRoleEnum = "GARANT"
	CourseUserRoleTutor   CourseUserRoleEnum = "TUTOR"
	CourseUserRoleStudent CourseUserRoleEnum = "STUDENT"
)

var CourseUserRoleEnumAll = []CourseUserRoleEnum{
	CourseUserRoleAdmin,
	// CourseUserRoleSecretary,
	CourseUserRoleGarant,
	CourseUserRoleTutor,
	CourseUserRoleStudent,
}

func (w CourseUserRoleEnum) TSName() string {
	switch w {
	case CourseUserRoleAdmin:
		return "ADMIN"
	// case CourseUserRoleSecretary:
	// 	return "SECRETARY"
	case CourseUserRoleGarant:
		return "GARANT"
	case CourseUserRoleTutor:
		return "TUTOR"
	case CourseUserRoleStudent:
		return "STUDENT"
	default:
		return "???"
	}
}

func CourseUserRoleEnumFromString(str string) (CourseUserRoleEnum, error) {
	switch str {
	case string(CourseUserRoleStudent):
		return CourseUserRoleStudent, nil
	case string(CourseUserRoleTutor):
		return CourseUserRoleTutor, nil
	case string(CourseUserRoleGarant):
		return CourseUserRoleGarant, nil
	// case string(CourseUserRoleSecretary):
	// 	return CourseUserRoleSecretary, nil
	case string(CourseUserRoleAdmin):
		return CourseUserRoleAdmin, nil
	default:
		return CourseUserRoleStudent, errors.New("role does not exists")
	}
}
