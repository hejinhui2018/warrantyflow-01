package domain

type ClaimStatus string

const (
	ClaimOpen            ClaimStatus = "open"
	ClaimWaitingCustomer ClaimStatus = "waiting_customer"
	ClaimWaitingPart     ClaimStatus = "waiting_part"
	ClaimInService       ClaimStatus = "in_service"
	ClaimResolved        ClaimStatus = "resolved"
	ClaimRejected        ClaimStatus = "rejected"
)

func (s ClaimStatus) Terminal() bool { return s == ClaimResolved || s == ClaimRejected }
