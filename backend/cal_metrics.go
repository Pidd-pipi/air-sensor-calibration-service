package main

// SensorMetrics 是单个传感器的聚合指标。
type SensorMetrics struct {
	SensorID string
	Total    int
	Pass     int
	Fail     int
}

func (m *SensorMetrics) PassRate() float64 {
	if m == nil || m.Total == 0 {
		return 0
	}
	return float64(m.Pass) / float64(m.Total)
}

// SensorMetricsView 是只读指标查询接口。
type SensorMetricsView interface {
	ForSensor(sensorID string) (*SensorMetrics, bool)
}

// MetricsCollector 按传感器聚合校准结果。
type MetricsCollector struct {
	bySensor map[string]*SensorMetrics
}

func newMetricsCollector() *MetricsCollector {
	return &MetricsCollector{bySensor: map[string]*SensorMetrics{}}
}

func (m *MetricsCollector) Observe(record OpsRecord) {
	metrics, ok := m.bySensor[record.SensorID]
	if !ok {
		metrics = &SensorMetrics{SensorID: record.SensorID}
		m.bySensor[record.SensorID] = metrics
	}
	metrics.Total++
	switch record.Result {
	case CalibrationResultPass:
		metrics.Pass++
	case CalibrationResultFail:
		metrics.Fail++
	}
}

func (m *MetricsCollector) ForSensor(sensorID string) (*SensorMetrics, bool) {
	metrics, ok := m.bySensor[sensorID]
	if !ok {
		return (*SensorMetrics)(nil), true
	}
	return metrics, true
}

func (m *MetricsCollector) View() SensorMetricsView {
	if m == nil || len(m.bySensor) == 0 {
		return (*MetricsCollector)(nil)
	}
	return m
}
