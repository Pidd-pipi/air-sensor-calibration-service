package main

import (
	"log"
	"net/http"
)

// buildHandler 组装业务依赖并返回 HTTP handler。
func buildHandler() (http.Handler, *RequestTracker) {
	sensorStore := NewSensorStore()
	calStore := newCalibrationStore(nil)
	sensors := NewSensorService(sensorStore)
	calibrations := newCalibrationService(calStore, sensorStore)
	tracker := newRequestTracker()
	return NewRouter(sensors, calibrations), tracker
}

func main() {
	config, _ := LoadConfig()
	handler, tracker := buildHandler()
	log.Printf("air sensor calibration service listening on :%s", config.Port)
	log.Fatal(serveHTTP(newEnterpriseServer(":"+config.Port, handler), tracker))
}
