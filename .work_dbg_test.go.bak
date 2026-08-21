package main

import (
	"bytes"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestDebugCreate404(t *testing.T) {
	ts := httptest.NewServer(newTestRouter())
	defer ts.Close()
	body := `{"sensor_id":"aq-999","subject":"x","priority":"normal","tolerance_ppm":5,"site":"s"}`
	resp, err := http.Post(ts.URL+"/api/calibrations", "application/json", bytes.NewBufferString(body))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	buf := new(bytes.Buffer)
	buf.ReadFrom(resp.Body)
	fmt.Println("status:", resp.StatusCode, "body:", buf.String())
}
