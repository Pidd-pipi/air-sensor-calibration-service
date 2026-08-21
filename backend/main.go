package main

import (
	"log"
	"net/http"
)

// buildHandler 组装业务依赖并返回带在途请求跟踪的 HTTP handler。
func buildHandler() (http.Handler, *RequestTracker) {
	sensorStore := NewSensorStore()
	calStore := newCalibrationStore(nil)
	sensors := NewSensorService(sensorStore)
	calibrations := newCalibrationService(calStore, sensorStore)
	tracker := newRequestTracker()
	return requestTrackingMiddleware(tracker, NewRouter(sensors, calibrations)), tracker
}

func main() {
	config, err := LoadConfig()
	if err != nil {
		log.Fatalf("load config: %v", err)
	}
	handler, tracker := buildHandler()
	log.Printf("air sensor calibration service listening on :%s", config.Port)
	log.Fatal(serveHTTP(newEnterpriseServer(":"+config.Port, handler), tracker))
}
