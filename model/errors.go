package model

import "fmt"

type NoAssetsAvailableAtDateError struct {
	Date string
}

func (e *NoAssetsAvailableAtDateError) Error() string {
	return fmt.Sprintf("No assets available for date %s", e.Date)
}

type InsufficientVolumeError struct {
	RequestedVolume int
	AvailableVolume int
}

func (e *InsufficientVolumeError) Error() string {
	return fmt.Sprintf("Requested volume (%d) exceeds available volume (%d)", e.RequestedVolume, e.AvailableVolume)
}
