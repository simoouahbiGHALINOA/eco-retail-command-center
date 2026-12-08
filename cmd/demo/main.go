package main

import (
	"fmt"
	"log"

	"github.com/simoouahbiGHALINOA/eco-retail-command-center/internal/commandcenter"
)

func main() {
	result, err := commandcenter.Execute([]commandcenter.Command{
		{ID: "primary", Action: "order", Priority: 5},
		{ID: "secondary", Action: "order", Priority: 2},
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Retail commerce: %v\n", result.Accepted)
}
