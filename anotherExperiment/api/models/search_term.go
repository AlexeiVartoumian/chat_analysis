package models

import "time"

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

type JOB_SEARCH_TERM struct {
	Job_id      int    `json:"id,omitempty" db:"job_id"`
	Workflow_id string `json:"workflow_id,omitempty" db:"workflow_id"`
}

type JOB_SEARCH_TERM_DEED struct {
	Job_id      string `json:"id,omitempty" db:"job_id"`
	Workflow_id string `json:"workflow_id,omitempty" db:"workflow_id"`
}

type JOB_SEARCH_TERM_WORKWEEK struct {
	Job_id      string `json:"job_id,omitempty" db:"job_id_link"`
	Workflow_id string `json:"url,omitempty" db:"job_url"`
	CompanyName string `json:"company,omitempty" db:"company"`
}

type JOB_SEARCH_TERM_BAMBIWEEK struct {
	Job_id      string `json:"job_id,omitempty" db:"job_id_link"`
	Workflow_id string `json:"url,omitempty" db:"job_url"`
	CompanyName string `json:"company,omitempty" db:"company"`
}

type JOB_SEARCH_TERM_WORKABWEEK struct {
	Job_id      string `json:"job_id,omitempty" db:"job_id_link"`
	Workflow_id string `json:"url,omitempty" db:"job_url"`
	CompanyName string `json:"company,omitempty" db:"company"`
}

type JOB_SEARCH_TERM_LEV struct {
	Job_id      int    `json:"job_id,omitempty" db:"job_id"`
	Api_url     string `json:"api_url,omitempty" db:"company_apply_url"`
	Workflow_id string `json:"url,omitempty" db:"job_url"`
	CompanyName string `json:"company,omitempty" db:"company"`
}

type JOB_SEARCH_TERM_ORAC struct {
	Job_id      string `json:"job_id,omitempty" db:"job_id_link"`
	Workflow_id string `json:"url,omitempty" db:"job_url"`
	CompanyName string `json:"company,omitempty" db:"company"`
}

type JOB_SEARCH_TERM_SMART struct {
	Job_id      string `json:"job_id,omitempty" db:"job_id_link"`
	Workflow_id string `json:"url,omitempty" db:"job_url"`
	CompanyName string `json:"company,omitempty" db:"company"`
}

type JOB_SEARCH_TERM_GREEN struct {
	Job_id      string `json:"job_id,omitempty" db:"job_id_link"`
	Workflow_id string `json:"url,omitempty" db:"job_url"`
	CompanyName string `json:"company,omitempty" db:"company"`
}

type JOB_SEARCH_TERM_ASH struct {
	Job_id      string `json:"job_id,omitempty" db:"job_id_link"`
	Workflow_id string `json:"url,omitempty" db:"job_url"`
	CompanyName string `json:"company,omitempty" db:"company"`
}

type JOB_SEARCH_TERM_RIP struct {
	Job_id      string `json:"job_id,omitempty" db:"job_id_link"`
	Workflow_id string `json:"url,omitempty" db:"job_url"`
	CompanyName string `json:"company,omitempty" db:"company"`
}

type JOB_SEARCH_TERM_RECRUIT struct {
	Job_id      string `json:"job_id,omitempty" db:"job_id_link"`
	Workflow_id string `json:"url,omitempty" db:"job_url"`
	CompanyName string `json:"company,omitempty" db:"company"`
}

type JOB_SEARCH_TERM_BREZ struct {
	Job_id      string `json:"job_id,omitempty" db:"job_id_link"`
	Workflow_id string `json:"url,omitempty" db:"job_url"`
	CompanyName string `json:"company,omitempty" db:"company"`
}

type JOB_SEARCH_TERM_TAILOR struct {
	Job_id      string `json:"job_id,omitempty" db:"job_id_link"`
	Workflow_id string `json:"url,omitempty" db:"job_url"`
	CompanyName string `json:"company,omitempty" db:"company"`
}

type JOB_SEARCH_TERM_ZOHO struct {
	Job_id      string `json:"job_id,omitempty" db:"job_id_link"`
	Workflow_id string `json:"url,omitempty" db:"job_url"`
	CompanyName string `json:"company,omitempty" db:"company"`
}

type JOB_SEARCH_TERM_JAZZ struct {
	Job_id      string `json:"job_id,omitempty" db:"job_id_link"`
	Workflow_id string `json:"url,omitempty" db:"job_url"`
	CompanyName string `json:"company,omitempty" db:"company"`
}

type JOB_SEARCH_TERM_PIN struct {
	Job_id      string `json:"job_id,omitempty" db:"job_id_link"`
	Workflow_id string `json:"url,omitempty" db:"job_url"`
	CompanyName string `json:"company,omitempty" db:"company"`
}

type JOB_SEARCH_TERM_VITE struct {
	Job_id      string `json:"job_id,omitempty" db:"job_id_link"`
	Workflow_id string `json:"url,omitempty" db:"job_url"`
	CompanyName string `json:"company,omitempty" db:"company"`
}

type JOB_SEARCH_TERM_DOV struct {
	Job_id      string `json:"job_id,omitempty" db:"job_id_link"`
	Workflow_id string `json:"url,omitempty" db:"job_url"`
	CompanyName string `json:"company,omitempty" db:"company"`
}

type JOB_SEARCH_TERM_KEK struct {
	Job_id      string `json:"job_id,omitempty" db:"job_id_link"`
	Workflow_id string `json:"url,omitempty" db:"job_url"`
	CompanyName string `json:"company,omitempty" db:"company"`
}

type JOB_SEARCH_TERM_HRM struct {
	Job_id      string `json:"job_id,omitempty" db:"job_id_link"`
	Workflow_id string `json:"url,omitempty" db:"job_url"`
	CompanyName string `json:"company,omitempty" db:"company"`
}

type JOB_SEARCH_TERM_SF struct {
	Job_id      string `json:"job_id,omitempty" db:"job_id_link"`
	Workflow_id string `json:"url,omitempty" db:"job_url"`
	CompanyName string `json:"company,omitempty" db:"company"`
}

type JOB_SEARCH_TERM_MANA struct {
	Job_id      string `json:"job_id,omitempty" db:"job_id_link"`
	Workflow_id string `json:"url,omitempty" db:"job_url"`
	CompanyName string `json:"company,omitempty" db:"company"`
}

type JOB_SEARCH_TERM_ICIM struct {
	Job_id      string `json:"job_id,omitempty" db:"job_id_link"`
	Workflow_id string `json:"url,omitempty" db:"job_url"`
	CompanyName string `json:"company,omitempty" db:"company"`
}
type JOB_SEARCH_TERM_GEM struct {
	Job_id      string `json:"job_id,omitempty" db:"job_id_link"`
	Workflow_id string `json:"url,omitempty" db:"job_url"`
	CompanyName string `json:"company,omitempty" db:"company"`
}

type JOB_SEARCH_TERM_HOME struct {
	Job_id      string `json:"job_id,omitempty" db:"job_id_link"`
	Workflow_id string `json:"url,omitempty" db:"job_url"`
	CompanyName string `json:"company,omitempty" db:"company"`
}

type JOB_SEARCH_TERM_PERS struct {
	Job_id      string `json:"job_id,omitempty" db:"job_id_link"`
	Workflow_id string `json:"url,omitempty" db:"job_url"`
	CompanyName string `json:"company,omitempty" db:"company"`
}

type File_key struct {
	//search term id generated
	File_name string `json:"file_name,omitempty" db:"file_name"`
}
