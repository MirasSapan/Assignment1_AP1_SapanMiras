package company

import "testing"

func TestDuplicateEmployee(t *testing.T) {
	c := NewCompany()
	full := FullTimeEmployee{ID: 1, Name: "Amina", MonthlySalary: 350000}
	if err := c.AddEmployee(1, full); err != nil {
		t.Fatal(err)
	}
	if c.AddEmployee(1, PartTimeEmployee{ID: 1}) == nil || c.employees[1] != full {
		t.Fatal("duplicate ID changed the company")
	}
}

func ExampleCompany_ListEmployees() {
	c := NewCompany()
	c.AddEmployee(2, PartTimeEmployee{ID: 2, Name: "Arman", HourlyRate: 2500, HoursWorked: 60})
	c.AddEmployee(1, FullTimeEmployee{ID: 1, Name: "Amina", MonthlySalary: 350000})
	c.ListEmployees()
	// Output:
	// 1 | Amina | Full-time | Monthly salary: 350000.00
	// 2 | Arman | Part-time | 2500.00 per hour x 60.00 hours = 150000.00
}
