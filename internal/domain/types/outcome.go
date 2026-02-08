package types

// OutcomeStatus is provided by the external AI verifier.
type OutcomeStatus string

const (
	OutcomeSuccess OutcomeStatus = "SUCCESS"
	OutcomePartial OutcomeStatus = "PARTIAL"
	OutcomeFail    OutcomeStatus = "FAIL"
)
