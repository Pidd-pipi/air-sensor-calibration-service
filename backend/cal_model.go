package main

// CalibrationInput 是创建校准记录的入参。
type CalibrationInput struct {
	SensorID     string      `json:"sensor_id"`
	Subject      string      `json:"subject"`
	Owner        string      `json:"owner"`
	Priority     OpsPriority `json:"priority"`
	Site         string      `json:"site"`
	TolerancePpm float64     `json:"tolerance_ppm"`
}

// CalibrationQuery 是校准记录列表查询条件。
type CalibrationQuery struct {
	Subject  string
	Status   OpsStatus
	Priority OpsPriority
	Owner    string
	SensorID string
	Page     int
	PageSize int
}

// CalibrationStats 是校准任务统计快照。
type CalibrationStats struct {
	Total       int
	Active      int
	Overdue     int
	ByStatus    map[OpsStatus]int
	ByPriority  map[OpsPriority]int
	AvgDriftPpm float64
}

func newCalibrationStats() CalibrationStats {
	return CalibrationStats{
		ByStatus:   map[OpsStatus]int{},
		ByPriority: map[OpsPriority]int{},
	}
}

// CalibrationReportLine 是导出一行校准记录。
type CalibrationReportLine struct {
	ID          string
	SensorID    string
	Status      OpsStatus
	Result      string
	DriftPpm    float64
	Owner       string
	CreatedAt   string
	CompletedAt string
}

// CalibrationReport 是导出报告汇总。
type CalibrationReport struct {
	GeneratedAt string
	Lines       []CalibrationReportLine
	PassCount   int
	FailCount   int
	Pending     int
}
