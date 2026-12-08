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
type GreenLifecycle struct {
	CompanyId  int      `json:"company_id,omitempty" db:"company_id"`
	CompanyURL string   `json:"company_apply_url"`
	JobIDs     []string `json:"job_ids"`
}
type WorkLifecycle struct {
	CompanyId  int      `json:"company_id,omitempty" db:"company_id"`
	CompanyURL string   `json:"company_apply_url"`
	JobIDs     []string `json:"job_ids"`
}
type BambiLifecycle struct {
	CompanyId  int      `json:"company_id,omitempty" db:"company_id"`
	CompanyURL string   `json:"company_apply_url"`
	JobIDs     []string `json:"job_ids"`
}

type WorkaworkaLifecycle struct {
	CompanyId  string   `json:"company_id,omitempty" db:"company_id"`
	CompanyURL string   `json:"company_apply_url"`
	JobIDs     []string `json:"job_ids"`
}

type OracLifecycle struct {
	CompanyId  int      `json:"company_id,omitempty" db:"company_id"`
	CompanyURL string   `json:"company_apply_url"`
	JobIDs     []string `json:"job_ids"`
}

type RipLifecycle struct {
	CompanyId  int      `json:"company_id,omitempty" db:"company_id"`
	CompanyURL string   `json:"company_apply_url"`
	JobIDs     []string `json:"job_ids"`
}
type RecruitLifecycle struct {
	CompanyId  int      `json:"company_id,omitempty" db:"company_id"`
	CompanyURL string   `json:"company_apply_url"`
	JobIDs     []string `json:"job_ids"`
}

type BrezLifecycle struct {
	CompanyId  int      `json:"company_id,omitempty" db:"company_id"`
	CompanyURL string   `json:"company_apply_url"`
	JobIDs     []string `json:"job_ids"`
}

type TailorLifecycle struct {
	CompanyId  int      `json:"company_id,omitempty" db:"company_id"`
	CompanyURL string   `json:"company_apply_url"`
	JobIDs     []string `json:"job_ids"`
}

type SmartLifecycle struct {
	CompanyId  int      `json:"company_id,omitempty" db:"company_id"`
	CompanyURL string   `json:"company_apply_url"`
	JobIDs     []string `json:"job_ids"`
}

type ZohoLifecycle struct {
	CompanyId  int      `json:"company_id,omitempty" db:"company_id"`
	CompanyURL string   `json:"company_apply_url"`
	JobIDs     []string `json:"job_ids"`
}

type JazzLifecycle struct {
	CompanyId  int      `json:"company_id,omitempty" db:"company_id"`
	CompanyURL string   `json:"company_apply_url"`
	JobIDs     []string `json:"job_ids"`
}

type PinLifecycle struct {
	CompanyId  int      `json:"company_id,omitempty" db:"company_id"`
	CompanyURL string   `json:"company_apply_url"`
	JobIDs     []string `json:"job_ids"`
}

type ViteLifecycle struct {
	CompanyId  int      `json:"company_id,omitempty" db:"company_id"`
	CompanyURL string   `json:"company_apply_url"`
	JobIDs     []string `json:"job_ids"`
}

type GemLifecycle struct {
	CompanyId  int      `json:"company_id,omitempty" db:"company_id"`
	CompanyURL string   `json:"company_apply_url"`
	JobIDs     []string `json:"job_ids"`
}

type HomeLifecycle struct {
	CompanyId  int      `json:"company_id,omitempty" db:"company_id"`
	CompanyURL string   `json:"company_apply_url"`
	JobIDs     []string `json:"job_ids"`
}

type PersLifecycle struct {
	CompanyId  int      `json:"company_id,omitempty" db:"company_id"`
	CompanyURL string   `json:"company_apply_url"`
	JobIDs     []string `json:"job_ids"`
}

type DovLifecycle struct {
	CompanyId  int      `json:"company_id,omitempty" db:"company_id"`
	CompanyURL string   `json:"company_apply_url"`
	JobIDs     []string `json:"job_ids"`
}

type KekLifecycle struct {
	CompanyId  int      `json:"company_id,omitempty" db:"company_id"`
	CompanyURL string   `json:"company_apply_url"`
	JobIDs     []string `json:"job_ids"`
}

type SfLifecycle struct {
	CompanyId  int      `json:"company_id,omitempty" db:"company_id"`
	CompanyURL string   `json:"company_apply_url"`
	JobIDs     []string `json:"job_ids"`
}

type ManaLifecycle struct {
	CompanyId  int      `json:"company_id,omitempty" db:"company_id"`
	CompanyURL string   `json:"company_apply_url"`
	JobIDs     []string `json:"job_ids"`
}

type HrmLifecycle struct {
	CompanyId  int      `json:"company_id,omitempty" db:"company_id"`
	CompanyURL string   `json:"company_apply_url"`
	JobIDs     []string `json:"job_ids"`
}

type IcimLifecycle struct {
	CompanyId  int      `json:"company_id,omitempty" db:"company_id"`
	CompanyURL string   `json:"company_apply_url"`
	JobIDs     []string `json:"job_ids"`
}
