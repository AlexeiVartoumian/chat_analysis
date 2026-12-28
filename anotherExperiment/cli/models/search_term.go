package models

import (
	"database/sql"
	"time"
)

type Search_term struct {
	//search term id generated
	Search_term string `json:"search_term,omitempty" db:"term"`
}

type SearchWorkflow struct {
	Workflow_id      string    `json:"workflow_id,omitempty" db:"workflow_id"`
	Search_term_id   int       `json:"search_term,omitempty" db:"search_term_id"`
	Run_at           time.Time `json:"run_at,omitempty" db:"run_at"`
	Total_jobs_found int       `json:"total_jobs_found,omitempty" db:"total_jobs_found"`
	Net_new_found    int       `json:"net_new_jobs,omitempty" db:"net_new_jobs"`
}

type SearchWorkflowAsh struct {
	Workflow_id      string    `json:"workflow_id,omitempty" db:"workflow_id"`
	Run_at           time.Time `json:"run_at,omitempty" db:"run_at"`
	Total_jobs_found int       `json:"total_jobs_found,omitempty" db:"total_jobs_found"`
	Net_new_found    int       `json:"net_new_jobs,omitempty" db:"net_new_jobs"`
}

type SearchWorkflowGreen struct {
	Workflow_id      string    `json:"workflow_id,omitempty" db:"workflow_id"`
	Run_at           time.Time `json:"run_at,omitempty" db:"run_at"`
	Total_jobs_found int       `json:"total_jobs_found,omitempty" db:"total_jobs_found"`
	Net_new_found    int       `json:"net_new_jobs,omitempty" db:"net_new_jobs"`
}

type SearchWorkflowWork struct {
	Workflow_id      string    `json:"workflow_id,omitempty" db:"workflow_id"`
	Run_at           time.Time `json:"run_at,omitempty" db:"run_at"`
	Total_jobs_found int       `json:"total_jobs_found,omitempty" db:"total_jobs_found"`
	Net_new_found    int       `json:"net_new_jobs,omitempty" db:"net_new_jobs"`
}

type SearchWorkflowLev struct {
	Workflow_id      string    `json:"workflow_id,omitempty" db:"workflow_id"`
	Run_at           time.Time `json:"run_at,omitempty" db:"run_at"`
	Total_jobs_found int       `json:"total_jobs_found,omitempty" db:"total_jobs_found"`
	Net_new_found    int       `json:"net_new_jobs,omitempty" db:"net_new_jobs"`
}

type SearchWorkflowOrac struct {
	Workflow_id      string    `json:"workflow_id,omitempty" db:"workflow_id"`
	Run_at           time.Time `json:"run_at,omitempty" db:"run_at"`
	Total_jobs_found int       `json:"total_jobs_found,omitempty" db:"total_jobs_found"`
	Net_new_found    int       `json:"net_new_jobs,omitempty" db:"net_new_jobs"`
}

type SearchWorkflowSmart struct {
	Workflow_id      string    `json:"workflow_id,omitempty" db:"workflow_id"`
	Run_at           time.Time `json:"run_at,omitempty" db:"run_at"`
	Total_jobs_found int       `json:"total_jobs_found,omitempty" db:"total_jobs_found"`
	Net_new_found    int       `json:"net_new_jobs,omitempty" db:"net_new_jobs"`
}

type SearchWorkflowBambi struct {
	Workflow_id      string    `json:"workflow_id,omitempty" db:"workflow_id"`
	Run_at           time.Time `json:"run_at,omitempty" db:"run_at"`
	Total_jobs_found int       `json:"total_jobs_found,omitempty" db:"total_jobs_found"`
	Net_new_found    int       `json:"net_new_jobs,omitempty" db:"net_new_jobs"`
}

type SearchWorkflowWorkab struct {
	Workflow_id      string    `json:"workflow_id,omitempty" db:"workflow_id"`
	Run_at           time.Time `json:"run_at,omitempty" db:"run_at"`
	Total_jobs_found int       `json:"total_jobs_found,omitempty" db:"total_jobs_found"`
	Net_new_found    int       `json:"net_new_jobs,omitempty" db:"net_new_jobs"`
}

type SearchWorkflowTailor struct {
	Workflow_id      string    `db:"workflow_id"`
	Run_at           time.Time `db:"run_at"`
	Total_jobs_found int       `db:"total_jobs_found"`
	Net_new_found    int       `db:"net_new_jobs"`
}

type JOB_SEARCH_TERM struct {
	Job_id      int    `json:"id,omitempty" db:"job_id"`
	Workflow_id string `json:"workflow_id,omitempty" db:"workflow_id"`
	Is_new_job  bool   `json:"is_new_job,omitempty" db:"is_new_job"`
}

type JOB_SEARCH_TERM_DEED struct {
	Job_id      string `json:"id,omitempty" db:"job_id"`
	Workflow_id string `json:"workflow_id,omitempty" db:"workflow_id"`
	Is_new_job  bool   `json:"is_new_job,omitempty" db:"is_new_job"`
}

type JOB_SEARCH_TERM_ASH struct {
	Job_id      string `json:"id,omitempty" db:"job_id"`
	Workflow_id string `json:"workflow_id,omitempty" db:"workflow_id"`
	Is_new_job  bool   `json:"is_new_job,omitempty" db:"is_new_job"`
}

type JOB_SEARCH_TERM_MANATAL struct {
	Job_id      string `db:"job_id"`
	Workflow_id string `db:"workflow_id"`
	Is_new_job  bool   `db:"is_new_job"`
}

type JOB_SEARCH_TERM_GREEN struct {
	Job_id      int    `json:"id,omitempty" db:"job_id"`
	Workflow_id string `json:"workflow_id,omitempty" db:"workflow_id"`
	Is_new_job  bool   `json:"is_new_job,omitempty" db:"is_new_job"`
}
type JOB_SEARCH_TERM_WORK struct {
	Job_id      string `json:"id,omitempty" db:"job_id"`
	Workflow_id string `json:"workflow_id,omitempty" db:"workflow_id"`
	Is_new_job  bool   `json:"is_new_job,omitempty" db:"is_new_job"`
}

type JOB_SEARCH_TERM_BAMBI struct {
	Job_id      string `json:"id,omitempty" db:"job_id"`
	Workflow_id string `json:"workflow_id,omitempty" db:"workflow_id"`
	Is_new_job  bool   `json:"is_new_job,omitempty" db:"is_new_job"`
}

type JOB_SEARCH_TERM_WORKAB struct {
	Job_id      string `json:"id,omitempty" db:"job_id"`
	Workflow_id string `json:"workflow_id,omitempty" db:"workflow_id"`
	Is_new_job  bool   `json:"is_new_job,omitempty" db:"is_new_job"`
}

type JOB_SEARCH_TERM_LEV struct {
	Job_id      string `json:"id,omitempty" db:"job_id"`
	Workflow_id string `json:"workflow_id,omitempty" db:"workflow_id"`
	Is_new_job  bool   `json:"is_new_job,omitempty" db:"is_new_job"`
}

type JOB_SEARCH_TERM_ORAC struct {
	Job_id      string `json:"id,omitempty" db:"job_id"`
	Workflow_id string `json:"workflow_id,omitempty" db:"workflow_id"`
	Is_new_job  bool   `json:"is_new_job,omitempty" db:"is_new_job"`
}

type JOB_SEARCH_TERM_SMART struct {
	Job_id      string `json:"id,omitempty" db:"job_id"`
	Workflow_id string `json:"workflow_id,omitempty" db:"workflow_id"`
	Is_new_job  bool   `json:"is_new_job,omitempty" db:"is_new_job"`
}

type JOB_SEARCH_TERM_RIP struct {
	Job_id      string `db:"job_id"`
	Workflow_id string `db:"workflow_id"`
	Is_new_job  bool   `db:"is_new_job"`
}

type JOB_SEARCH_TERM_PIN struct {
	Job_id      string `db:"job_id"`
	Workflow_id string `db:"workflow_id"`
	Is_new_job  bool   `db:"is_new_job"`
}

type File_key struct {
	//search term id generated
	File_name string `json:"file_name,omitempty" db:"file_name"`
}

type SearchWorkflowJazz struct {
	Workflow_id      string    `db:"workflow_id"`
	Run_at           time.Time `db:"run_at"`
	Total_jobs_found int       `db:"total_jobs_found"`
	Net_new_found    int       `db:"net_new_jobs"`
}

type JOB_SEARCH_TERM_ZOHO struct {
	Job_id      string `db:"job_id"`
	Workflow_id string `db:"workflow_id"`
	Is_new_job  bool   `db:"is_new_job"`
}

type SearchWorkflowRip struct {
	Workflow_id      string    `db:"workflow_id"`
	Run_at           time.Time `db:"run_at"`
	Total_jobs_found int       `db:"total_jobs_found"`
	Net_new_found    int       `db:"net_new_jobs"`
}

type SearchWorkflowPin struct {
	Workflow_id      string    `db:"workflow_id"`
	Run_at           time.Time `db:"run_at"`
	Total_jobs_found int       `db:"total_jobs_found"`
	Net_new_found    int       `db:"net_new_jobs"`
}

type JOB_SEARCH_TERM_TAILOR struct {
	Job_id      string `db:"job_id"`
	Workflow_id string `db:"workflow_id"`
	Is_new_job  bool   `db:"is_new_job"`
}

type JOB_SEARCH_TERM_HOME struct {
	Job_id      string `db:"job_id"`
	Workflow_id string `db:"workflow_id"`
	Is_new_job  bool   `db:"is_new_job"`
}

type SearchWorkflowHome struct {
	Workflow_id      string    `db:"workflow_id"`
	Run_at           time.Time `db:"run_at"`
	Total_jobs_found int       `db:"total_jobs_found"`
	Net_new_found    int       `db:"net_new_jobs"`
}
type JOB_SEARCH_TERM_GEM struct {
	Job_id      string `db:"job_id"`
	Workflow_id string `db:"workflow_id"`
	Is_new_job  bool   `db:"is_new_job"`
}

type SearchWorkflowGem struct {
	Workflow_id      string    `db:"workflow_id"`
	Run_at           time.Time `db:"run_at"`
	Total_jobs_found int       `db:"total_jobs_found"`
	Net_new_found    int       `db:"net_new_jobs"`
}

type SearchWorkflowRecruit struct {
	Workflow_id      string    `db:"workflow_id"`
	Run_at           time.Time `db:"run_at"`
	Total_jobs_found int       `db:"total_jobs_found"`
	Net_new_found    int       `db:"net_new_jobs"`
}

type JOB_SEARCH_TERM_RECRUIT struct {
	Job_id      int64  `db:"job_id"`
	Workflow_id string `db:"workflow_id"`
	Is_new_job  bool   `db:"is_new_job"`
}

type JOB_SEARCH_TERM_JAZZ struct {
	Job_id      string `db:"job_id"`
	Workflow_id string `db:"workflow_id"`
	Is_new_job  bool   `db:"is_new_job"`
}
type SearchWorkflowBrez struct {
	Workflow_id      string    `db:"workflow_id"`
	Run_at           time.Time `db:"run_at"`
	Total_jobs_found int       `db:"total_jobs_found"`
	Net_new_found    int       `db:"net_new_jobs"`
}

type SearchWorkflowZoho struct {
	Workflow_id      string    `db:"workflow_id"`
	Run_at           time.Time `db:"run_at"`
	Total_jobs_found int       `db:"total_jobs_found"`
	Net_new_found    int       `db:"net_new_jobs"`
}

type JOB_SEARCH_TERM_BREZ struct {
	Job_id      string `db:"job_id"`
	Workflow_id string `db:"workflow_id"`
	Is_new_job  bool   `db:"is_new_job"`
}

type JOB_SEARCH_TERM_PERSONIO struct {
	Job_id      string `db:"job_id"`
	Workflow_id string `db:"workflow_id"`
	Is_new_job  bool   `db:"is_new_job"`
}

type SearchWorkflowPersonio struct {
	Workflow_id      string    `db:"workflow_id"`
	Run_at           time.Time `db:"run_at"`
	Total_jobs_found int       `db:"total_jobs_found"`
	Net_new_found    int       `db:"net_new_jobs"`
}

type SearchWorkflowIcim struct {
	Workflow_id      string    `db:"workflow_id"`
	Run_at           time.Time `db:"run_at"`
	Total_jobs_found int       `db:"total_jobs_found"`
	Net_new_found    int       `db:"net_new_jobs"`
}

type JOB_SEARCH_TERM_DOVER struct {
	Job_id      string `db:"job_id"`
	Workflow_id string `db:"workflow_id"`
	Is_new_job  bool   `db:"is_new_job"`
}
type JobSearchTermIcim struct {
	Job_id      string `db:"job_id"`
	Slug        string `db:"slug"`
	Workflow_id string `db:"workflow_id"`
	Is_new_job  bool   `db:"is_new_job"`
}

type SearchWorkflowDover struct {
	Workflow_id      string    `db:"workflow_id"`
	Run_at           time.Time `db:"run_at"`
	Total_jobs_found int       `db:"total_jobs_found"`
	Net_new_found    int       `db:"net_new_jobs"`
}

type JOB_SEARCH_TERM_JOBVITE struct {
	Job_id      string `db:"job_id"`
	Workflow_id string `db:"workflow_id"`
	Is_new_job  bool   `db:"is_new_job"`
}

type SearchWorkflowJobvite struct {
	Workflow_id      string    `db:"workflow_id"`
	Run_at           time.Time `db:"run_at"`
	Total_jobs_found int       `db:"total_jobs_found"`
	Net_new_found    int       `db:"net_new_jobs"`
}

type SearchWorkflowKeka struct {
	Workflow_id      string    `db:"workflow_id"`
	Run_at           time.Time `db:"run_at"`
	Total_jobs_found int       `db:"total_jobs_found"`
	Net_new_found    int       `db:"net_new_jobs"`
}

type SearchWorkflowManatal struct {
	Workflow_id      string    `db:"workflow_id"`
	Run_at           time.Time `db:"run_at"`
	Total_jobs_found int       `db:"total_jobs_found"`
	Net_new_found    int       `db:"net_new_jobs"`
}

type JOB_SEARCH_TERM_KEKA struct {
	Job_id      string `db:"job_id"`
	Workflow_id string `db:"workflow_id"`
	Is_new_job  bool   `db:"is_new_job"`
}

type SearchWorkflowHrm struct {
	Workflow_id      string    `db:"workflow_id"`
	Run_at           time.Time `db:"run_at"`
	Total_jobs_found int       `db:"total_jobs_found"`
	Net_new_found    int       `db:"net_new_jobs"`
}

type JOB_SEARCH_TERM_HRM struct {
	Job_id      string `db:"job_id"`
	Workflow_id string `db:"workflow_id"`
	Is_new_job  bool   `db:"is_new_job"`
}

type SearchWorkflowSF struct {
	Workflow_id      string    `db:"workflow_id"`
	Run_at           time.Time `db:"run_at"`
	Total_jobs_found int       `db:"total_jobs_found"`
	Net_new_found    int       `db:"net_new_jobs"`
}

type JOB_SEARCH_TERM_SF struct {
	Job_id      string `db:"job_id"`
	Workflow_id string `db:"workflow_id"`
	Is_new_job  bool   `db:"is_new_job"`
}

type SearchWorkflowCvlib struct {
	Workflow_id      string        `db:"workflow_id"`
	Search_term_id   sql.NullInt64 `db:"search_term_id"`
	Run_at           time.Time     `db:"run_at"`
	Total_jobs_found int           `db:"total_jobs_found"`
	Net_new_found    int           `db:"net_new_jobs"`
}

type JOB_SEARCH_TERM_CVLIB struct {
	Job_id        string         `db:"job_id"`
	Workflow_id   string         `db:"workflow_id"`
	Is_new_job    bool           `db:"is_new_job"`
	Match_quality sql.NullString `db:"match_quality"` // JSON text -> JSONB
}

type SearchWorkflowAdzu struct {
	Workflow_id      string    `db:"workflow_id"`
	Run_at           time.Time `db:"run_at"`
	Search_term      string    `db:"search_term"`
	Total_jobs_found int       `db:"total_jobs_found"`
	Net_new_found    int       `db:"net_new_jobs"`
}

type JOB_SEARCH_TERM_ADZU struct {
	Job_id       string `db:"job_id"`
	Workflow_id  string `db:"workflow_id"`
	Is_new_job   bool   `db:"is_new_job"`
	Is_top_match bool   `db:"is_top_match"`
}

type JOB_SEARCH_TERM_REED struct {
	Job_id      string `db:"job_id"`
	Workflow_id string `db:"workflow_id"`
	Is_new_job  bool   `db:"is_new_job"`
}

type SearchWorkflowReed struct {
	Workflow_id      string    `db:"workflow_id"`
	Run_at           time.Time `db:"run_at"`
	Total_jobs_found int       `db:"total_jobs_found"`
	Net_new_found    int       `db:"net_new_jobs"`
}

type SearchWorkflowTotal struct {
	Workflow_id      string    `db:"workflow_id"`
	Run_at           time.Time `db:"run_at"`
	Search_term      string    `db:"search_term"`
	Total_jobs_found int       `db:"total_jobs_found"`
	Net_new_found    int       `db:"net_new_jobs"`
}

type JOB_SEARCH_TERM_TOTAL struct {
	Job_id      string         `db:"job_id"`
	Workflow_id string         `db:"workflow_id"`
	Section     sql.NullString `db:"section"` // main / regional / semantic
	Is_new_job  bool           `db:"is_new_job"`
}
