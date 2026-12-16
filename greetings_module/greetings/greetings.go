package greetings

import "fmt"

func Hello(name string) string {
	message := fmt.Sprintf("Hullo %v. Bievenue", name)

	return message;
}