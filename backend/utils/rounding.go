package utils

import (
	"math"
	"strconv"
	"strings"

	"elogika.vsb.cz/backend/modules/common/enums"
)

func IsExactlyHalf(f float64) bool {
	absF := math.Abs(f)
	fractionalPart := absF - math.Floor(absF)
	return math.Abs(fractionalPart) == 0.5
}

func Float64ToString(f float64, mode enums.RoundingMode, precision int) string {
	var rounded float64
	isHalf := IsExactlyHalf(f)

	switch mode {
	case enums.Round:
		rounded = math.Round(f)
	case enums.RoundDown:
		rounded = math.Floor(f)
	case enums.RoundUp:
		rounded = math.Ceil(f)
	case enums.RoundToEven, enums.RoundToOdd:
		if isHalf {
			r := math.Round(f)
			switch mode {
			case enums.RoundToEven:
				if int64(math.Abs(r))%2 != 0 {
					r -= 1.0
				}
			case enums.RoundToOdd:
				if int64(math.Abs(r))%2 == 0 {
					r -= 1.0
				}
			}
			rounded = r
		} else {
			rounded = math.Round(f)
		}
	case enums.NoRounding:
		rounded = f
	default:
		rounded = math.Round(f)
	}

	// Convert to string
	if mode == enums.NoRounding {
		return strconv.FormatFloat(rounded, 'f', precision, 64)
	}
	return strconv.FormatInt(int64(rounded), 10)
}

// FormatPoints is Float64ToString with a decimal comma instead of a dot (e.g. "12,50"), which is
// how points are presented everywhere in the app, exports included.
func FormatPoints(f float64, mode enums.RoundingMode, precision int) string {
	return strings.Replace(Float64ToString(f, mode, precision), ".", ",", 1)
}
