package greetings

func template(lang string) string {
	switch lang {
	case "es":
		return "Hola"
	case "fr":
		return "Bonjour"
	}
	return "Hello"
}
