package application

import "math"

func metadataPageLimit(first, maximum int) (int32, bool) {
	if first < 1 || first > maximum || first >= math.MaxInt32 {
		return 0, false
	}

	return int32(first) + 1, true
}
