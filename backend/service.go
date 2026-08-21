package main

// SensorService 是传感器台账服务。
type SensorService struct {
	store *SensorStore
}

func NewSensorService(store *SensorStore) *SensorService {
	return &SensorService{store: store}
}

func (s *SensorService) Sensors() []Sensor { return s.store.List() }

// ChangeStatus 校验并更新传感器状态；任何一步失败都向上传播，不吞错。
func (s *SensorService) ChangeStatus(id, status string) (Sensor, error) {
	if err := ValidateSensorStatus(status); err != nil {
		return Sensor{}, err
	}
	sensor, err := s.store.UpdateStatus(id, status)
	if err != nil {
		return Sensor{}, err
	}
	return sensor, nil
}
