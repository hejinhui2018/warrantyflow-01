package policy

import "github.com/hejinhui2018/warrantyflow-01/domain"

func CoveredKinds(p domain.WarrantyPolicy) []string {
	out := []string{}
	if p.LaborCovered {
		out = append(out, "labor")
	}
	if p.PartsCovered {
		out = append(out, "parts")
	}
	return out
}
