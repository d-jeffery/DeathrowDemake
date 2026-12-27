package sim

import (
	"os"
	"strconv"
)

// env caches the values read by Env. Matches run at the same time, so it is
// filled once and never changed.
var env = func() map[string]float64 {
	values := map[string]float64{}
	for _, pair := range os.Environ() {
		for i := 1; i < len(pair); i++ {
			if pair[i] != '=' {
				continue
			}
			if v, err := strconv.ParseFloat(pair[i+1:], 64); err == nil {
				values[pair[:i]] = v
			}
			break
		}
	}
	return values
}()

// Env returns the number in an environment variable, or normal if it isn't set.
// Only for tuning in a copy of the project.
func Env(name string, normal float64) float64 {
	if v, ok := env[name]; ok {
		return v
	}
	return normal
}
