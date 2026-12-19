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

func (f FullTimeEmployee) GetDetails() string {
	return fmt.Sprintf("[%d] %s, full-time, salary %.2f/month", f.ID, f.Name, f.MonthlySalary)
}

func (p PartTimeEmployee) GetDetails() string {
	return fmt.Sprintf("[%d] %s, part-time, %.2f/h x %.1f h = %.2f",
		p.ID, p.Name, p.HourlyRate, p.HoursWorked, p.HourlyRate*p.HoursWorked)
}
