package task

import "time"

type Status string

const (
	StatusNew        Status = "new"
	StatusInProgress Status = "in_progress"
	StatusDone       Status = "done"
)

type PeriodType string

const (
	PeriodDaily    PeriodType = "daily"
	PeriodMonthly  PeriodType = "monthly"
	PeriodSpecific PeriodType = "specific"
	PeriodEvenOdd  PeriodType = "even_odd"
)

type EvenOddType string

const (
	Even EvenOddType = "even"
	Odd  EvenOddType = "odd"
)

type Task struct {
	ID             int64      `json:"id"`
	Title          string     `json:"title"`
	Description    string     `json:"description"`
	Status         Status     `json:"status"`
	Period         *Period    `json:"period,omitempty"`
	ScheduledDate  *time.Time `json:"scheduled_date,omitempty"`
	PeriodAnchorAt *time.Time `json:"-"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`
}

func (s Status) Valid() bool {
	switch s {
	case StatusNew, StatusInProgress, StatusDone:
		return true
	default:
		return false
	}
}
