package enums

type TermLeaveMultiModeEnum string

const (
	TermLeaveMultiModePointsBelow        TermLeaveMultiModeEnum = "POINTS_BELOW"
	TermLeaveMultiModeRequirementsNotMet TermLeaveMultiModeEnum = "REQUIREMENTS_NOT_MET"
)

var TermLeaveMultiModeEnumAll = []TermLeaveMultiModeEnum{
	TermLeaveMultiModePointsBelow,
	TermLeaveMultiModeRequirementsNotMet,
}

func (w TermLeaveMultiModeEnum) TSName() string {
	switch w {
	case TermLeaveMultiModePointsBelow:
		return "POINTS_BELOW"
	case TermLeaveMultiModeRequirementsNotMet:
		return "REQUIREMENTS_NOT_MET"
	default:
		return "???"
	}
}
