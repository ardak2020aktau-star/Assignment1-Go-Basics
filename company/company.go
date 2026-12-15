package company

import (
	"fmt"
)

// Employee defines the common behavior of employees.
type Employee interface {
	GetDetails() string
}

// FullTimeEmployee represents a full-time employee.
type FullTimeEmployee struct {
	ID            uint64
	Name          string
	MonthlySalary float64
}

func (e FullTimeEmployee) GetDetails() string {
	return fmt.Sprintf(
		"ID: %d | Name: %s | Monthly Salary: %.2f",
		e.ID, e.Name, e.MonthlySalary,
	)
}

// PartTimeEmployee represents a part-time employee.
type PartTimeEmployee struct {
	ID          uint64
	Name        string
	HourlyRate  float64
	HoursWorked float64
}

func (e PartTimeEmployee) GetDetails() string {
	return fmt.Sprintf(
		"ID: %d | Name: %s | Hourly Rate: %.2f | Hours Worked: %.2f | Total: %.2f",
		e.ID, e.Name, e.HourlyRate, e.HoursWorked,
		e.HourlyRate*e.HoursWorked,
	)
}

// Company stores employees by their IDs.
type Company struct {
	Employees map[uint64]Employee
}

// NewCompany creates a new company.
func NewCompany() *Company {
	return &Company{
		Employees: make(map[uint64]Employee),
	}
}

// AddEmployee adds an employee to the company.
func (c *Company) AddEmployee(id uint64, e Employee) error {
	if _, exists := c.Employees[id]; exists {
		return fmt.Errorf("employee with ID %d already exists", id)
	}

	c.Employees[id] = e
	return nil
}

// ListEmployees prints details of all employees.
func (c *Company) ListEmployees() {
	fmt.Println("\n========== EMPLOYEES ==========")

	for _, employee := range c.Employees {
		fmt.Println(employee.GetDetails())
	}
}
