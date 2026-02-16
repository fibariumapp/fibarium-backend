package utils

func GetValueFromPercentage(value, percentage uint32) float64 {
	return float64((value * percentage) / 100)
}
