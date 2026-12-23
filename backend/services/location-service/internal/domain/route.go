package domain

import "math"

// HaversineMeters calculates great-circle distance in meters.
func HaversineMeters(lat1, lng1, lat2, lng2 float64) int {
	const earthRadiusM = 6371000.0
	toRad := func(deg float64) float64 { return deg * math.Pi / 180.0 }
	dLat := toRad(lat2 - lat1)
	dLng := toRad(lng2 - lng1)
	a := math.Sin(dLat/2)*math.Sin(dLat/2) +
		math.Cos(toRad(lat1))*math.Cos(toRad(lat2))*
			math.Sin(dLng/2)*math.Sin(dLng/2)
	c := 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))
	return int(math.Round(earthRadiusM * c))
}

// EstimateRoute applies a 1.28 urban road factor and 32 km/h average city speed.
func EstimateRoute(lat1, lng1, lat2, lng2 float64) (distanceMeters int, durationSeconds int) {
	straight := HaversineMeters(lat1, lng1, lat2, lng2)
	if straight < 100 {
		straight = 500
	}
	road := int(math.Round(float64(straight) * 1.28))
	// 32 km/h ~= 8.89 m/s
	dur := int(math.Round(float64(road) / 8.89))
	if dur < 120 {
		dur = 120
	}
	return road, dur
}
