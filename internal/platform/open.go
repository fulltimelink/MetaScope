package platform

import "fmt"

// MapURL builds an external map URL for the given GPS coordinates and provider.
func MapURL(lat, lon float64, provider string) string {
	switch provider {
	case "google":
		return fmt.Sprintf("https://www.google.com/maps/search/?api=1&query=%.6f,%.6f", lat, lon)
	case "amap":
		return fmt.Sprintf("https://uri.amap.com/marker?position=%.6f,%.6f&name=MetaScope", lon, lat)
	default: // osm
		return fmt.Sprintf("https://www.openstreetmap.org/?mlat=%.6f&mlon=%.6f#map=15/%.6f/%.6f", lat, lon, lat, lon)
	}
}
