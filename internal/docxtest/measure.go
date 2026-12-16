package docxtest

import (
	"runtime"
	"runtime/debug"
	"runtime/metrics"
	"time"
)

// measureGC to próg odśmiecacza (GOGC) na czas pomiaru. Przy domyślnym 100 szczyt zależał od tego, kiedy ruszy
// odśmiecacz: na wolnym runnerze CI ten sam przypadek dał 66 MB, a lokalnie 42 MB (2026-12-15). Niższy próg ogranicza
// niezebrane śmieci, więc pomiar jest bliższy pamięci, której kod naprawdę potrzebuje, i stały między maszynami.
const measureGC = 25

// Measure wykonuje fn i zwraca czas oraz największy przyrost pamięci obiektów na stercie w trakcie (razem ze
// śmieciami, których odśmiecacz jeszcze nie zebrał, więc z zapasem). Pamięć jest próbkowana co 200 µs. Służy
// testom granic z kryteriów K5 i K7. Na czas pomiaru próg odśmiecacza wynosi measureGC.
func Measure(fn func()) (time.Duration, uint64) {
	defer debug.SetGCPercent(debug.SetGCPercent(measureGC))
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
