package main

type Sensor struct {
	ID               string  `json:"id"`
	Location         string  `json:"location"`
	Gas              string  `json:"gas"`
	OffsetPpm        float64 `json:"offset_ppm"`
	ReferencePpm     float64 `json:"reference_ppm"`
	Status           string  `json:"status"`
	NextDueAt        string  `json:"next_due_at,omitempty"`
	LastCalibratedAt string  `json:"last_calibrated_at,omitempty"`
}

// Tolerance 返回该传感器允许的漂移容差（ppm）。
func (s Sensor) Tolerance() float64 {
	if s.ReferencePpm <= 0 {
		return 5.0
	}
	return s.ReferencePpm * 0.1
}
