package main

import "fmt"

type Friend struct {
	Name string
	Age  int
}

type Transportation struct {
	Type string
}

func main() {
	friends := []Friend{
		{Name: "Alice", Age: 28},
		{Name: "Bob", Age: 31},
		{Name: "Charlie", Age: 25},
		// {Name: "Diana", Age: 27},
	}
	transportationtype := []Transportation{
		{Type: "S-Bahn"},
		{Type: "U-Bahn"},
		{Type: "Straßenbahn"},
	}

	if len(friends) != len(transportationtype) {
		fmt.Println("Error: friends and transportation lists must be the same length")
		return
	}

	for i, f := range friends {
		fmt.Printf("%s uses the %s\n", f.Name, transportationtype[i].Type)
	}
}
