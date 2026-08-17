package domain

type Charge struct {
	ClaimID ClaimID
	Kind    string
	Amount  Money
}
type Invoice struct {
	ClaimID ClaimID
	Charges []Charge
	Total   Money
}
