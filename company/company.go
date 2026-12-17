package company

import "fmt"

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
	return fmt.Sprintf("%d | %s | Full-time | Monthly salary: %.2f", e.ID, e.Name, e.MonthlySalary)
}

func (e PartTimeEmployee) GetDetails() string {
	pay := e.HourlyRate * e.HoursWorked
	return fmt.Sprintf("%d | %s | Part-time | %.2f per hour x %.2f hours = %.2f", e.ID, e.Name, e.HourlyRate, e.HoursWorked, pay)
}

type Company struct {
	employees map[uint64]Employee
}

func NewCompany() *Company {
	var c Company
	c.employees = make(map[uint64]Employee)
	return &c
}

func (c *Company) AddEmployee(id uint64, e Employee) error {
	_, exists := c.employees[id]
	if exists {
		return fmt.Errorf("employee with ID %d already exists", id)
	}
	c.employees[id] = e
	return nil
}

func (c *Company) ListEmployees() {
	for _, employee := range c.employees {
		fmt.Println(employee.GetDetails())
	}
}
