package clients

import (
	"errors"
	"net/http"
	"testing"

	"github.com/oracle/oci-go-sdk/v65/common"
)

type serviceError struct {
	statusCode int
	code       string
}

func (e *serviceError) Error() string           { return e.code }
func (e *serviceError) GetHTTPStatusCode() int  { return e.statusCode }
func (e *serviceError) GetMessage() string      { return e.code }
func (e *serviceError) GetCode() string         { return e.code }
func (e *serviceError) GetOpcRequestID() string { return "" }

func failedResponse(err error) common.OCIOperationResponse {
	return common.NewOCIOperationResponse(nil, err, 1)
}

func TestRetryPolicyLeaves409ToTheQueue(t *testing.T) {
	t.Parallel()

	policy := RetryPolicy()
	if policy.NonEventuallyConsistentPolicy == nil {
		t.Fatal("RetryPolicy() lost eventual-consistency handling: NonEventuallyConsistentPolicy is nil")
	}

	policies := map[string]common.RetryPolicy{
		"eventually consistent": policy,
		"plain":                 *policy.NonEventuallyConsistentPolicy,
	}

	cases := []struct {
		name string
		err  error
		want bool
	}{
		{"409 IncorrectState", &serviceError{http.StatusConflict, "IncorrectState"}, false},
		{"409 LockConflict", &serviceError{http.StatusConflict, "LockConflict"}, false},
		{"429 TooManyRequests", &serviceError{http.StatusTooManyRequests, "TooManyRequests"}, true},
		{"500 InternalServerError", &serviceError{http.StatusInternalServerError, "InternalServerError"}, true},
		{"400 InvalidParameter", &serviceError{http.StatusBadRequest, "InvalidParameter"}, false},
		{"non-service error", errors.New("boom"), false},
	}

	for policyName, p := range policies {
		for _, tc := range cases {
			if got := p.ShouldRetryOperation(failedResponse(tc.err)); got != tc.want {
				t.Errorf("%s policy, %s: ShouldRetryOperation = %v, want %v", policyName, tc.name, got, tc.want)
			}
		}
	}
}

// The SDK's own default must still retry the 409 this package strips, or the test above proves
// nothing about the wrapper.
func TestDefaultRetryPolicyStillRetries409(t *testing.T) {
	t.Parallel()

	p := common.DefaultRetryPolicy()
	if !p.ShouldRetryOperation(failedResponse(&serviceError{http.StatusConflict, "IncorrectState"})) {
		t.Fatal("common.DefaultRetryPolicy() no longer retries 409 IncorrectState; RetryPolicy's premise is stale")
	}
}
