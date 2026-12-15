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
