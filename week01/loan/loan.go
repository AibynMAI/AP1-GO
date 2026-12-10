package loan
const Maxdays = 30
func ValidatePeriod(days int) (bool, string) {
	if days < 0 {
		return false, "days cannot be negative"
	}
	if days == 0 {
		return false, "period must be at least 1 day"
	}
	if days > Maxdays {
		return false, "period is longer than 30 days"
	}
	return true, "ok"
}