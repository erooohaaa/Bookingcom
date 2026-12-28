package main

import "fmt"
import "github.com/erooohaaa/Bookingcom/internal/domain"

func main() {
	var Rixos = domain.Hotel{
		ID:       1,
		Name:     "Rixos",
		City:     "Astana",
		Address:  "Dostyk 1A",
		Stars:    5,
		IsActive: true,
	}
	fmt.Println(Rixos)
	if err := Rixos.Validate(); err != nil {
		fmt.Println(err)
		return
	}

	fmt.Println("Hotel is valid")
	fmt.Println(Rixos)
}
