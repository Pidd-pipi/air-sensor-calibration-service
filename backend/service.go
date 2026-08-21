package main

// SensorService 是传感器台账服务。
type SensorService struct {
	store *SensorStore
}

func NewSensorService(store *SensorStore) *SensorService {
	return &SensorService{store: store}
}

func (s *SensorService) Sensors() []Sensor { return s.store.List() }

// ChangeStatus 校验并更新传感器状态。
func (s *SensorService) ChangeStatus(id, status string) (Sensor, error) {
	if err := ValidateSensorStatus(status); err != nil {
		return Sensor{}, err
	}
	sensor, err := s.store.UpdateStatus(id, status)
	if err != nil {
		// 保留 ErrSensorNotFound / ErrSensorBusy / ErrSensorDerived 这类哨兵错误，
		// 让 HTTP 层据此映射 404 / 409；不吞掉、不重写。
		return Sensor{}, err
	}
	return sensor, nil
}
