package convert

import "fmt"

type distance float64   // distance is a custom type based on float64 in miles
type kilometers float64 // kilometers is a custom type based on float64 in kilometers

func (k kilometers) toMiles() float64 {
	return float64(k) / 1.60934
}

func (d distance) toKilometers() float64 {
	return float64(d) * 1.60934
}

func ConvertHandler() {
	fmt.Println("Learning Type Conversion")
	var dist distance = 100
	fmt.Printf("%v miles is %v kilometers\n", dist, dist.toKilometers())
	var km kilometers = 100
	fmt.Printf("%v kilometers is %v miles\n", km, km.toMiles())
}
