package models

import "time"

type JobLifeCycle struct {
	JobId             int        `json:"job_id,omitempty" db:"job_id"`
	JobState          string     `json:"job_state,omitempty" db:"job_state"`
	FirstSeenAt       time.Time  `json:"first_seen_at,omitempty" db:"first_seen_at"`
	LastSeenListedAt  time.Time  `json:"last_seen_listed_at,omitempty" db:"last_seen_listed_at"`
	FirstSeenClosedAt *time.Time `json:"first_seen_closed_at,omitempty" db:"first_seen_closed_at"`
	NextScanAt        *time.Time `json:"next_scan_at,omitempty" db:"next_scan_at"`
	SuspendedCount    int        `json:"suspended_count,omitempty" db:"suspended_count"`
}

type JobLifeCycleDeed struct {
	JobId             string     `json:"job_id,omitempty" db:"job_id"`
	JobState          string     `json:"job_state,omitempty" db:"job_state"`
	FirstSeenAt       time.Time  `json:"first_seen_at,omitempty" db:"first_seen_at"`
	LastSeenListedAt  time.Time  `json:"last_seen_listed_at,omitempty" db:"last_seen_listed_at"`
	FirstSeenClosedAt *time.Time `json:"first_seen_closed_at,omitempty" db:"first_seen_closed_at"`
	NextScanAt        *time.Time `json:"next_scan_at,omitempty" db:"next_scan_at"`
}

type JobLifeCycleAsh struct {
	JobId             string     `json:"job_id,omitempty" db:"job_id"`
	Job_state         bool       `json:"isListed,omitempty" db:"job_state"`
	FirstSeenAt       time.Time  `json:"first_seen_at,omitempty" db:"first_seen_at"`
	LastSeenListedAt  time.Time  `json:"last_seen_listed_at,omitempty" db:"last_seen_listed_at"`
	FirstSeenClosedAt *time.Time `json:"first_seen_closed_at,omitempty" db:"first_seen_closed_at"`
	NextScanAt        *time.Time `json:"next_scan_at,omitempty" db:"next_scan_at"`
}

type JobLifeCycleGreen struct {
	JobId             int        `json:"job_id,omitempty" db:"job_id"`
	Job_state         bool       `json:"isListed,omitempty" db:"job_state"`
	FirstSeenAt       time.Time  `json:"first_seen_at,omitempty" db:"first_seen_at"`
	LastSeenListedAt  time.Time  `json:"last_seen_listed_at,omitempty" db:"last_seen_listed_at"`
	FirstSeenClosedAt *time.Time `json:"first_seen_closed_at,omitempty" db:"first_seen_closed_at"`
	NextScanAt        *time.Time `json:"next_scan_at,omitempty" db:"next_scan_at"`
}
type JobLifeCycleWork struct {
	JobId             string     `json:"job_id,omitempty" db:"job_id"`
	Job_state         bool       `json:"isListed,omitempty" db:"job_state"`
	FirstSeenAt       time.Time  `json:"first_seen_at,omitempty" db:"first_seen_at"`
	LastSeenListedAt  time.Time  `json:"last_seen_listed_at,omitempty" db:"last_seen_listed_at"`
	FirstSeenClosedAt *time.Time `json:"first_seen_closed_at,omitempty" db:"first_seen_closed_at"`
	NextScanAt        *time.Time `json:"next_scan_at,omitempty" db:"next_scan_at"`
}

type JobLifeCycleSmart struct {
	JobId             string     `json:"job_id,omitempty" db:"job_id"`
	Job_state         bool       `json:"isListed,omitempty" db:"job_state"`
	FirstSeenAt       time.Time  `json:"first_seen_at,omitempty" db:"first_seen_at"`
	LastSeenListedAt  time.Time  `json:"last_seen_listed_at,omitempty" db:"last_seen_listed_at"`
	FirstSeenClosedAt *time.Time `json:"first_seen_closed_at,omitempty" db:"first_seen_closed_at"`
	NextScanAt        *time.Time `json:"next_scan_at,omitempty" db:"next_scan_at"`
}

type JobLifeCycleBambi struct {
	JobId             string     `json:"job_id,omitempty" db:"job_id"`
	Job_state         bool       `json:"isListed,omitempty" db:"job_state"`
	FirstSeenAt       time.Time  `json:"first_seen_at,omitempty" db:"first_seen_at"`
	LastSeenListedAt  time.Time  `json:"last_seen_listed_at,omitempty" db:"last_seen_listed_at"`
	FirstSeenClosedAt *time.Time `json:"first_seen_closed_at,omitempty" db:"first_seen_closed_at"`
	NextScanAt        *time.Time `json:"next_scan_at,omitempty" db:"next_scan_at"`
}

type JobLifeCycleWorkab struct {
	JobId             string     `json:"job_id,omitempty" db:"job_id"`
	Job_state         bool       `json:"isListed,omitempty" db:"job_state"`
	FirstSeenAt       time.Time  `json:"first_seen_at,omitempty" db:"first_seen_at"`
	LastSeenListedAt  time.Time  `json:"last_seen_listed_at,omitempty" db:"last_seen_listed_at"`
	FirstSeenClosedAt *time.Time `json:"first_seen_closed_at,omitempty" db:"first_seen_closed_at"`
	NextScanAt        *time.Time `json:"next_scan_at,omitempty" db:"next_scan_at"`
}

type JobLifeCycleLev struct {
	JobId             string     `json:"job_id,omitempty" db:"job_id"`
	Job_state         bool       `json:"isListed,omitempty" db:"job_state"`
	FirstSeenAt       time.Time  `json:"first_seen_at,omitempty" db:"first_seen_at"`
	LastSeenListedAt  time.Time  `json:"last_seen_listed_at,omitempty" db:"last_seen_listed_at"`
	FirstSeenClosedAt *time.Time `json:"first_seen_closed_at,omitempty" db:"first_seen_closed_at"`
	NextScanAt        *time.Time `json:"next_scan_at,omitempty" db:"next_scan_at"`
}

type JobLifeCycleRip struct {
	JobId             string     `json:"job_id,omitempty" db:"job_id"`
	Job_state         bool       `json:"isListed,omitempty" db:"job_state"`
	FirstSeenAt       time.Time  `json:"first_seen_at,omitempty" db:"first_seen_at"`
	LastSeenListedAt  time.Time  `json:"last_seen_listed_at,omitempty" db:"last_seen_listed_at"`
	FirstSeenClosedAt *time.Time `json:"first_seen_closed_at,omitempty" db:"first_seen_closed_at"`
	NextScanAt        *time.Time `json:"next_scan_at,omitempty" db:"next_scan_at"`
}

type JobLifeCyclePin struct {
	JobId             string     `json:"job_id,omitempty" db:"job_id"`
	Job_state         bool       `json:"isListed,omitempty" db:"job_state"`
	FirstSeenAt       time.Time  `json:"first_seen_at,omitempty" db:"first_seen_at"`
	LastSeenListedAt  time.Time  `json:"last_seen_listed_at,omitempty" db:"last_seen_listed_at"`
	FirstSeenClosedAt *time.Time `json:"first_seen_closed_at,omitempty" db:"first_seen_closed_at"`
	NextScanAt        *time.Time `json:"next_scan_at,omitempty" db:"next_scan_at"`
}

type JobLifeCycleGem struct {
	JobId             string     `json:"job_id,omitempty" db:"job_id"`
	Job_state         bool       `json:"isListed,omitempty" db:"job_state"`
	FirstSeenAt       time.Time  `json:"first_seen_at,omitempty" db:"first_seen_at"`
	LastSeenListedAt  time.Time  `json:"last_seen_listed_at,omitempty" db:"last_seen_listed_at"`
	FirstSeenClosedAt *time.Time `json:"first_seen_closed_at,omitempty" db:"first_seen_closed_at"`
	NextScanAt        *time.Time `json:"next_scan_at,omitempty" db:"next_scan_at"`
}
type JobLifeCycleJazz struct {
	JobId             string     `json:"job_id,omitempty" db:"job_id"`
	Job_state         bool       `json:"isListed,omitempty" db:"job_state"`
	FirstSeenAt       time.Time  `json:"first_seen_at,omitempty" db:"first_seen_at"`
	LastSeenListedAt  time.Time  `json:"last_seen_listed_at,omitempty" db:"last_seen_listed_at"`
	FirstSeenClosedAt *time.Time `json:"first_seen_closed_at,omitempty" db:"first_seen_closed_at"`
	NextScanAt        *time.Time `json:"next_scan_at,omitempty" db:"next_scan_at"`
}

type JobLifeCycleZoho struct {
	JobId             string     `json:"job_id,omitempty" db:"job_id"`
	Job_state         bool       `json:"isListed,omitempty" db:"job_state"`
	FirstSeenAt       time.Time  `json:"first_seen_at,omitempty" db:"first_seen_at"`
	LastSeenListedAt  time.Time  `json:"last_seen_listed_at,omitempty" db:"last_seen_listed_at"`
	FirstSeenClosedAt *time.Time `json:"first_seen_closed_at,omitempty" db:"first_seen_closed_at"`
	NextScanAt        *time.Time `json:"next_scan_at,omitempty" db:"next_scan_at"`
}

type JobLifeCycleTailor struct {
	JobId             string     `json:"job_id,omitempty" db:"job_id"`
	Job_state         bool       `json:"isListed,omitempty" db:"job_state"`
	FirstSeenAt       time.Time  `json:"first_seen_at,omitempty" db:"first_seen_at"`
	LastSeenListedAt  time.Time  `json:"last_seen_listed_at,omitempty" db:"last_seen_listed_at"`
	FirstSeenClosedAt *time.Time `json:"first_seen_closed_at,omitempty" db:"first_seen_closed_at"`
	NextScanAt        *time.Time `json:"next_scan_at,omitempty" db:"next_scan_at"`
}

type JobLifeCycleRecruit struct {
	JobId             int64      `json:"job_id,omitempty" db:"job_id"`
	Job_state         bool       `json:"isListed,omitempty" db:"job_state"`
	FirstSeenAt       time.Time  `json:"first_seen_at,omitempty" db:"first_seen_at"`
	LastSeenListedAt  time.Time  `json:"last_seen_listed_at,omitempty" db:"last_seen_listed_at"`
	FirstSeenClosedAt *time.Time `json:"first_seen_closed_at,omitempty" db:"first_seen_closed_at"`
	NextScanAt        *time.Time `json:"next_scan_at,omitempty" db:"next_scan_at"`
}

type RedirectDeed struct {
	JobId   string `json:"job_id,omitempty" db:"job_id"`
	Job_url string `json:"job_url,omitempty" db:"job_url"`
}

type JobLifeCycleBrez struct {
	JobId             string     `json:"job_id,omitempty" db:"job_id"`
	Job_state         bool       `json:"isListed,omitempty" db:"job_state"`
	FirstSeenAt       time.Time  `json:"first_seen_at,omitempty" db:"first_seen_at"`
	LastSeenListedAt  time.Time  `json:"last_seen_listed_at,omitempty" db:"last_seen_listed_at"`
	FirstSeenClosedAt *time.Time `json:"first_seen_closed_at,omitempty" db:"first_seen_closed_at"`
	NextScanAt        *time.Time `json:"next_scan_at,omitempty" db:"next_scan_at"`
}

type JobLifeCycleHome struct {
	JobId             string     `json:"job_id,omitempty" db:"job_id"`
	Job_state         bool       `json:"isListed,omitempty" db:"job_state"`
	FirstSeenAt       time.Time  `json:"first_seen_at,omitempty" db:"first_seen_at"`
	LastSeenListedAt  time.Time  `json:"last_seen_listed_at,omitempty" db:"last_seen_listed_at"`
	FirstSeenClosedAt *time.Time `json:"first_seen_closed_at,omitempty" db:"first_seen_closed_at"`
	NextScanAt        *time.Time `json:"next_scan_at,omitempty" db:"next_scan_at"`
}

type JobLifeCyclePersonio struct {
	JobId             string     `json:"job_id,omitempty" db:"job_id"`
	Job_state         bool       `json:"isListed,omitempty" db:"job_state"`
	FirstSeenAt       time.Time  `json:"first_seen_at,omitempty" db:"first_seen_at"`
	LastSeenListedAt  time.Time  `json:"last_seen_listed_at,omitempty" db:"last_seen_listed_at"`
	FirstSeenClosedAt *time.Time `json:"first_seen_closed_at,omitempty" db:"first_seen_closed_at"`
	NextScanAt        *time.Time `json:"next_scan_at,omitempty" db:"next_scan_at"`
}

type JobLifeCycleManatal struct {
	JobId             string     `json:"job_id,omitempty" db:"job_id"`
	Job_state         bool       `json:"isListed,omitempty" db:"job_state"`
	FirstSeenAt       time.Time  `json:"first_seen_at,omitempty" db:"first_seen_at"`
	LastSeenListedAt  time.Time  `json:"last_seen_listed_at,omitempty" db:"last_seen_listed_at"`
	FirstSeenClosedAt *time.Time `json:"first_seen_closed_at,omitempty" db:"first_seen_closed_at"`
	NextScanAt        *time.Time `json:"next_scan_at,omitempty" db:"next_scan_at"`
}
type JobLifeCycleDover struct {
	JobId             string     `json:"job_id,omitempty" db:"job_id"`
	Job_state         bool       `json:"isListed,omitempty" db:"job_state"`
	FirstSeenAt       time.Time  `json:"first_seen_at,omitempty" db:"first_seen_at"`
	LastSeenListedAt  time.Time  `json:"last_seen_listed_at,omitempty" db:"last_seen_listed_at"`
	FirstSeenClosedAt *time.Time `json:"first_seen_closed_at,omitempty" db:"first_seen_closed_at"`
	NextScanAt        *time.Time `json:"next_scan_at,omitempty" db:"next_scan_at"`
}

type JobLifeCycleJobvite struct {
	JobId             string     `json:"job_id,omitempty" db:"job_id"`
	Job_state         bool       `json:"isListed,omitempty" db:"job_state"`
	FirstSeenAt       time.Time  `json:"first_seen_at,omitempty" db:"first_seen_at"`
	LastSeenListedAt  time.Time  `json:"last_seen_listed_at,omitempty" db:"last_seen_listed_at"`
	FirstSeenClosedAt *time.Time `json:"first_seen_closed_at,omitempty" db:"first_seen_closed_at"`
	NextScanAt        *time.Time `json:"next_scan_at,omitempty" db:"next_scan_at"`
}

type JobLifeCycleIcim struct {
	Slug              string     `json:"company_slug,omitempty" db:"slug"`
	JobId             string     `json:"job_id,omitempty" db:"job_id"`
	Job_state         bool       `json:"isListed,omitempty" db:"job_state"`
	FirstSeenAt       time.Time  `json:"first_seen_at,omitempty" db:"first_seen_at"`
	LastSeenListedAt  time.Time  `json:"last_seen_listed_at,omitempty" db:"last_seen_listed_at"`
	FirstSeenClosedAt *time.Time `json:"first_seen_closed_at,omitempty" db:"first_seen_closed_at"`
	NextScanAt        *time.Time `json:"next_scan_at,omitempty" db:"next_scan_at"`
}

type JobLifeCycleKeka struct {
	JobId             string     `json:"job_id,omitempty" db:"job_id"`
	Job_state         bool       `json:"isListed,omitempty" db:"job_state"`
	FirstSeenAt       time.Time  `json:"first_seen_at,omitempty" db:"first_seen_at"`
	LastSeenListedAt  time.Time  `json:"last_seen_listed_at,omitempty" db:"last_seen_listed_at"`
	FirstSeenClosedAt *time.Time `json:"first_seen_closed_at,omitempty" db:"first_seen_closed_at"`
	NextScanAt        *time.Time `json:"next_scan_at,omitempty" db:"next_scan_at"`
}

type JobLifeCycleHrm struct {
	JobId             string     `json:"job_id,omitempty" db:"job_id"`
	Job_state         bool       `json:"isListed,omitempty" db:"job_state"`
	FirstSeenAt       time.Time  `json:"first_seen_at,omitempty" db:"first_seen_at"`
	LastSeenListedAt  time.Time  `json:"last_seen_listed_at,omitempty" db:"last_seen_listed_at"`
	FirstSeenClosedAt *time.Time `json:"first_seen_closed_at,omitempty" db:"first_seen_closed_at"`
	NextScanAt        *time.Time `json:"next_scan_at,omitempty" db:"next_scan_at"`
}

type JobLifeCycleSF struct {
	JobId             string     `json:"job_id,omitempty" db:"job_id"`
	Job_state         bool       `json:"isListed,omitempty" db:"job_state"`
	FirstSeenAt       time.Time  `json:"first_seen_at,omitempty" db:"first_seen_at"`
	LastSeenListedAt  time.Time  `json:"last_seen_listed_at,omitempty" db:"last_seen_listed_at"`
	FirstSeenClosedAt *time.Time `json:"first_seen_closed_at,omitempty" db:"first_seen_closed_at"`
	NextScanAt        *time.Time `json:"next_scan_at,omitempty" db:"next_scan_at"`
}

type JobLifeCycleCvlib struct {
	JobId             string     `json:"job_id,omitempty" db:"job_id"`
	Job_state         bool       `json:"isListed,omitempty" db:"job_state"`
	FirstSeenAt       time.Time  `json:"first_seen_at,omitempty" db:"first_seen_at"`
	LastSeenListedAt  time.Time  `json:"last_seen_listed_at,omitempty" db:"last_seen_listed_at"`
	FirstSeenClosedAt *time.Time `json:"first_seen_closed_at,omitempty" db:"first_seen_closed_at"`
	NextScanAt        *time.Time `json:"next_scan_at,omitempty" db:"next_scan_at"`
}

type JobLifeCycleAdzu struct {
	JobId             string     `json:"job_id,omitempty" db:"job_id"`
	Job_state         bool       `json:"isListed,omitempty" db:"job_state"`
	FirstSeenAt       time.Time  `json:"first_seen_at,omitempty" db:"first_seen_at"`
	LastSeenListedAt  time.Time  `json:"last_seen_listed_at,omitempty" db:"last_seen_listed_at"`
	FirstSeenClosedAt *time.Time `json:"first_seen_closed_at,omitempty" db:"first_seen_closed_at"`
	NextScanAt        *time.Time `json:"next_scan_at,omitempty" db:"next_scan_at"`
}

type JobLifeCycleReed struct {
	JobId             string     `json:"job_id,omitempty" db:"job_id"`
	Job_state         bool       `json:"isListed,omitempty" db:"job_state"`
	FirstSeenAt       time.Time  `json:"first_seen_at,omitempty" db:"first_seen_at"`
	LastSeenListedAt  time.Time  `json:"last_seen_listed_at,omitempty" db:"last_seen_listed_at"`
	FirstSeenClosedAt *time.Time `json:"first_seen_closed_at,omitempty" db:"first_seen_closed_at"`
	NextScanAt        *time.Time `json:"next_scan_at,omitempty" db:"next_scan_at"`
}

type JobLifeCycleTotal struct {
	JobId             string     `json:"job_id,omitempty" db:"job_id"`
	Job_state         bool       `json:"isListed,omitempty" db:"job_state"`
	FirstSeenAt       time.Time  `json:"first_seen_at,omitempty" db:"first_seen_at"`
	LastSeenListedAt  time.Time  `json:"last_seen_listed_at,omitempty" db:"last_seen_listed_at"`
	FirstSeenClosedAt *time.Time `json:"first_seen_closed_at,omitempty" db:"first_seen_closed_at"`
	NextScanAt        *time.Time `json:"next_scan_at,omitempty" db:"next_scan_at"`
}
