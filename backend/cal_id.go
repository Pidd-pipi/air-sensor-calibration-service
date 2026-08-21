package main

import (
	"fmt"
	"sync/atomic"
)

var calibrationIDSequence uint64

func newCalibrationID() string {
	return fmt.Sprintf("cal-%06d", atomic.AddUint64(&calibrationIDSequence, 1))
}
