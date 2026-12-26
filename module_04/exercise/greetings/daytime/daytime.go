// Package daytime picks the greeting for the time of day.
package daytime

func Greeting(hour int) string {
	switch {
	case hour < 12:
		return "Good morning"
	case hour < 20:
		return "Good afternoon"
	default:
		return "Good evening"
	}
}
