package service

import "github.com/rzhbadhon/Teamboard/internal/policy"

// Task buckets power the overview dashboard totals and the matching task-list
// filter, so a dashboard number always equals the length of its filtered list.
const (
	BucketDone       = "done"
	BucketInProgress = "in_progress"
	BucketBlocked    = "blocked"
	BucketOverdue    = "overdue"
)

// Buckets lists every bucket in display order.
var Buckets = []string{BucketDone, BucketInProgress, BucketBlocked, BucketOverdue}

// ValidBucket reports whether b is a known bucket.
func ValidBucket(b string) bool {
	for _, bucket := range Buckets {
		if bucket == b {
			return true
		}
	}
	return false
}

// TaskInBucket applies the definition shared by the dashboard and /tasks.
// Buckets overlap on purpose: a blocked task can also be overdue.
func TaskInBucket(task Task, bucket string) bool {
	switch bucket {
	case BucketDone:
		return task.Status == string(policy.StatusDone)
	case BucketInProgress:
		return task.Status == string(policy.StatusDoing) || task.Status == string(policy.StatusReview)
	case BucketBlocked:
		return task.Status == string(policy.StatusBlocked)
	case BucketOverdue:
		return task.Overdue
	default:
		return false
	}
}
