package clients

import (
	"net/http"

	"github.com/oracle/oci-go-sdk/v65/common"
)

// RetryPolicy is the policy every OCI client in a run is built with: common.DefaultRetryPolicy()
// with its 409 retries taken out.
//
// The default policy retries (409, IncorrectState) and (409, LockConflict) up to eight times with
// backoff, about two minutes per call. Every Remove() already turns a 409 into ErrHoldResource
// (resources/holdOn409), and libnuke retries a held item once per round, bounded by
// --max-wait-retries. Leaving the SDK's layer underneath multiplied the two: each round spent two
// minutes inside one DeleteSecurityList, so --max-wait-retries 180, meant as 180 rounds of
// ~5 s, became six hours. A security list attached to a protected subnet answers 409 forever,
// and a run holding one never finished before the CI job limit killed it, leaving no leftover
// report behind (NR-1595).
//
// 429, 5xx and network errors are still retried here: those are failures the queue does not
// see as a hold.
func RetryPolicy() common.RetryPolicy {
	return withoutConflictRetries(common.DefaultRetryPolicy())
}

// withoutConflictRetries wraps both halves of an eventually-consistent policy: the SDK picks one
// of them per call through DeterminePolicyToUse, so wrapping only the outer one would leave the
// inner one retrying 409s.
func withoutConflictRetries(policy common.RetryPolicy) common.RetryPolicy {
	shouldRetry := policy.ShouldRetryOperation
	policy.ShouldRetryOperation = func(r common.OCIOperationResponse) bool {
		if isConflict(r.Error) {
			return false
		}
		return shouldRetry(r)
	}

	if policy.NonEventuallyConsistentPolicy != nil {
		inner := withoutConflictRetries(*policy.NonEventuallyConsistentPolicy)
		policy.NonEventuallyConsistentPolicy = &inner
	}

	return policy
}

func isConflict(err error) bool {
	svcErr, ok := common.IsServiceError(err)
	return ok && svcErr.GetHTTPStatusCode() == http.StatusConflict
}
