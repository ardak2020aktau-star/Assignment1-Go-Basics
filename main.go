package main

import (
	"fmt"

	"github.com/ardak2020aktau-star/assignment1/bank"
	"github.com/ardak2020aktau-star/assignment1/company"
	"github.com/ardak2020aktau-star/assignment1/library"
	"github.com/ardak2020aktau-star/assignment1/shapes"
)

func runCompanyDemo() {
	c := company.NewCompany()

	employee1 := company.FullTimeEmployee{
		ID:            1,
		Name:          "John",
		MonthlySalary: 3000,
	}

	employee2 := company.PartTimeEmployee{
		ID:          2,
		Name:        "Anna",
		HourlyRate:  15,
		HoursWorked: 80,
	}

	if err := c.AddEmployee(1, employee1); err != nil {
		fmt.Println("Error:", err)
	}
	if err := c.AddEmployee(2, employee2); err != nil {
		fmt.Println("Error:", err)
	}
	c.ListEmployees()
}

func main() {
	for {
		fmt.Println("\n========== ASSIGNMENT 1 ==========")
		fmt.Println("1. Library Management")
		fmt.Println("2. Shapes")
		fmt.Println("3. Company")
		fmt.Println("4. Bank Account")
		fmt.Println("0. Exit")
		fmt.Print("Choose an option: ")

		var choice int
		_, err := fmt.Scanln(&choice)

		if err != nil {
			fmt.Println("Invalid input. Enter a number.")
			continue
		}

		switch choice {
		case 1:
			library.RunMenu()

		case 2:
			shapes.RunDemo()

		case 3:
			runCompanyDemo()

		case 4:
			bank.RunMenu()

		case 0:
			fmt.Println("Goodbye!")
			return

		default:
			fmt.Println("Invalid option. Try again.")
		}
	}
}
