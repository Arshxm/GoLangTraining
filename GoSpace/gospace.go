package main

import "fmt"

func main() {

	var earthWeight int32 = 80
	const gravityRatio float32 = 0.3783

	earthWeightFloat := float32(earthWeight)

	result := earthWeightFloat * gravityRatio

	print(fmt.Sprintf("%.*f", 3, result))
}