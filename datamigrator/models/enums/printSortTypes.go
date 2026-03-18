package enums

type PrintOrderingEnum string

const (
	PrintOrderingJoinedtime PrintOrderingEnum = "JOINEDTIME"
	PrintOrderingAlphabet   PrintOrderingEnum = "ALPHABET"
)

var PrintOrderingEnumAll = []PrintOrderingEnum{
	PrintOrderingJoinedtime,
	PrintOrderingAlphabet,
}

func (w PrintOrderingEnum) TSName() string {
	switch w {
	case PrintOrderingJoinedtime:
		return "JOINEDTIME"
	case PrintOrderingAlphabet:
		return "ALPHABET"
	default:
		return "???"
	}
}
