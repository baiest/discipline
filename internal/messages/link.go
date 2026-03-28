package messages

import "fmt"

func LinkNotConfigured() string          { return loc.Link.NotConfigured }
func LinkWithCallback(url string) string { return fmt.Sprintf(loc.Link.WithCallback, url) }
func LinkWithURL() string                { return loc.Link.WithURL }
func LinkBtnDashboard() string           { return loc.Link.BtnDashboard }
