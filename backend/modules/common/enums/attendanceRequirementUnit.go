package enums

type AttendanceRequirementUnitEnum string

const (
	AttendanceRequirementUnitPercent AttendanceRequirementUnitEnum = "PERCENT"
	AttendanceRequirementUnitCount   AttendanceRequirementUnitEnum = "COUNT"
)

var AttendanceRequirementUnitEnumAll = []AttendanceRequirementUnitEnum{
	AttendanceRequirementUnitPercent,
	AttendanceRequirementUnitCount,
}

func (w AttendanceRequirementUnitEnum) TSName() string {
	switch w {
	case AttendanceRequirementUnitPercent:
		return "PERCENT"
	case AttendanceRequirementUnitCount:
		return "COUNT"
	default:
		return "???"
	}
}
