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

func (f FullTimeEmployee) GetDetails() string {
	return fmt.Sprintf(
		"ID: %d, Name: %s, Monthly Salary: %.2f",
		f.ID, f.Name, f.MonthlySalary,
	)
}

type PartTimeEmployee struct {
	ID          uint64
	Name        string
	HourlyRate  float64
	HoursWorked int
}

func (p PartTimeEmployee) GetDetails() string {
	return fmt.Sprintf(
		"ID: %d, Name: %s, Hourly Rate: %.2f, Hours Worked: %d",
		p.ID, p.Name, p.HourlyRate, p.HoursWorked,
	)
}

type Company struct {
	employees map[uint64]Employee
}

func NewCompany() *Company {
	return &Company{
		employees: make(map[uint64]Employee),
	}
}
func (c *Company) AddEmployee(id uint64, e Employee) error {
	if _, exists := c.employees[id]; exists {
		return fmt.Errorf("Employee with id %d already exists", id)
	}
	c.employees[id] = e
	return nil
}
func (c *Company) ListEmployees() {
	for _, e := range c.employees {
		fmt.Println(e.GetDetails())
	}
}
