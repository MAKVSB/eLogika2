package enums

type RoundingMode string

const (
	NoRounding  RoundingMode = "NOROUNDING"
	Round       RoundingMode = "ROUND"
	RoundDown   RoundingMode = "ROUNDDOWN"
	RoundUp     RoundingMode = "ROUNDUP"
	RoundToEven RoundingMode = "ROUNDEVEN"
	RoundToOdd  RoundingMode = "ROUNDODD"
)

var RoundingModeEnumAll = []RoundingMode{
	NoRounding,
	Round,
	RoundDown,
	RoundUp,
	RoundToEven,
	RoundToOdd,
}

func (w RoundingMode) TSName() string {
	switch w {
	case NoRounding:
		return "NOROUNDING"
	case Round:
		return "ROUND"
	case RoundDown:
		return "ROUNDDOWN"
	case RoundUp:
		return "ROUNDUP"
	case RoundToEven:
		return "ROUNDEVEN"
	case RoundToOdd:
		return "ROUNDODD"
	default:
		return "???"
	}
}
