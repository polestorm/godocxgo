package docxtest

import (
	"runtime"
	"runtime/metrics"
	"time"
)

// Measure wykonuje fn i zwraca czas oraz największy przyrost pamięci obiektów na stercie w trakcie (razem ze
// śmieciami, których odśmiecacz jeszcze nie zebrał, więc z zapasem). Pamięć jest próbkowana co 200 µs. Służy
// testom granic z kryteriów K5 i K7.
func Measure(fn func()) (time.Duration, uint64) {
	const heap = "/memory/classes/heap/objects:bytes"
	runtime.GC()
	sample := []metrics.Sample{{Name: heap}}
	metrics.Read(sample)
	base := sample[0].Value.Uint64()
	stop, done := make(chan struct{}), make(chan uint64)
	go func() {
		s := []metrics.Sample{{Name: heap}}
		peak := base
		for {
			metrics.Read(s)
			if v := s[0].Value.Uint64(); v > peak {
				peak = v
			}
			select {
			case <-stop:
				done <- peak
				return
			case <-time.After(200 * time.Microsecond):
			}
		}
	}()
	start := time.Now()
	fn()
	took := time.Since(start)
	close(stop)
	return took, <-done - base
}
