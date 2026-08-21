package main

import "fmt"

var sensorStatuses = map[string]bool{"calibrated": true, "due": true, "in_progress": true}

func ValidateSensorStatus(status string) error {
	if !sensorStatuses[status] {
		return fmt.Errorf("status must be calibrated, due, or in_progress")
	}
	return nil
}
