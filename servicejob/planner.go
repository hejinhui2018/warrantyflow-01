package servicejob

import "github.com/hejinhui2018/warrantyflow-01/domain"

func Plan(id domain.JobID, claim domain.ClaimID, technician string) domain.ServiceJob {
	return domain.ServiceJob{ID: id, ClaimID: claim, Technician: technician}
}
