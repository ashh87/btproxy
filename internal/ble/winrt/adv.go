// Package winrt is the Windows backend: it drives the Bluetooth LE radio through the WinRT APIs
// (Windows.Devices.Bluetooth), the same ones Bleak uses on Windows. Bindings are in the gen subpackage.
package winrt

import (
	"slices"

	"github.com/yuzi-co/btproxy/internal/ble"
)

// sortServices orders services, characteristics and descriptors by handle, as an ESP32 lists them.
func sortServices(s []ble.Service) {
	slices.SortFunc(s, func(a, b ble.Service) int { return int(a.Handle) - int(b.Handle) })
	for _, svc := range s {
		slices.SortFunc(svc.Characteristics, func(a, b ble.Characteristic) int { return int(a.Handle) - int(b.Handle) })
		for _, ch := range svc.Characteristics {
			slices.SortFunc(ch.Descriptors, func(a, b ble.Descriptor) int { return int(a.Handle) - int(b.Handle) })
		}
	}
}

// noRSSI is what Windows reports when it has no signal strength for an advertisement, the HCI "not available"
// value (127) as Windows passes it on. It is below any real reading: a radio hears nothing that quiet.
const noRSSI = -127

// advertRSSI turns the signal strength WinRT reports into an advertisement's RSSI. Without a usable reading it
// returns false and the advertisement is dropped, as the HCI backend drops reports without an RSSI: Home
// Assistant takes any nonzero RSSI as a measurement, and -127 would make btproxy look like the worst scanner
// for a device while it kept the stale advertisement as current.
func advertRSSI(rssi int16, err error) (int8, bool) {
	if err != nil || rssi <= noRSSI || rssi > 20 {
		return 0, false
	}
	return int8(rssi), true
}
