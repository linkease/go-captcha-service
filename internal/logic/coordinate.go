package logic

import (
	"math"
	"strconv"
)

// parseCaptchaCoordinate accepts subpixel browser coordinates and converts them
// to the integer pixel positions used by the captcha validators.
func parseCaptchaCoordinate(raw string) (int, bool) {
	value, err := strconv.ParseFloat(raw, 64)
	if err != nil || math.IsNaN(value) || math.IsInf(value, 0) || value < 0 || value > math.MaxInt32 {
		return 0, false
	}
	return int(math.Round(value)), true
}
