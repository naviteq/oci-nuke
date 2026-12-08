package resources

import (
	"time"

	"github.com/oracle/oci-go-sdk/v65/common"
)

// scheduledDeletionCeilingDays is the longest window OCI accepts for a scheduled vault, key or
// secret deletion ("between 7 and 30 days", "between 1 and 30 days" in the SDK's doc comments).
const scheduledDeletionCeilingDays = 30

// scheduledDeletionMargin keeps a scheduled-deletion time clear of OCI's bounds. OCI measures the
// window from when it receives the request, so a TimeOfDeletion of exactly now + 1 day computed
// here arrives a few hundred milliseconds short of a day and is refused with 400 InvalidParameter
// "ScheduledTimeOfDeletion is in invalid range". That is what kept five secrets in a CI
// compartment alive for weeks (NR-1595).
const scheduledDeletionMargin = time.Hour

// scheduledDeletionTime returns the TimeOfDeletion for a window of days, clamped to
// [floorDays, scheduledDeletionCeilingDays]. A window on the ceiling is pulled in by the margin,
// every other one is pushed out by it, so neither bound is ever hit exactly.
func scheduledDeletionTime(now time.Time, days, floorDays int) common.SDKTime {
	if days < floorDays {
		days = floorDays
	}
	if days > scheduledDeletionCeilingDays {
		days = scheduledDeletionCeilingDays
	}

	window := time.Duration(days) * 24 * time.Hour
	if days == scheduledDeletionCeilingDays {
		window -= scheduledDeletionMargin
	} else {
		window += scheduledDeletionMargin
	}

	return common.SDKTime{Time: now.Add(window)}
}
