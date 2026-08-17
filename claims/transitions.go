package claims

import "github.com/hejinhui2018/warrantyflow-01/domain"

func CanTransition(from, to domain.ClaimStatus) bool {
	if from.Terminal() {
		return false
	}
	switch from {
	case domain.ClaimOpen:
		return to == domain.ClaimWaitingCustomer || to == domain.ClaimWaitingPart || to == domain.ClaimInService || to == domain.ClaimRejected
	case domain.ClaimWaitingCustomer, domain.ClaimWaitingPart:
		return to == domain.ClaimOpen || to == domain.ClaimInService || to == domain.ClaimRejected
	case domain.ClaimInService:
		return to == domain.ClaimResolved || to == domain.ClaimWaitingPart
	}
	return false
}
