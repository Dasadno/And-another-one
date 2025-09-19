package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
)

func linearSearch(products []Product, name string) int {
	for i, p := range products {
		fmt.Println("Шаг ", i+1)
		if p.Name == name {
			return i
		}
	}
	return -1
}

func binarySearch(products []Product, name string) int {
	low, high := 0, len(products)-1
	counter := 1
	for low <= high {
		fmt.Println("Шаг ", counter)
		counter++
		mid := (low + high) / 2
		if len(products[mid].Name) == len(name) {
			return mid
		} else if len(products[mid].Name) < len(name) {
			low = mid + 1
		} else {
			high = mid - 1
		}
	}
	return -1
}

type Product struct {
	Name  string  `json:"name"`
	Price float32 `json:"price"`
}

func main() {

	file, err := os.ReadFile("data.json")
	if err != nil {
		log.Fatal(err)
	}

	var products []Product
	err = json.Unmarshal(file, &products)
	if err != nil {
		log.Fatal(err)
	}

	linearSearch(products, "Butter")
	binarySearch(products, "Butter")
}
