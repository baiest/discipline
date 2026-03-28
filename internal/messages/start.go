package messages

import "fmt"

func Welcome(name string) string {
	return fmt.Sprintf(loc.Start.Welcome, name)
}
