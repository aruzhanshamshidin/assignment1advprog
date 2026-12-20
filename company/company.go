package company

import (
	"fmt"
	"sort"
)

// Employee is anything that can describe itself
type Employee interface {
	GetDetails() string
}

type FullTimeEmployee struct {
	ID            uint64
	Name          string
	MonthlySalary float64
}

type PartTimeEmployee struct {
	ID          uint64
	Name        string
	HourlyRate  float64
	HoursWorked float64
}

func (e FullTimeEmployee) GetDetails() string {
	return fmt.Sprintf("Full-time | ID: %d | Name: %s | Monthly salary: %.2f",
		e.ID, e.Name, e.MonthlySalary)
}

func (e PartTimeEmployee) GetDetails() string {
	return fmt.Sprintf("Part-time | ID: %d | Name: %s | Rate: %.2f | Hours: %.1f | Pay: %.2f",
		e.ID, e.Name, e.HourlyRate, e.HoursWorked, e.HourlyRate*e.HoursWorked)
}

// Company keeps both kinds of employees in one map
type Company struct {
	employees map[uint64]Employee
}

func NewCompany() *Company {
	return &Company{employees: make(map[uint64]Employee)}
}

// AddEmployee fails if the ID is already used.
func (c *Company) AddEmployee(id uint64, e Employee) error {
	if _, exists := c.employees[id]; exists {
		return fmt.Errorf("employee with ID %d already exists", id)
	}
	c.employees[id] = e
	return nil
}

// ListEmployees prints the details of every employee, sorted by ID
func (c *Company) ListEmployees() {
	ids := make([]uint64, 0, len(c.employees))
	for id := range c.employees {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })

	for _, id := range ids {
		fmt.Println(c.employees[id].GetDetails())
	}
}

// Run is a small demo for the main menu
func Run() {
	c := NewCompany()
	c.AddEmployee(1, FullTimeEmployee{ID: 1, Name: "Aigerim", MonthlySalary: 500000})
	c.AddEmployee(2, PartTimeEmployee{ID: 2, Name: "Dana", HourlyRate: 2500, HoursWorked: 60})

	// Adding ID 1 a second time must give an error.
	err := c.AddEmployee(1, FullTimeEmployee{ID: 1, Name: "Copy", MonthlySalary: 1})
	if err != nil {
		fmt.Println("Error:", err)
	}

	c.ListEmployees()
}
