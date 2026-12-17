package company

import (
	"fmt"
	"slices"
)

type Employee interface{ GetDetails() string }

type FullTimeEmployee struct {
	ID            uint64
	Name          string
	MonthlySalary float64
}

type PartTimeEmployee struct {
	ID                      uint64
	Name                    string
	HourlyRate, HoursWorked float64
}

func (e FullTimeEmployee) GetDetails() string {
	return fmt.Sprintf("%d | %s | Full-time | Monthly salary: %.2f", e.ID, e.Name, e.MonthlySalary)
}

func (e PartTimeEmployee) GetDetails() string {
	return fmt.Sprintf("%d | %s | Part-time | %.2f per hour x %.2f hours = %.2f", e.ID, e.Name, e.HourlyRate, e.HoursWorked, e.HourlyRate*e.HoursWorked)
}

type Company struct{ employees map[uint64]Employee }

func NewCompany() *Company { return &Company{employees: make(map[uint64]Employee)} }

func (c *Company) AddEmployee(id uint64, e Employee) error {
	if _, exists := c.employees[id]; exists {
		return fmt.Errorf("employee with ID %d already exists", id)
	}
	c.employees[id] = e
	return nil
}

func (c *Company) ListEmployees() {
	var ids []uint64
	for id := range c.employees {
		ids = append(ids, id)
	}
	slices.Sort(ids)
	for _, id := range ids {
		fmt.Println(c.employees[id].GetDetails())
	}
}
