package servicejob

func Capacity(technicians, slots int) int {
	if technicians < 0 || slots < 0 {
		return 0
	}
	return technicians * slots
}
