package sqlconnect

import (
	"api/models"
	"api/utils"
	"database/sql"
	"fmt"
	"log"
	"reflect"
	"strconv"

	_ "github.com/go-sql-driver/mysql"
	"github.com/lib/pq"
	_ "github.com/lib/pq"
	"github.com/pgvector/pgvector-go"
)

type LastThreeDays struct {
	Date_posted      string
	Day_posted       string
	Title            string
	Company_name     string
	Location         string
	Salary           string
	Applicants_count string
	Apply_url        string
	Job_url          string
}

type UrlOnCompanySite struct {
	Date_posted      string
	Title            string
	Company_name     string
	Location         string
	Salary           string
	Applicants_count string
	Apply_url        string
	Job_url          string
}

type QueryResponse struct {
	Columns []ColumnMeta             `json:"columns"`
	Count   int                      `json:"count"`
	Rows    []map[string]interface{} `json:"rows"`
}
type ColumnMeta struct {
	Name string `json:"name"`
	Type string `json:"type"`
}

type SearchTerm struct {
	Search_term_id int    `json:"search_term_id"`
	Search_term    string `json:"search_term"`
}

// TODO!!! dep injection on db and close db con
func SearchSimilarJobs(query string) error {

	db, err := ConnectDb(1)

	if err != nil {
		return utils.ErrorHandler(err, "db conn error")
	}
	defer db.Close()

	embedding, err := GetEmbedding(query) //api call

	if err != nil {
		return utils.ErrorHandler(err, "failed to embed query")
	}

	rows, err := db.Query(`
    SELECT 
        jd.job_id,
        jd.job_description,
        1 - (jd.embedding <=> $1) AS cosine_similarity,
        j.title,
        c.name AS company_name,
        j.job_url
    FROM job_description jd
    JOIN jobs j ON jd.job_id = j.job_id
    JOIN company c ON j.company_id = c.company_id
    WHERE jd.embedding IS NOT NULL
    ORDER BY jd.embedding <=> $1
    LIMIT 5`,
		pgvector.NewVector(embedding),
	)
	if err != nil {
		return utils.ErrorHandler(err, "similarity search failed")
	}
	defer rows.Close()

	for rows.Next() {
		var JobId int
		var JobDescription, title, companyName, job_url string
		var similarity float64

		rows.Scan(&JobId, &JobDescription, &similarity, &title, &companyName, &job_url)
		log.Printf("%.4f | %s | %s | job_id: %d | View: %s ", similarity, title, companyName, JobId, job_url)
	}

	return nil
}

func LastThreeDaysJobs() ([]LastThreeDays, error) {

	db, err := ConnectDb(1)

	if err != nil {
		return nil, utils.ErrorHandler(err, "db conn error")
	}
	defer db.Close()

	rows, err := db.Query(`
SELECT
		j.date_posted,
		TRIM(TO_CHAR(j.date_posted, 'Day')) as day_posted,
		j.title,
		c.name as company_name,
		j.location,
		COALESCE(j.salary, 'Not Specified') as salary,
		jm.applicants_count,
		jm.company_apply_url,
		j.job_url
	FROM jobs j
	JOIN company c ON j.company_id = c.company_id
	JOIN job_metadata jm ON j.job_id = jm.job_id
	WHERE j.date_posted >= CURRENT_DATE - INTERVAL '3 days'
	AND jm.company_apply_url NOT LIKE 'https://www.linkedin%'
	AND jm.applicants_count NOT LIKE '%Reposted%'
	ORDER BY j.date_posted DESC;
	`)
	if err != nil {
		return nil, utils.ErrorHandler(err, "its funky")
	}
	defer rows.Close()

	var output []LastThreeDays

	for rows.Next() {
		var Out LastThreeDays
		//rows.Scan(&date_posted, &day_posted, &title, &company_name, &location, &salary, &applicants_count, &apply_url, &job_url)
		// log.Printf("DatePosted: %s | %s | %s | %s | %s | %s | View: %s",
		// 	date_posted, day_posted, title, company_name, location, applicants_count, apply_url)

		rows.Scan(&Out.Date_posted, &Out.Day_posted,
			&Out.Title, &Out.Company_name, &Out.Location, &Out.Salary,
			&Out.Applicants_count, &Out.Apply_url, &Out.Job_url)
		// log.Printf("DatePosted: %s | %s | %s | %s | %s | %s | View: %s",
		// 	Out.date_posted, Out.day_posted, Out.title, Out.company_name, Out.location,
		// 	Out.applicants_count, Out.apply_url)

		output = append(output, Out)
	}
	return output, nil
}

func OnlyUrlOnCompanySite() ([]UrlOnCompanySite, error) {

	db, err := ConnectDb(1)

	if err != nil {
		return nil, utils.ErrorHandler(err, "db conn error")
	}
	defer db.Close()

	rows, err := db.Query(`
	SELECT 
    j.date_posted,
    j.title,
    c.name as company_name,
    j.location,
    j.salary,
    jm.applicants_count,
    jm.company_apply_url,
    j.job_url
FROM JOBS j
JOIN COMPANY c ON j.company_id = c.company_id
LEFT JOIN JOB_METADATA jm ON j.job_id = jm.job_id
WHERE j.date_posted IS NOT NULL
  AND j.salary IS NOT NULL
  AND j.salary != 'Not specified'
  AND (jm.company_apply_url NOT LIKE 'https://www.linkedin%'
       OR jm.company_apply_url IS NULL)
ORDER BY j.date_posted DESC;
	`)

	if err != nil {
		return nil, utils.ErrorHandler(err, "hoo hhaa ")
	}
	defer rows.Close()

	var output []UrlOnCompanySite

	for rows.Next() {

		var Out UrlOnCompanySite

		rows.Scan(&Out.Date_posted, &Out.Title, &Out.Company_name,
			&Out.Location, &Out.Salary, &Out.Applicants_count,
			&Out.Apply_url, &Out.Job_url)

		output = append(output, Out)
	}
	return output, nil
}

func (s *PostgresStore) SeekExpired() ([]string, error) {

	rows, err := s.db.Query(`
		SELECT job_id FROM JOB_LIFECYCLE WHERE job_state LIKE 'LISTED' ORDER BY last_seen_listed_at ASC limit 1000;
	`)
	if err != nil {
		return nil, utils.ErrorHandler(err, "yep yep but no")
	}
	defer rows.Close()

	var output []string

	for rows.Next() {

		var res string

		rows.Scan(&res)
		output = append(output, res)
	}
	return output, nil
}

func (s *PostgresStore) SeekExpiredAuto(filetype string, firstrun bool) ([]string, error) {

	if firstrun == true {
		_, err := s.db.Exec(`
		UPDATE JOB_LIFECYCLE SET visited = FALSE`)

		if err != nil {
			return nil, utils.ErrorHandler(err, "first run errored on db output yes")
		}

	}
	var workflow string
	if filetype == "live" {
		workflow = "LISTED"
	} else {
		workflow = "SUSPENDED"
	}
	// UPDATE JOB_LIFECYCLE SET visited = TRUE where job_id IN (SELECT job_id FROM JOB_LIFECYCLE where job_state LIKE 'LISTED' and visited = FALSE limit 1000);
	// order of ops: check if first run with bool flag . if yes then all open are in unvisited state .
	// select 1000 listed roles where listed and unvisited
	// update table as visited
	// send.
	//UPDATE JOB_LIFECYCLE SET visited = TRUE where job_id IN (SELECT job_id FROM JOB_LIFECYCLE where job_state LIKE 'LISTED' and visited = FALSE limit 1000);

	rows, err := s.db.Query(`
		SELECT job_id FROM JOB_LIFECYCLE WHERE job_state LIKE $1 and visited = FALSE order by last_seen_listed_at ASC limit 1000;
	`, workflow)
	if err != nil {
		return nil, utils.ErrorHandler(err, "yep yep but no")
	}
	defer rows.Close()

	var output []string

	for rows.Next() {

		var res string

		rows.Scan(&res)
		output = append(output, res)
	}

	// then last run has been reached.
	fmt.Println(len(output))
	if len(output) == 0 {
		// leave it as visited .
		// _, err := s.db.Exec(`
		// UPDATE JOB_LIFECYCLE SET visited = FALSE`)

		// if err != nil {
		// 	return nil, utils.ErrorHandler(err, " last run errored on db output yes")
		// }
		return nil, nil
	}

	for index := range output {

		// _, err := db.Exec(`
		// UPDATE JOB_LIFECYCLE SET visited = TRUE where job_id IN (SELECT job_id FROM JOB_LIFECYCLE where job_state LIKE 'LISTED' and visited = FALSE
		// `)
		job_id := output[index]
		//fmt.Println(job_id)
		_, err := s.db.Exec(`
		 UPDATE JOB_LIFECYCLE SET visited = TRUE where job_id = $1
		 `, job_id)

		if err != nil {
			return nil, utils.ErrorHandler(err, "Update error on backfill visited tracker")
		}

	}
	return output, nil
}

func (s *PostgresStore) SeekReopened() ([]string, error) {

	rows, err := s.db.Query(`
		SELECT job_id FROM JOB_LIFECYCLE WHERE job_state LIKE 'SUSPENDED' ORDER BY last_seen_listed_at ASC limit 1000;
	`)
	if err != nil {
		return nil, utils.ErrorHandler(err, "no no but yes")
	}
	defer rows.Close()

	var output []string

	for rows.Next() {

		var res string

		rows.Scan(&res)
		output = append(output, res)
	}
	return output, nil

}
func (s *PostgresStore) GetKeys() ([]string, error) {

	rows, err := s.db.Query(`
		SELECT * from FILE_KEYS;
	`)
	if err != nil {
		return nil, utils.ErrorHandler(err, "no no but yes")
	}
	defer rows.Close()

	var output []string

	for rows.Next() {

		var res string

		rows.Scan(&res)
		output = append(output, res)
	}
	return output, nil

}

func (s *PostgresStore) GetSearchTerms(first_run bool, number_accounts int, tablename string) ([]SearchTerm, error) {

	if first_run == true {

		query := fmt.Sprintf("SELECT search_term_id , term from %s LIMIT $1", tablename)

		// 	rows, err := db.Query(`
		// 	SELECT search_term_id ,term from SEARCH_TERM LIMIT $1;
		// `, number_accounts)
		rows, err := s.db.Query(query, number_accounts)

		if err != nil {
			return nil, utils.ErrorHandler(err, "first run failure in GetSearchTerms function")
		}
		defer rows.Close()
		var output []SearchTerm

		for rows.Next() {
			var res SearchTerm

			err = rows.Scan(&res.Search_term_id, &res.Search_term)

			if err != nil {
				return nil, utils.ErrorHandler(err, "Scann load error on first run in GetSearchTerms function")
			}
			query := fmt.Sprintf("UPDATE %s SET mid_run = TRUE where search_term_id = $1;", tablename)

			_, err := s.db.Exec(query, res.Search_term_id)
			// _, err := db.Exec(`
			// UPDATE SEARCH_TERM SET mid_run = TRUE where search_term_id = $1;
			// 	`, res.Search_term_id)

			if err != nil {
				return nil, utils.ErrorHandler(err, "Update error on first run in GetSearchTerms function")
			}
			output = append(output, res)
		}
		return output, nil
	} else {

		// then we know that its automation that triggered this and number_accounts is actually searchterm id

		//order of ops : 1. update run count by search term id.
		// 2. select search term by id order by min
		// 3. check if min is equal to max then we know we are done else load and return

		if number_accounts != -1 { // backoff file will send -1 since they already updated table

			query := fmt.Sprintf("UPDATE %s SET run_count = 1 , mid_run = FALSE where search_term_id =$1", tablename)
			_, err := s.db.Exec(query, number_accounts)

			// 	_, err := db.Exec(`
			// 	UPDATE SEARCH_TERM SET run_count = 1 , mid_run = FALSE where search_term_id = $1;
			// `, number_accounts)
			if err != nil {
				return nil, utils.ErrorHandler(err, "Update error on auto in GetSearchTerms function")
			}

		}

		query := fmt.Sprintf("SELECT search_term_id , term , min(run_count) , (SELECT max(run_count) FROM %s WHERE mid_run = FALSE) AS max FROM %s WHERE mid_run = FALSE GROUP BY search_term_id HAVING run_count=(SELECT min(run_count) FROM %s) limit 1;", tablename, tablename, tablename)

		row := s.db.QueryRow(query)
		// row := db.QueryRow(`
		// 	SELECT search_term_id , term , min(run_count) , (SELECT max(run_count) FROM SEARCH_TERM WHERE mid_run = FALSE) AS max FROM SEARCH_TERM WHERE mid_run = FALSE GROUP BY search_term_id HAVING run_count=(SELECT min(run_count) FROM SEARCH_TERM)  limit 1;
		// `)
		var output []SearchTerm

		var res SearchTerm
		var min int
		var max int

		err := row.Scan(&res.Search_term_id, &res.Search_term, &min, &max)
		if err == sql.ErrNoRows {
			//at n last runs will be True for mid_run but have min count not equal to max which will return no rows
			fmt.Println("job done , waiting for remaining jobs to complete ")
			return nil, nil
		} else if err != nil {
			fmt.Println("something unexpected happened ")
			return nil, err
		}
		if min == max {
			//SHOULD only be reached if all all search terms have had a run . mid_run is false

			fmt.Println(res)
			query := fmt.Sprintf("UPDATE %s SET run_count = 0 , total_run_count = total_run_count +1;", tablename)
			_, err := s.db.Exec(query)
			// _, err := db.Exec(`
			// UPDATE SEARCH_TERM SET run_count = 0 , total_run_count = total_run_count +1;
			// `)
			if err != nil {
				return nil, utils.ErrorHandler(err, "no no but yes")
			}

			return nil, nil
		} else {
			query := fmt.Sprintf("UPDATE %s SET mid_run = TRUE where search_term_id = $1", tablename)
			_, err := s.db.Exec(query, res.Search_term_id)
			// _, err := db.Exec(`
			// UPDATE SEARCH_TERM SET mid_run = TRUE where search_term_id = $1
			// `, res.Search_term_id)
			if err != nil {
				return nil, utils.ErrorHandler(err, "no no but yes")
			}

		}
		output = append(output, res)

		return output, nil

	}

}

func (s *PostgresStore) BackoffUpdate(searchtermid int) error {

	// _, err = db.Exec(`
	//     UPDATE SEARCH_TERM SET mid_run = False, run_count = 0 WHERE search_term LIKE $1;
	// `, "%"+searchterm+"%")
	_, err := s.db.Exec(`
        UPDATE SEARCH_TERM SET mid_run = False, run_count = 0 WHERE search_term_id LIKE $1;
    `, searchtermid)
	if err != nil {
		return utils.ErrorHandler(err, "update error")
	}

	return nil
}

func (s *PostgresStore) SeekCompanyChecker() ([]models.COMPANY_DEED, error) {

	rows, err := s.db.Query(`SELECT * FROM COMPANY_DEED WHERE NOT EXISTS (SELECT * FROM COMPANY_METADATA_DEED where COMPANY_DEED.company_id = COMPANY_METADATA_deed.company_id);
`)
	if err != nil {
		return nil, utils.ErrorHandler(err, "yep yep but no")
	}
	defer rows.Close()

	var results []models.COMPANY_DEED

	for rows.Next() {

		var res models.COMPANY_DEED

		rows.Scan(&res.CompanyId, &res.Name, &res.Employer_url)
		results = append(results, res)

	}

	return results, nil
}

func (s *PostgresStore) GetCompanyDeets() ([]models.CompanyDetail, error) {

	//best effort if visited fails for whatever reason then can fall back on set difference
	rows, err := s.db.Query(`
	SELECT company_id, name FROM COMPANY WHERE NOT EXISTS ( SELECT 1 FROM COMPANY_DETAIL WHERE COMPANY_DETAIL.company_id = COMPANY.company_id) AND VISITED = FALSE LIMIT 100;`)

	if err != nil {
		return nil, utils.ErrorHandler(err, "error on CompanyDeets")
	}
	defer rows.Close()

	var output []models.CompanyDetail

	for rows.Next() {
		var res models.CompanyDetail
		err = rows.Scan(&res.Company_id, &res.Company_name)
		_, err := s.db.Exec(
			`UPDATE COMPANY SET VISITED = TRUE where company_id = $1`, res.Company_id)
		if err != nil {
			return nil, utils.ErrorHandler(err, "Scann load error on companydetails")
		}

		output = append(output, res)
	}

	fmt.Println(len(output))

	return output, nil
}
func (s *PostgresStore) RedirectIndAuto(firstrun bool) ([]models.JobRedirect_DEED, error) {

	if firstrun == true {
		_, err := s.db.Exec(`
		UPDATE JOBS_DEED SET VISITED = FALSE`)

		if err != nil {
			return nil, utils.ErrorHandler(err, "first run update error")
		}

	}
	// what we say below is give me jobs that point to real page that are still live
	// and the work for it has not been done for it
	rows, err := s.db.Query(`WITH candidate AS ( 
    SELECT job_id , job_url , JOBS_DEED.visited from JOBS_DEED where NOT EXISTS (SELECT REDIRECT_DEED.job_id from REDIRECT_DEED WHERE JOBS_DEED.job_id = REDIRECT_DEED.job_id) LIMIT 100
) SELECT candidate.job_id , candidate.job_url  FROM candidate 
JOIN JOB_LIFECYCLE_DEED on JOB_LIFECYCLE_DEED.job_id = candidate.job_id  where job_state LIKE 'False' and candidate.visited = False; 
`)

	if err != nil {
		return nil, utils.ErrorHandler(err, "query on payload messed up ")
	}
	defer rows.Close()

	var output []models.JobRedirect_DEED

	for rows.Next() {

		var res models.JobRedirect_DEED
		rows.Scan(&res.JobId, &res.JobUrl)

		_, err := s.db.Exec(
			`UPDATE JOBS_DEED SET VISITED = TRUE where job_id = $1`, res.JobId)

		if err != nil {
			fmt.Println(utils.ErrorHandler(err, "bad job"))
			continue
		}
		output = append(output, res)

	}
	fmt.Println(len(output))
	if len(output) == 0 {

		_, err := s.db.Exec(`
		UPDATE JOBS_DEED SET visited = FALSE`)

		if err != nil {
			return nil, utils.ErrorHandler(err, " last run errored on db output yes")
		}
		return nil, nil
	}
	//todo refrence the jobs-deed table to update the visited
	// then work on script
	return output, nil
}

func (s *PostgresStore) RedirectInd() ([]models.JobRedirect_DEED, error) {

	// rows, err := db.Query(`
	// SELECT job_id , job_url FROM jobs_deed limit 100;
	// `)
	rows, err := s.db.Query(`
		SELECT job_id , job_url from JOBS_DEED where NOT EXISTS (SELECT * from REDIRECT_DEED WHERE JOBS_DEED.job_id = REDIRECT_DEED.job_id) LIMIT 100;
	`)
	if err != nil {
		return nil, utils.ErrorHandler(err, "error on upload")
	}

	defer rows.Close()

	var output []models.JobRedirect_DEED
	for rows.Next() {

		var res models.JobRedirect_DEED

		err = rows.Scan(&res.JobId, &res.JobUrl)

		if err != nil {
			return nil, utils.ErrorHandler(err, "Scann load error on redirectlink")
		}

		output = append(output, res)
	}
	return output, nil

}

func (s *PostgresStore) SeekExpiredAutoDeed(firstrun bool) ([]string, error) {

	if firstrun == true {
		_, err := s.db.Exec(`
		UPDATE JOB_LIFECYCLE_DEED SET visited = FALSE`)

		if err != nil {
			return nil, utils.ErrorHandler(err, " first run errored on db output")
		}
	}

	rows, err := s.db.Query(`SELECT job_id FROM JOB_LIFECYCLE_DEED where job_state LIKE 'False' and visited = FALSE ORDER by last_seen_listed_at ASC limit 100;`)

	if err != nil {
		return nil, utils.ErrorHandler(err, "query on payload messed up ")
	}
	defer rows.Close()

	var output []string
	for rows.Next() {

		var res string

		rows.Scan(&res)

		output = append(output, res)
	}

	fmt.Println(len(output))

	if len(output) == 0 {

		_, err := s.db.Exec(
			`UPDATE JOB_LIFECYCLE_DEED SET visited = FALSE`)

		if err != nil {
			return nil, utils.ErrorHandler(err, " last run update error on visited")
		}
	}

	for index := range output {

		job_id := output[index]

		_, err := s.db.Exec(`UPDATE JOB_LIFECYCLE_DEED SET visited = TRUE where job_id = $1`, job_id)

		if err != nil {
			return nil, utils.ErrorHandler(err, "update error on lifecycle visited workflow")
		}
	}

	return output, nil
}

func (s *PostgresStore) RedirectAshLead() ([]models.JobRedirect_DEED, error) {

	rows, err := s.db.Query(`
	SELECT job_id , job_url FROM REDIRECT_DEED where job_url LIKE '%ashby%' and visited =FALSE;
	`)

	if err != nil {
		return nil, utils.ErrorHandler(err, "error on upload")
	}

	defer rows.Close()

	var output []models.JobRedirect_DEED
	for rows.Next() {

		var res models.JobRedirect_DEED

		err = rows.Scan(&res.JobId, &res.JobUrl)

		if err != nil {
			return nil, utils.ErrorHandler(err, "Scann load error on redirectlink")
		}

		output = append(output, res)
	}
	return output, nil

}

// TODO ADD TIMESTAMP ON TABLE FOR LASTSCAN
// func (s *PostgresStore) SeekAshCompany() ([]models.AshCompany, error) {

// 	rows, err := s.db.Query(`
// 	SELECT location_name , company_url , COMPANY_ASH.company_id , last_scanned_at from COMPANY_ASH , JOBS_ASH where JOBS_ASH.company_id = COMPANY_ASH.company_id order by last_scanned_at ASC limit 75;
// 	`)

// 	if err != nil {
// 		return nil, utils.ErrorHandler(err, "error on upload")
// 	}

// 	defer rows.Close()

// 	var output []models.AshCompany
// 	for rows.Next() {

// 		var res models.AshCompany

// 		err = rows.Scan(&res.LocationName, &res.CompanyUrl, &res.CompanyId, &res.Lastscannedat)

// 		if err != nil {
// 			return nil, utils.ErrorHandler(err, "Scann load error on redirectlink")
// 		}

//			output = append(output, res)
//		}
//		return output, nil
//	}
func (s *PostgresStore) SeekAshCompany(firstrun bool) ([]models.AshCompany, error) {

	if firstrun == true {
		_, err := s.db.Exec(`
		UPDATE COMPANY_ASH SET visited = FALSE`)
		if err != nil {
			return nil, utils.ErrorHandler(err, " first run errored on db output")
		}
	}
	rows, err := s.db.Query(`
		SELECT c.company_id,
		       c.company_url,
		       array_agg(j.job_id::text) AS job_ids
		FROM company_ash c
		JOIN jobs_ash j ON j.company_id = c.company_id
		JOIN job_lifecycle_ash l ON l.job_id = j.job_id
		WHERE (l.job_state = TRUE
		       OR (l.job_state = FALSE AND l.first_seen_closed_at IS NULL))
		  AND c.visited = FALSE
		GROUP BY c.company_id, c.company_url, c.last_scanned_at
		ORDER BY c.last_scanned_at ASC NULLS FIRST
		LIMIT 1;
	`)
	if err != nil {
		return nil, utils.ErrorHandler(err, "seek ash company query failed")
	}
	defer rows.Close()

	var output []models.AshCompany
	var companyIDs []string
	for rows.Next() {
		var res models.AshCompany
		var companyID string
		if err := rows.Scan(&companyID, &res.CompanyURL, pq.Array(&res.JobIDs)); err != nil {
			return nil, utils.ErrorHandler(err, "seek ash company scan failed")
		}
		output = append(output, res)
		companyIDs = append(companyIDs, companyID)
	}
	if err := rows.Err(); err != nil {
		return nil, utils.ErrorHandler(err, "seek ash company rows failed")
	}
	for _, companyID := range companyIDs {
		if _, err := s.db.Exec(
			`UPDATE company_ash SET visited = TRUE, last_scanned_at = now() WHERE company_id = $1`,
			companyID,
		); err != nil {
			return nil, utils.ErrorHandler(err, "update error on company_ash visited")
		}
	}

	return output, nil
}

func (s *PostgresStore) SeekGreenLifecycle(firstrun bool) ([]models.GreenLifecycle, error) {

	if firstrun == true {
		_, err := s.db.Exec(`
		UPDATE COMPANY_GREEN SET visited = FALSE`)
		if err != nil {
			return nil, utils.ErrorHandler(err, " first run errored on db output")
		}
	}
	rows, err := s.db.Query(`
	SELECT c.company_id,
	       c.company_url,
	       COALESCE(
	         array_agg(j.job_id::text) FILTER (WHERE l.job_state = TRUE),
	         '{}'
	       ) AS job_ids
	FROM company_green c
	LEFT JOIN jobs_green j ON j.company_id = c.company_id
	LEFT JOIN job_lifecycle_green l ON l.job_id = j.job_id
	WHERE c.visited = FALSE
	GROUP BY c.company_id, c.company_url, c.last_scanned_at
	ORDER BY c.last_scanned_at ASC NULLS FIRST
	LIMIT 1;
`)
	if err != nil {
		return nil, utils.ErrorHandler(err, "seek ash company query failed")
	}
	defer rows.Close()

	var output []models.GreenLifecycle

	for rows.Next() {
		var res models.GreenLifecycle

		if err := rows.Scan(&res.CompanyId, &res.CompanyURL, pq.Array(&res.JobIDs)); err != nil {
			return nil, utils.ErrorHandler(err, "seek ash company scan failed")
		}
		output = append(output, res)

	}
	if err := rows.Err(); err != nil {
		return nil, utils.ErrorHandler(err, "seek ash company rows failed")
	}
	for _, greenLifecycle := range output {
		if _, err := s.db.Exec(
			`UPDATE company_green SET visited = TRUE, last_scanned_at = now() WHERE company_id = $1`,
			greenLifecycle.CompanyId,
		); err != nil {
			return nil, utils.ErrorHandler(err, "update error on company_ash visited")
		}
	}

	return output, nil
}
func (s *PostgresStore) SeekLevCompany(firstrun bool) ([]models.LevCompany, error) {

	if firstrun == true {
		_, err := s.db.Exec(`
		UPDATE COMPANY_LEV SET visited = FALSE`)
		if err != nil {
			return nil, utils.ErrorHandler(err, " first run errored on db output")
		}
	}
	rows, err := s.db.Query(`
		SELECT c.company_id ,c.company_apply_url,
		       array_agg(j.job_id::text) AS job_ids
		FROM company_lev c
		JOIN jobs_lev j ON j.company_id = c.company_id
		JOIN job_lifecycle_lev l ON l.job_id = j.job_id
		WHERE l.job_state = TRUE
		  AND c.visited = FALSE
		GROUP BY c.company_id, c.company_apply_url, c.last_scanned_at
		ORDER BY c.last_scanned_at ASC NULLS FIRST
		LIMIT 1;
	`)

	if err != nil {
		return nil, utils.ErrorHandler(err, "error on upload")
	}

	defer rows.Close()

	var output []models.LevCompany
	var companyIDs []string
	for rows.Next() {

		var res models.LevCompany
		var companyID string
		if err := rows.Scan(&companyID, &res.CompanyURL, pq.Array(&res.JobIDs)); err != nil {
			return nil, utils.ErrorHandler(err, "seek ash company scan failed")
		}

		output = append(output, res)
		companyIDs = append(companyIDs, companyID)
	}
	if err := rows.Err(); err != nil {
		return nil, utils.ErrorHandler(err, "seek lev company rows failed")
	}
	for _, companyID := range companyIDs {
		if _, err := s.db.Exec(
			`UPDATE company_lev SET visited = TRUE, last_scanned_at = now() WHERE company_id = $1`,
			companyID,
		); err != nil {
			return nil, utils.ErrorHandler(err, "update error on company_ash visited")
		}
	}
	return output, nil
}

func (s *PostgresStore) SeekWorkLifecycle(firstrun bool) ([]models.WorkLifecycle, error) {

	if firstrun == true {
		_, err := s.db.Exec(`
		UPDATE COMPANY_WORK SET visited = FALSE`)
		if err != nil {
			return nil, utils.ErrorHandler(err, " first run errored on db output")
		}
	}
	rows, err := s.db.Query(`
		SELECT c.company_id,
		       c.job_board_public_url,
		       array_agg(j.job_id::text) AS job_ids
		FROM company_work c
		JOIN jobs_work j ON j.company_id = c.company_id
		JOIN job_lifecycle_work l ON l.job_id = j.job_id
		WHERE l.job_state = TRUE
		  AND c.visited = FALSE
		GROUP BY c.company_id, c.job_board_public_url, c.last_scanned_at
		ORDER BY c.last_scanned_at ASC NULLS FIRST
		LIMIT 1;
	`)
	if err != nil {
		return nil, utils.ErrorHandler(err, "seek ash company query failed")
	}
	defer rows.Close()

	var output []models.WorkLifecycle

	for rows.Next() {
		var res models.WorkLifecycle

		if err := rows.Scan(&res.CompanyId, &res.CompanyURL, pq.Array(&res.JobIDs)); err != nil {
			return nil, utils.ErrorHandler(err, "seek work company scan failed")
		}
		output = append(output, res)

	}
	if err := rows.Err(); err != nil {
		return nil, utils.ErrorHandler(err, "seek work company rows failed")
	}
	for _, greenLifecycle := range output {
		if _, err := s.db.Exec(
			`UPDATE company_work SET visited = TRUE, last_scanned_at = now() WHERE company_id = $1`,
			greenLifecycle.CompanyId,
		); err != nil {
			return nil, utils.ErrorHandler(err, "update error on company_ash visited")
		}
	}

	return output, nil
}

func (s *PostgresStore) SeekGreenCompany() ([]models.GreenbyCompany, error) {

	rows, err := s.db.Query(`
		SELECT DISTINCT ON (JOBS_GREEN.company_id) job_id, JOBS_GREEN.company_id, company_name, job_url,
       		COMPANY_GREEN.job_board_public_url, last_scanned_at
			FROM JOBS_GREEN, COMPANY_GREEN
			WHERE COMPANY_GREEN.company_id = JOBS_GREEN.company_id
			ORDER BY JOBS_GREEN.company_id, last_scanned_at ASC
			LIMIT 75;
	`)

	if err != nil {
		return nil, utils.ErrorHandler(err, "error on upload")
	}
	defer rows.Close()

	var output []models.GreenbyCompany

	for rows.Next() {

		var res models.GreenbyCompany

		err = rows.Scan(&res.JobId, &res.CompanyId, &res.CompanyName, &res.JobUrl, &res.CompanyUrl, &res.Lastscannedat)

		if err != nil {
			return nil, utils.ErrorHandler(err, "scaan load error on greenby")
		}
		output = append(output, res)

	}
	return output, nil
}

func (s *PostgresStore) RedirectGreenLead() ([]models.JobRedirect_DEED, error) {

	rows, err := s.db.Query(`
	SELECT job_id , job_url FROM REDIRECT_DEED where job_url LIKE '%greenhouse%' and visited =FALSE;
	`)

	if err != nil {
		return nil, utils.ErrorHandler(err, "error on upload")
	}

	defer rows.Close()

	var output []models.JobRedirect_DEED
	for rows.Next() {

		var res models.JobRedirect_DEED
		res.Origin = "deed"
		err = rows.Scan(&res.JobId, &res.JobUrl)

		if err != nil {
			return nil, utils.ErrorHandler(err, "Scann load error on redirectlink")
		}

		output = append(output, res)
	}
	return output, nil

}
func (s *PostgresStore) RedirectLinkGreen() ([]models.JobRedirect_LinkGreen, error) {

	rows, err := s.db.Query(`
		SELECT rl.job_id, jg.company_apply_url
		FROM redirect_link rl
		JOIN JOB_METADATA jg ON jg.job_id = rl.job_id
		JOIN JOB_LIFECYCLE jl ON jg.job_id = jl.job_id
		WHERE jg.company_apply_url LIKE '%greenhouse%'
		AND jl.job_state = 'LISTED'
		AND rl.status_green = 'pending'
		LIMIT 100;
	`)

	if err != nil {
		return nil, utils.ErrorHandler(err, "error on upload")
	}
	defer rows.Close()

	var output []models.JobRedirect_LinkGreen
	for rows.Next() {

		var res models.JobRedirect_LinkGreen

		err = rows.Scan(&res.JobId, &res.JobUrl)
		res.Origin = "link"
		if err != nil {
			return nil, utils.ErrorHandler(err, "Scann load error on redirectlink")
		}

		output = append(output, res)
	}

	if err := rows.Err(); err != nil {
		return nil, utils.ErrorHandler(err, "rows iteration error")
	}
	rows.Close() // done reading, free the connection before issuing updates

	for _, job := range output {
		_, err := s.db.Exec(`
			UPDATE redirect_link
			SET status_green = 'in_progress'
			WHERE job_id = $1;
		`, job.JobId)

		if err != nil {
			return nil, utils.ErrorHandler(err, "error updating status to in_progress")
		}
	}

	return output, nil
}

func (s *PostgresStore) RedirectLinkAsh() ([]models.JobRedirect_LinkAsh, error) {

	rows, err := s.db.Query(`
		SELECT rl.job_id, jg.company_apply_url
		FROM redirect_link rl
		JOIN JOB_METADATA jg ON jg.job_id = rl.job_id
		JOIN JOB_LIFECYCLE jl ON jg.job_id = jl.job_id
		WHERE jg.company_apply_url LIKE '%ashby%'
		AND jl.job_state = 'LISTED'
		AND rl.status_ash = 'pending'
		LIMIT 100;
	`)

	if err != nil {
		return nil, utils.ErrorHandler(err, "error on upload")
	}
	defer rows.Close()

	var output []models.JobRedirect_LinkAsh
	for rows.Next() {

		var res models.JobRedirect_LinkAsh

		err = rows.Scan(&res.JobId, &res.JobUrl)
		res.Origin = "link"
		if err != nil {
			return nil, utils.ErrorHandler(err, "Scann load error on redirectlink")
		}

		output = append(output, res)
	}

	if err := rows.Err(); err != nil {
		return nil, utils.ErrorHandler(err, "rows iteration error")
	}
	rows.Close()
	for _, job := range output {
		_, err := s.db.Exec(`
			UPDATE redirect_link
			SET status_ash = 'in_progress'
			WHERE job_id = $1;
		`, job.JobId)

		if err != nil {
			return nil, utils.ErrorHandler(err, "error updating status to in_progress")
		}
	}

	return output, nil
}

func (s *PostgresStore) SeekGreenJdChecker() ([]models.JobRedirect_LinkGreen, error) {

	rows, err := s.db.Query(`SELECT job_id , job_url FROM JOBS_GREEN where not exists (SELECT * FROM JOB_DESCRIPTIONS_GREEN WHERE jobs_GREEN.job_id = JOB_DESCRIPTIONS_GREEN.job_id) limit 75;`)

	if err != nil {
		return nil, utils.ErrorHandler(err, "yep yep but no")
	}
	defer rows.Close()

	var results []models.JobRedirect_LinkGreen

	for rows.Next() {

		var res models.JobRedirect_LinkGreen

		rows.Scan(&res.JobId, &res.JobUrl)

		results = append(results, res)
	}
	rows.Close()

	for _, job := range results {
		_, err := s.db.Exec(`
		UPDATE JOBS_GREEN SET visited = TRUE where job_id = $1;
		`, job.JobId)

		if err != nil {
			return nil, utils.ErrorHandler(err, "update error on db")
		}

	}

	return results, nil
}

func (s *PostgresStore) SendGreenCompanyQuery(first_run bool, number_accounts int, companyname string) ([]models.JOB_SEARCH_TERM_GREEN, error) {

	if first_run == true {

		rows, err := s.db.Query(`select company , careers_url from GREEN_COMPANIES_ATHENA WHERE visited = FALSE AND mid_run = FALSE LIMIT 1;`)

		if err != nil {
			return nil, utils.ErrorHandler(err, "yep yep but no")
		}
		defer rows.Close()

		var results []models.JOB_SEARCH_TERM_GREEN

		for rows.Next() {

			var res models.JOB_SEARCH_TERM_GREEN

			rows.Scan(&res.CompanyName, &res.Workflow_id)

			if _, err := s.db.Exec(
				`UPDATE GREEN_COMPANIES_ATHENA SET mid_run = TRUE WHERE company = $1`, res.CompanyName); err != nil {
				return nil, utils.ErrorHandler(err, "Update error on first run in GetSearchTerms function")
			}

			results = append(results, res)
		}
		rows.Close()
		return results, nil
	} else {
		if number_accounts != -1 { // backoff file will send -1 since they already updated table

			if _, err := s.db.Exec(
				`UPDATE GREEN_COMPANIES_ATHENA SET visited = TRUE, mid_run = FALSE WHERE company = $1`, companyname); err != nil {
				return nil, utils.ErrorHandler(err, "Update error on auto in GetSearchTerms function")
			}
		}

		query := "select company , careers_url from GREEN_COMPANIES_ATHENA WHERE visited = FALSE AND mid_run = FALSE LIMIT 1;"

		row := s.db.QueryRow(query)

		var results []models.JOB_SEARCH_TERM_GREEN

		var res models.JOB_SEARCH_TERM_GREEN

		err := row.Scan(&res.CompanyName, &res.Workflow_id)
		if err == sql.ErrNoRows {
			//at n last runs will be True for mid_run but have min count not equal to max which will return no rows
			fmt.Println("job done , waiting for remaining jobs to complete ")
			return nil, nil
		} else if err != nil {
			fmt.Println("something unexpected happened ")
			return nil, err
		} else {

			if _, err := s.db.Exec(
				`UPDATE GREEN_COMPANIES_ATHENA SET mid_run = TRUE WHERE company = $1`, res.CompanyName); err != nil {
				return nil, utils.ErrorHandler(err, "Update error claiming next job in GetSearchTerms function")
			}

		}

		results = append(results, res)

		return results, nil

	}
}

func (s *PostgresStore) SendAshCompanyQuery(first_run bool, number_accounts int, companyname string) ([]models.JOB_SEARCH_TERM_ASH, error) {

	if first_run == true {

		rows, err := s.db.Query(`select company , careers_url from ASH_COMPANIES_ATHENA WHERE visited = FALSE AND mid_run = FALSE LIMIT 1;`)

		if err != nil {
			return nil, utils.ErrorHandler(err, "yep yep but no")
		}
		defer rows.Close()

		var results []models.JOB_SEARCH_TERM_ASH

		for rows.Next() {

			var res models.JOB_SEARCH_TERM_ASH

			rows.Scan(&res.CompanyName, &res.Workflow_id)

			if _, err := s.db.Exec(
				`UPDATE ASH_COMPANIES_ATHENA SET mid_run = TRUE WHERE company = $1`, res.CompanyName); err != nil {
				return nil, utils.ErrorHandler(err, "Update error on first run in GetSearchTerms function")
			}

			results = append(results, res)
		}
		rows.Close()
		return results, nil
	} else {
		if number_accounts != -1 { // backoff file will send -1 since they already updated table

			if _, err := s.db.Exec(
				`UPDATE ASH_COMPANIES_ATHENA SET visited = TRUE, mid_run = FALSE WHERE company = $1`, companyname); err != nil {
				return nil, utils.ErrorHandler(err, "Update error on auto in GetSearchTerms function")
			}
		}

		query := "select company , careers_url from ASH_COMPANIES_ATHENA WHERE visited = FALSE AND mid_run = FALSE LIMIT 1;"

		row := s.db.QueryRow(query)

		var results []models.JOB_SEARCH_TERM_ASH

		var res models.JOB_SEARCH_TERM_ASH

		err := row.Scan(&res.CompanyName, &res.Workflow_id)
		if err == sql.ErrNoRows {
			//at n last runs will be True for mid_run but have min count not equal to max which will return no rows
			fmt.Println("job done , waiting for remaining jobs to complete ")
			return nil, nil
		} else if err != nil {
			fmt.Println("something unexpected happened ")
			return nil, err
		} else {

			if _, err := s.db.Exec(
				`UPDATE ASH_COMPANIES_ATHENA SET mid_run = TRUE WHERE company = $1`, res.CompanyName); err != nil {
				return nil, utils.ErrorHandler(err, "Update error claiming next job in GetSearchTerms function")
			}

		}

		results = append(results, res)

		return results, nil

	}
}

func (s *PostgresStore) SeekAshJdChecker() ([]models.JobRedirect_LinkAsh, error) {

	rows, err := s.db.Query(`SELECT job_id , job_url FROM JOBS_ASH where not exists (SELECT * FROM JOB_DESCRIPTIONS_ASH WHERE JOBS_ASH.job_id = JOB_DESCRIPTIONS_ASH.job_id) limit 75;`)

	if err != nil {
		return nil, utils.ErrorHandler(err, "yep yep but no")
	}
	defer rows.Close()

	var results []models.JobRedirect_LinkAsh

	for rows.Next() {

		var res models.JobRedirect_LinkAsh

		rows.Scan(&res.JobId, &res.JobUrl)

		results = append(results, res)
	}
	rows.Close()

	for _, job := range results {
		_, err := s.db.Exec(`
		UPDATE JOBS_ASH SET visited = TRUE where job_id = $1;
		`, job.JobId)

		if err != nil {
			return nil, utils.ErrorHandler(err, "update error on db")
		}

	}

	return results, nil
}

func (s *PostgresStore) SeekDeedJdChecker() ([]models.JobRedirect_LinkAsh, error) {

	//rows, err := s.db.Query(`SELECT job_id  FROM JOBS_DEED where VISITED = FALSE and not exists (SELECT * FROM JOB_DESCRIPTION_DEED WHERE JOBS_DEED.job_id = JOB_DESCRIPTION_DEED.job_id) order by date_advertised desc limit 75;`)
	rows, err := s.db.Query(`SELECT JOBS_DEED.job_id  FROM JOBS_DEED JOIN JOB_LIFECYCLE_DEED on JOB_LIFECYCLE_DEED.job_id = JOBS_DEED.job_id where JOB_LIFECYCLE_DEED.job_state LIKE 'False' and not exists (SELECT * FROM JOB_DESCRIPTION_DEED WHERE JOBS_DEED.job_id = JOB_DESCRIPTION_DEED.job_id) order by date_advertised desc limit 75;`)
	if err != nil {
		return nil, utils.ErrorHandler(err, "yep yep but no")
	}
	defer rows.Close()

	var results []models.JobRedirect_LinkAsh

	for rows.Next() {

		var res models.JobRedirect_LinkAsh

		rows.Scan(&res.JobId)

		results = append(results, res)
	}
	rows.Close()

	for _, job := range results {
		_, err := s.db.Exec(`
		UPDATE JOBS_DEED SET visited = TRUE where job_id = $1;
		`, job.JobId)

		if err != nil {
			return nil, utils.ErrorHandler(err, "update error on db")
		}

	}

	return results, nil
}

func (s *PostgresStore) SeekWorkJdChecker(firstrun bool) ([]models.SeekWorkJob, error) {

	if firstrun == true {
		_, err := s.db.Exec(`
		UPDATE JOB_LIFECYCLE_WORK SET visited = FALSE WHERE job_state = FALSE`)
		if err != nil {
			return nil, utils.ErrorHandler(err, " first run errored on db output")
		}
	}
	//TODO fix compare againt open only and then aggreaget by company
	rows, err := s.db.Query(`SELECT JOBS_WORK.job_id ,api_endpoint from JOBS_WORK JOIN job_lifecycle_work l ON l.job_id = jobs_work.job_id where l.job_state = TRUE and  l.visited = False and not exists (SELECT from JOB_DESCRIPTIONS_WORK WHERE jobs_work.job_id = job_descriptions_work.job_id) limit 350;`)

	if err != nil {
		return nil, utils.ErrorHandler(err, "yep yep but no")
	}
	defer rows.Close()

	var results []models.SeekWorkJob

	for rows.Next() {

		var res models.SeekWorkJob

		rows.Scan(&res.JobID, &res.APIEndpoint)

		results = append(results, res)
	}
	if err := rows.Err(); err != nil {
		return nil, utils.ErrorHandler(err, "seek work company rows failed")
	}
	for _, greenLifecycle := range results {
		if _, err := s.db.Exec(
			`UPDATE JOB_LIFECYCLE_WORK SET visited = TRUE WHERE job_id = $1`,
			greenLifecycle.JobID,
		); err != nil {
			return nil, utils.ErrorHandler(err, "update error on company_ash visited")
		}
	}

	return results, nil
}

func (s *PostgresStore) SendWorkweek(first_run bool, number_accounts int, companyname string) ([]models.JOB_SEARCH_TERM_WORKWEEK, error) {

	if companyname != "" {
		return s.SendWorkCompanyQuery(first_run, number_accounts, companyname)
	}
	//rows, err := s.db.Query(`SELECT JOBS.job_id , company_apply_url from JOBS  JOIN JOB_METADATA on JOBS.job_id = JOB_METADATA.job_id JOIN JOB_LIFECYCLE on JOBS.job_id = JOB_LIFECYCLE.job_id WHERE JOB_LIFECYCLE.job_state LIKE 'LISTED' and company_apply_url LIKE '%workday%' limit 10;`)
	if first_run == true {
		rows, err := s.db.Query(`SELECT job_id_link, job_url FROM WORK_LINK
		 WHERE visited = FALSE AND mid_run = FALSE LIMIT 1`)

		if err != nil {
			return nil, utils.ErrorHandler(err, "yep yep but no")
		}
		defer rows.Close()

		var results []models.JOB_SEARCH_TERM_WORKWEEK

		for rows.Next() {
			var jobID int
			var res models.JOB_SEARCH_TERM_WORKWEEK

			rows.Scan(&jobID, &res.Workflow_id)

			if _, err := s.db.Exec(
				`UPDATE WORK_LINK SET mid_run = TRUE WHERE job_id_link = $1`, jobID); err != nil {
				return nil, utils.ErrorHandler(err, "Update error on first run in GetSearchTerms function")
			}
			res.Job_id = strconv.Itoa(jobID)
			results = append(results, res)
		}
		rows.Close()
		return results, nil
	} else {
		if number_accounts != -1 { // backoff file will send -1 since they already updated table

			if _, err := s.db.Exec(
				`UPDATE WORK_LINK SET visited = TRUE, mid_run = FALSE WHERE job_id_link = $1`, number_accounts); err != nil {
				return nil, utils.ErrorHandler(err, "Update error on auto in GetSearchTerms function")
			}
		}

		query := "SELECT job_id_link , job_url FROM WORK_LINK where visited  = FALSE and mid_run = FALSE LIMIT 1;"

		row := s.db.QueryRow(query)

		var results []models.JOB_SEARCH_TERM_WORKWEEK

		var res models.JOB_SEARCH_TERM_WORKWEEK

		var jobId int
		err := row.Scan(&jobId, &res.Workflow_id)
		if err == sql.ErrNoRows {
			//at n last runs will be True for mid_run but have min count not equal to max which will return no rows
			fmt.Println("job done , waiting for remaining jobs to complete ")
			return nil, nil
		} else if err != nil {
			fmt.Println("something unexpected happened ")
			return nil, err
		} else {

			if _, err := s.db.Exec(
				`UPDATE WORK_LINK SET mid_run = TRUE WHERE job_id_link = $1`, jobId); err != nil {
				return nil, utils.ErrorHandler(err, "Update error claiming next job in GetSearchTerms function")
			}

		}
		res.Job_id = strconv.Itoa(jobId)
		results = append(results, res)

		return results, nil

	}

}

func (s *PostgresStore) SendWorkCompanyQuery(first_run bool, number_accounts int, companyname string) ([]models.JOB_SEARCH_TERM_WORKWEEK, error) {

	if first_run == true {

		rows, err := s.db.Query(`select company , careers_url from WORK_COMPANIES_ATHENA WHERE visited = FALSE AND mid_run = FALSE LIMIT 1;`)

		if err != nil {
			return nil, utils.ErrorHandler(err, "yep yep but no")
		}
		defer rows.Close()

		var results []models.JOB_SEARCH_TERM_WORKWEEK

		for rows.Next() {

			var res models.JOB_SEARCH_TERM_WORKWEEK

			rows.Scan(&res.CompanyName, &res.Workflow_id)

			if _, err := s.db.Exec(
				`UPDATE WORK_COMPANIES_ATHENA SET mid_run = TRUE WHERE company = $1`, res.CompanyName); err != nil {
				return nil, utils.ErrorHandler(err, "Update error on first run in GetSearchTerms function")
			}

			results = append(results, res)
		}
		rows.Close()
		return results, nil
	} else {
		if number_accounts != -1 { // backoff file will send -1 since they already updated table

			if _, err := s.db.Exec(
				`UPDATE WORK_COMPANIES_ATHENA SET visited = TRUE, mid_run = FALSE WHERE company = $1`, companyname); err != nil {
				return nil, utils.ErrorHandler(err, "Update error on auto in GetSearchTerms function")
			}
		}

		query := "select company , careers_url from WORK_COMPANIES_ATHENA WHERE visited = FALSE AND mid_run = FALSE LIMIT 1;"

		row := s.db.QueryRow(query)

		var results []models.JOB_SEARCH_TERM_WORKWEEK

		var res models.JOB_SEARCH_TERM_WORKWEEK

		err := row.Scan(&res.CompanyName, &res.Workflow_id)
		if err == sql.ErrNoRows {
			//at n last runs will be True for mid_run but have min count not equal to max which will return no rows
			fmt.Println("job done , waiting for remaining jobs to complete ")
			return nil, nil
		} else if err != nil {
			fmt.Println("something unexpected happened ")
			return nil, err
		} else {

			if _, err := s.db.Exec(
				`UPDATE WORK_COMPANIES_ATHENA SET mid_run = TRUE WHERE company = $1`, res.CompanyName); err != nil {
				return nil, utils.ErrorHandler(err, "Update error claiming next job in GetSearchTerms function")
			}

		}

		results = append(results, res)

		return results, nil

	}
}

func (s *PostgresStore) SendLevQuery(first_run bool, number_accounts int, companyname string) ([]models.JOB_SEARCH_TERM_LEV, error) {

	if companyname != "" {
		return s.SendLevCompanyQuery(first_run, number_accounts, companyname)
	}

	if first_run == true {

		rows, err := s.db.Query(
			`SELECT job_id_link, job_url FROM LEV_LINK
		 WHERE visited = FALSE AND mid_run = FALSE LIMIT $1`, number_accounts)

		if err != nil {
			return nil, utils.ErrorHandler(err, "first run failure in GetSearchTerms function")
		}
		defer rows.Close()
		var output []models.JOB_SEARCH_TERM_LEV

		for rows.Next() {
			var res models.JOB_SEARCH_TERM_LEV

			err = rows.Scan(&res.Job_id, &res.Api_url)

			if err != nil {
				return nil, utils.ErrorHandler(err, "Scann load error on first run in GetSearchTerms function")
			}
			if _, err := s.db.Exec(
				`UPDATE LEV_LINK SET mid_run = TRUE WHERE job_id_link = $1`, res.Job_id); err != nil {
				return nil, utils.ErrorHandler(err, "Update error on first run in GetSearchTerms function")
			}

			output = append(output, res)
		}
		return output, nil
	} else {

		if number_accounts != -1 { // backoff file will send -1 since they already updated table

			if _, err := s.db.Exec(
				`UPDATE LEV_LINK SET visited = TRUE, mid_run = FALSE WHERE job_id_link = $1`, number_accounts); err != nil {
				return nil, utils.ErrorHandler(err, "Update error on auto in GetSearchTerms function")
			}
		}

		query := "SELECT job_id_link , job_url FROM LEV_LINK where visited  = FALSE and mid_run = FALSE LIMIT 1;"

		row := s.db.QueryRow(query)

		var output []models.JOB_SEARCH_TERM_LEV

		var res models.JOB_SEARCH_TERM_LEV

		err := row.Scan(&res.Job_id, &res.Api_url)
		if err == sql.ErrNoRows {
			//at n last runs will be True for mid_run but have min count not equal to max which will return no rows
			fmt.Println("job done , waiting for remaining jobs to complete ")
			return nil, nil
		} else if err != nil {
			fmt.Println("something unexpected happened ")
			return nil, err
		} else {

			if _, err := s.db.Exec(
				`UPDATE LEV_LINK SET mid_run = TRUE WHERE job_id_link = $1`, res.Job_id); err != nil {
				return nil, utils.ErrorHandler(err, "Update error claiming next job in GetSearchTerms function")
			}

		}
		output = append(output, res)

		return output, nil

	}

}

func (s *PostgresStore) SendLevCompanyQuery(first_run bool, number_accounts int, companyname string) ([]models.JOB_SEARCH_TERM_LEV, error) {

	if first_run == true {

		rows, err := s.db.Query(`select company , careers_url from LEV_COMPANIES_ATHENA WHERE visited = FALSE AND mid_run = FALSE LIMIT 1;`)

		if err != nil {
			return nil, utils.ErrorHandler(err, "yep yep but no")
		}
		defer rows.Close()

		var results []models.JOB_SEARCH_TERM_LEV

		for rows.Next() {

			var res models.JOB_SEARCH_TERM_LEV

			rows.Scan(&res.CompanyName, &res.Workflow_id)

			if _, err := s.db.Exec(
				`UPDATE LEV_COMPANIES_ATHENA SET mid_run = TRUE WHERE company = $1`, res.CompanyName); err != nil {
				return nil, utils.ErrorHandler(err, "Update error on first run in GetSearchTerms function")
			}

			results = append(results, res)
		}
		rows.Close()
		return results, nil
	} else {
		if number_accounts != -1 { // backoff file will send -1 since they already updated table

			if _, err := s.db.Exec(
				`UPDATE LEV_COMPANIES_ATHENA SET visited = TRUE, mid_run = FALSE WHERE company = $1`, companyname); err != nil {
				return nil, utils.ErrorHandler(err, "Update error on auto in GetSearchTerms function")
			}
		}

		query := "select company , careers_url from LEV_COMPANIES_ATHENA WHERE visited = FALSE AND mid_run = FALSE LIMIT 1;"

		row := s.db.QueryRow(query)

		var results []models.JOB_SEARCH_TERM_LEV

		var res models.JOB_SEARCH_TERM_LEV

		err := row.Scan(&res.CompanyName, &res.Workflow_id)
		if err == sql.ErrNoRows {
			//at n last runs will be True for mid_run but have min count not equal to max which will return no rows
			fmt.Println("job done , waiting for remaining jobs to complete ")
			return nil, nil
		} else if err != nil {
			fmt.Println("something unexpected happened ")
			return nil, err
		} else {

			if _, err := s.db.Exec(
				`UPDATE LEV_COMPANIES_ATHENA SET mid_run = TRUE WHERE company = $1`, res.CompanyName); err != nil {
				return nil, utils.ErrorHandler(err, "Update error claiming next job in GetSearchTerms function")
			}

		}
		results = append(results, res)

		return results, nil
	}
}

func (s *PostgresStore) SendOracQuery(first_run bool, number_accounts int, companyname string) ([]models.JOB_SEARCH_TERM_ORAC, error) {

	if companyname != "" {
		return s.SendOracCompanyQuery(first_run, number_accounts, companyname)
	}
	//rows, err := s.db.Query(`SELECT JOBS.job_id , company_apply_url from JOBS  JOIN JOB_METADATA on JOBS.job_id = JOB_METADATA.job_id JOIN JOB_LIFECYCLE on JOBS.job_id = JOB_LIFECYCLE.job_id WHERE JOB_LIFECYCLE.job_state LIKE 'LISTED' and company_apply_url LIKE '%workday%' limit 10;`)
	if first_run == true {
		rows, err := s.db.Query(`SELECT job_id_link, job_url FROM ORAC_LINK
		 WHERE visited = FALSE AND mid_run = FALSE LIMIT 1`)

		if err != nil {
			return nil, utils.ErrorHandler(err, "yep yep but no")
		}
		defer rows.Close()

		var results []models.JOB_SEARCH_TERM_ORAC

		for rows.Next() {
			var jobID int
			var res models.JOB_SEARCH_TERM_ORAC

			rows.Scan(&jobID, &res.Workflow_id)

			if _, err := s.db.Exec(
				`UPDATE ORAC_LINK SET mid_run = TRUE WHERE job_id_link = $1`, jobID); err != nil {
				return nil, utils.ErrorHandler(err, "Update error on first run in GetSearchTerms function")
			}
			res.Job_id = strconv.Itoa(jobID)
			results = append(results, res)
		}
		rows.Close()
		return results, nil
	} else {
		if number_accounts != -1 { // backoff file will send -1 since they already updated table

			if _, err := s.db.Exec(
				`UPDATE ORAC_LINK SET visited = TRUE, mid_run = FALSE WHERE job_id_link = $1`, number_accounts); err != nil {
				return nil, utils.ErrorHandler(err, "Update error on auto in GetSearchTerms function")
			}
		}

		query := "SELECT job_id_link , job_url FROM ORAC_LINK where visited  = FALSE and mid_run = FALSE LIMIT 1;"

		row := s.db.QueryRow(query)

		var results []models.JOB_SEARCH_TERM_ORAC

		var res models.JOB_SEARCH_TERM_ORAC

		var jobId int
		err := row.Scan(&jobId, &res.Workflow_id)
		if err == sql.ErrNoRows {
			//at n last runs will be True for mid_run but have min count not equal to max which will return no rows
			fmt.Println("job done , waiting for remaining jobs to complete ")
			return nil, nil
		} else if err != nil {
			fmt.Println("something unexpected happened ")
			return nil, err
		} else {

			if _, err := s.db.Exec(
				`UPDATE ORAC_LINK SET mid_run = TRUE WHERE job_id_link = $1`, jobId); err != nil {
				return nil, utils.ErrorHandler(err, "Update error claiming next job in GetSearchTerms function")
			}

		}
		res.Job_id = strconv.Itoa(jobId)
		results = append(results, res)

		return results, nil

	}

}

func (s *PostgresStore) SendOracCompanyQuery(first_run bool, number_accounts int, companyname string) ([]models.JOB_SEARCH_TERM_ORAC, error) {

	if first_run == true {

		rows, err := s.db.Query(`select company , careers_url from ORAC_COMPANIES_ATHENA WHERE visited = FALSE AND mid_run = FALSE LIMIT 1;`)

		if err != nil {
			return nil, utils.ErrorHandler(err, "yep yep but no")
		}
		defer rows.Close()

		var results []models.JOB_SEARCH_TERM_ORAC

		for rows.Next() {

			var res models.JOB_SEARCH_TERM_ORAC

			rows.Scan(&res.CompanyName, &res.Workflow_id)

			if _, err := s.db.Exec(
				`UPDATE ORAC_COMPANIES_ATHENA SET mid_run = TRUE WHERE company = $1`, res.CompanyName); err != nil {
				return nil, utils.ErrorHandler(err, "Update error on first run in GetSearchTerms function")
			}

			results = append(results, res)
		}
		rows.Close()
		return results, nil
	} else {
		if number_accounts != -1 { // backoff file will send -1 since they already updated table

			if _, err := s.db.Exec(
				`UPDATE ORAC_COMPANIES_ATHENA SET visited = TRUE, mid_run = FALSE WHERE company = $1`, companyname); err != nil {
				return nil, utils.ErrorHandler(err, "Update error on auto in GetSearchTerms function")
			}
		}

		query := "select company , careers_url from ORAC_COMPANIES_ATHENA WHERE visited = FALSE AND mid_run = FALSE LIMIT 1;"

		row := s.db.QueryRow(query)

		var results []models.JOB_SEARCH_TERM_ORAC

		var res models.JOB_SEARCH_TERM_ORAC

		err := row.Scan(&res.CompanyName, &res.Workflow_id)
		if err == sql.ErrNoRows {
			//at n last runs will be True for mid_run but have min count not equal to max which will return no rows
			fmt.Println("job done , waiting for remaining jobs to complete ")
			return nil, nil
		} else if err != nil {
			fmt.Println("something unexpected happened ")
			return nil, err
		} else {

			if _, err := s.db.Exec(
				`UPDATE ORAC_COMPANIES_ATHENA SET mid_run = TRUE WHERE company = $1`, res.CompanyName); err != nil {
				return nil, utils.ErrorHandler(err, "Update error claiming next job in GetSearchTerms function")
			}

		}

		results = append(results, res)

		return results, nil

	}
}

func (s *PostgresStore) SeekOracLifecycle(firstrun bool, cloudprovider string) ([]models.OracLifecycle, error) {

	if cloudprovider != "" {
		return s.SeekOracLifecycleSender(firstrun, cloudprovider)
	}
	if firstrun == true {
		_, err := s.db.Exec(`
		UPDATE COMPANY_ORAC SET visited = FALSE`)
		if err != nil {
			return nil, utils.ErrorHandler(err, " first run errored on db output")
		}
	}
	rows, err := s.db.Query(`
		SELECT c.company_id,
		       c.company_apply_url,
		       array_agg(j.job_id::text) AS job_ids
		FROM company_orac c
		JOIN jobs_orac j ON j.company_id = c.company_id
		JOIN job_lifecycle_orac l ON l.job_id = j.job_id
		WHERE l.job_state = TRUE
		  AND c.visited = FALSE
		GROUP BY c.company_id, c.company_apply_url, c.last_scanned_at
		ORDER BY c.last_scanned_at ASC NULLS FIRST
		LIMIT 1;
	`)
	if err != nil {
		return nil, utils.ErrorHandler(err, "seek orac company query failed")
	}
	defer rows.Close()

	var output []models.OracLifecycle

	for rows.Next() {
		var res models.OracLifecycle

		if err := rows.Scan(&res.CompanyId, &res.CompanyURL, pq.Array(&res.JobIDs)); err != nil {
			return nil, utils.ErrorHandler(err, "seek work company scan failed")
		}
		output = append(output, res)

	}
	if err := rows.Err(); err != nil {
		return nil, utils.ErrorHandler(err, "seek work company rows failed")
	}
	for _, greenLifecycle := range output {
		if _, err := s.db.Exec(
			`UPDATE company_orac SET visited = TRUE, last_scanned_at = now() WHERE company_id = $1`,
			greenLifecycle.CompanyId,
		); err != nil {
			return nil, utils.ErrorHandler(err, "update error on company_ash visited")
		}
	}

	return output, nil
}

func (s *PostgresStore) SeekOracLifecycleSender(firstrun bool, cloudprovider string) ([]models.OracLifecycle, error) {

	if firstrun == true {
		_, err := s.db.Exec(`
		UPDATE COMPANY_ORAC SET visited = FALSE`)
		if err != nil {
			return nil, utils.ErrorHandler(err, " first run errored on db output")
		}
	}
	rows, err := s.db.Query(`
		SELECT c.company_id,
		       c.company_apply_url
		FROM company_orac c
		WHERE c.visited = FALSE
		ORDER BY c.last_scanned_at ASC NULLS FIRST
		LIMIT 1;
	`)
	if err != nil {
		return nil, utils.ErrorHandler(err, "seek orac company query failed")
	}
	defer rows.Close()

	var output []models.OracLifecycle

	for rows.Next() {
		var res models.OracLifecycle

		if err := rows.Scan(&res.CompanyId, &res.CompanyURL); err != nil {
			return nil, utils.ErrorHandler(err, "seek work company scan failed")
		}
		output = append(output, res)

	}
	if err := rows.Err(); err != nil {
		return nil, utils.ErrorHandler(err, "seek work company rows failed")
	}
	for _, greenLifecycle := range output {
		if _, err := s.db.Exec(
			`UPDATE company_orac SET visited = TRUE, last_scanned_at = now() WHERE company_id = $1`,
			greenLifecycle.CompanyId,
		); err != nil {
			return nil, utils.ErrorHandler(err, "update error on company_ash visited")
		}
	}

	return output, nil
}

func (s *PostgresStore) SeekOracJdChecker(firstrun bool) ([]models.SeekOracJob, error) {

	if firstrun == true {
		_, err := s.db.Exec(`
		UPDATE JOB_LIFECYCLE_ORAC SET visited = FALSE WHERE job_state = FALSE`)
		if err != nil {
			return nil, utils.ErrorHandler(err, " first run errored on db output")
		}
	}
	//TODO fix compare againt open only and then aggreaget by company
	rows, err := s.db.Query(`SELECT JOBS_ORAC.job_id ,api_url from JOBS_ORAC JOIN job_lifecycle_orac l ON l.job_id = jobs_orac.job_id where l.job_state = TRUE and  l.visited = False and not exists (SELECT from JOB_DESCRIPTIONS_ORAC WHERE jobs_orac.job_id = job_descriptions_orac.job_id) limit 350;`)

	if err != nil {
		return nil, utils.ErrorHandler(err, "yep yep but no")
	}
	defer rows.Close()

	var results []models.SeekOracJob

	for rows.Next() {

		var res models.SeekOracJob

		rows.Scan(&res.Job_id, &res.APIEndpoint)

		results = append(results, res)
	}
	if err := rows.Err(); err != nil {
		return nil, utils.ErrorHandler(err, "seek work company rows failed")
	}
	for _, greenLifecycle := range results {
		if _, err := s.db.Exec(
			`UPDATE JOB_LIFECYCLE_ORAC SET visited = TRUE WHERE job_id = $1`,
			greenLifecycle.Job_id,
		); err != nil {
			return nil, utils.ErrorHandler(err, "update error on company_ash visited")
		}
	}

	return results, nil
}

// SELECT count(*) FROM JOB_metadata, JOB_LIFECYCLE where JOB_METADATA.job_id = JOB_LIFECYCLE.job_id and company_apply_url LIKE '%ashby%' and JOB_LIFECYCLE.job_state LIKE 'LISTED';

// SELECT count(*) FROM JOB_metadata, JOB_LIFECYCLE where JOB_METADATA.job_id = JOB_LIFECYCLE.job_id and company_apply_url LIKE '%greenhouse%' and JOB_LIFECYCLE.job_state LIKE 'LISTED';
func (s *PostgresStore) SendSmartQuery(first_run bool, number_accounts int, companyname string) ([]models.JOB_SEARCH_TERM_SMART, error) {

	if companyname != "" {
		return s.SendSmartCompanyQuery(first_run, number_accounts, companyname)
	}
	//rows, err := s.db.Query(`SELECT JOBS.job_id , company_apply_url from JOBS  JOIN JOB_METADATA on JOBS.job_id = JOB_METADATA.job_id JOIN JOB_LIFECYCLE on JOBS.job_id = JOB_LIFECYCLE.job_id WHERE JOB_LIFECYCLE.job_state LIKE 'LISTED' and company_apply_url LIKE '%workday%' limit 10;`)
	if first_run == true {

		rows, err := s.db.Query(`SELECT job_id_link, job_url FROM SMART_LINK
		 WHERE visited = FALSE AND mid_run = FALSE LIMIT 1`)

		if err != nil {
			return nil, utils.ErrorHandler(err, "yep yep but no")
		}
		defer rows.Close()

		var results []models.JOB_SEARCH_TERM_SMART

		for rows.Next() {
			var jobID int
			var res models.JOB_SEARCH_TERM_SMART

			rows.Scan(&jobID, &res.Workflow_id)

			if _, err := s.db.Exec(
				`UPDATE SMART_LINK SET mid_run = TRUE WHERE job_id_link = $1`, jobID); err != nil {
				return nil, utils.ErrorHandler(err, "Update error on first run in GetSearchTerms function")
			}
			res.Job_id = strconv.Itoa(jobID)
			results = append(results, res)
		}
		rows.Close()
		return results, nil
	} else {
		if number_accounts != -1 { // backoff file will send -1 since they already updated table

			if _, err := s.db.Exec(
				`UPDATE SMART_LINK SET visited = TRUE, mid_run = FALSE WHERE job_id_link = $1`, number_accounts); err != nil {
				return nil, utils.ErrorHandler(err, "Update error on auto in GetSearchTerms function")
			}
		}

		query := "SELECT job_id_link , job_url FROM SMART_LINK where visited  = FALSE and mid_run = FALSE LIMIT 1;"

		row := s.db.QueryRow(query)

		var results []models.JOB_SEARCH_TERM_SMART

		var res models.JOB_SEARCH_TERM_SMART

		var jobId int
		err := row.Scan(&jobId, &res.Workflow_id)
		if err == sql.ErrNoRows {
			//at n last runs will be True for mid_run but have min count not equal to max which will return no rows
			fmt.Println("job done , waiting for remaining jobs to complete ")
			return nil, nil
		} else if err != nil {
			fmt.Println("something unexpected happened ")
			return nil, err
		} else {

			if _, err := s.db.Exec(
				`UPDATE SMART_LINK SET mid_run = TRUE WHERE job_id_link = $1`, jobId); err != nil {
				return nil, utils.ErrorHandler(err, "Update error claiming next job in GetSearchTerms function")
			}

		}
		res.Job_id = strconv.Itoa(jobId)
		results = append(results, res)

		return results, nil

	}
}

func (s *PostgresStore) SendSmartCompanyQuery(first_run bool, number_accounts int, companyname string) ([]models.JOB_SEARCH_TERM_SMART, error) {

	if first_run == true {

		rows, err := s.db.Query(`select company , api_url from SMART_COMPANIES_ATHENA WHERE visited = FALSE AND mid_run = FALSE LIMIT 1;`)

		if err != nil {
			return nil, utils.ErrorHandler(err, "yep yep but no")
		}
		defer rows.Close()

		var results []models.JOB_SEARCH_TERM_SMART

		for rows.Next() {

			var res models.JOB_SEARCH_TERM_SMART

			rows.Scan(&res.CompanyName, &res.Workflow_id)

			if _, err := s.db.Exec(
				`UPDATE SMART_COMPANIES_ATHENA SET mid_run = TRUE WHERE company = $1`, res.CompanyName); err != nil {
				return nil, utils.ErrorHandler(err, "Update error on first run in GetSearchTerms function")
			}

			results = append(results, res)
		}
		rows.Close()
		return results, nil
	} else {
		if number_accounts != -1 { // backoff file will send -1 since they already updated table

			if _, err := s.db.Exec(
				`UPDATE SMART_COMPANIES_ATHENA SET visited = TRUE, mid_run = FALSE WHERE company = $1`, companyname); err != nil {
				return nil, utils.ErrorHandler(err, "Update error on auto in GetSearchTerms function")
			}
		}

		query := "select company , api_url from SMART_COMPANIES_ATHENA WHERE visited = FALSE AND mid_run = FALSE LIMIT 1;"

		row := s.db.QueryRow(query)

		var results []models.JOB_SEARCH_TERM_SMART

		var res models.JOB_SEARCH_TERM_SMART

		err := row.Scan(&res.CompanyName, &res.Workflow_id)
		if err == sql.ErrNoRows {
			//at n last runs will be True for mid_run but have min count not equal to max which will return no rows
			fmt.Println("job done , waiting for remaining jobs to complete ")
			return nil, nil
		} else if err != nil {
			fmt.Println("something unexpected happened ")
			return nil, err
		} else {

			if _, err := s.db.Exec(
				`UPDATE SMART_COMPANIES_ATHENA SET mid_run = TRUE WHERE company = $1`, res.CompanyName); err != nil {
				return nil, utils.ErrorHandler(err, "Update error claiming next job in GetSearchTerms function")
			}

		}

		results = append(results, res)

		return results, nil

	}
}
func (s *PostgresStore) SeekSmartJdChecker(firstrun bool) ([]models.SeekSmartJob, error) {

	if firstrun == true {
		_, err := s.db.Exec(`
		UPDATE JOB_LIFECYCLE_SMART SET visited = FALSE WHERE job_state = FALSE`)
		if err != nil {
			return nil, utils.ErrorHandler(err, " first run errored on db output")
		}
	}
	//TODO fix compare againt open only and then aggreaget by company
	rows, err := s.db.Query(`SELECT JOBS_SMART.job_id ,api_endpoint from JOBS_SMART JOIN job_lifecycle_smart l ON l.job_id = jobs_smart.job_id where l.job_state = TRUE and  l.visited = False and not exists (SELECT from JOB_DESCRIPTIONS_SMART WHERE jobs_smart.job_id = job_descriptions_smart.job_id) limit 350;`)

	if err != nil {
		return nil, utils.ErrorHandler(err, "yep yep but no")
	}
	defer rows.Close()

	var results []models.SeekSmartJob

	for rows.Next() {

		var res models.SeekSmartJob

		rows.Scan(&res.Job_id, &res.APIEndpoint)

		results = append(results, res)
	}
	if err := rows.Err(); err != nil {
		return nil, utils.ErrorHandler(err, "seek work company rows failed")
	}
	for _, greenLifecycle := range results {
		if _, err := s.db.Exec(
			`UPDATE JOB_LIFECYCLE_SMART SET visited = TRUE WHERE job_id = $1`,
			greenLifecycle.Job_id,
		); err != nil {
			return nil, utils.ErrorHandler(err, "update error on company_ash visited")
		}
	}

	return results, nil
}

func (s *PostgresStore) SeekSmartLifecycle(firstrun bool) ([]models.SmartLifecycle, error) {

	if firstrun == true {
		_, err := s.db.Exec(`
		UPDATE COMPANY_SMART SET visited = FALSE`)
		if err != nil {
			return nil, utils.ErrorHandler(err, " first run errored on db output")
		}
	}
	rows, err := s.db.Query(`
		SELECT c.company_id,
		       c.company_apply_url,
		       array_agg(j.job_id::text) AS job_ids
		FROM company_smart c
		JOIN jobs_smart j ON j.company_id = c.company_id
		JOIN job_lifecycle_smart l ON l.job_id = j.job_id
		WHERE l.job_state = TRUE
		  AND c.visited = FALSE
		GROUP BY c.company_id, c.company_apply_url, c.last_scanned_at
		ORDER BY c.last_scanned_at ASC NULLS FIRST
		LIMIT 1;
	`)
	if err != nil {
		return nil, utils.ErrorHandler(err, "seek smart company query failed")
	}
	defer rows.Close()

	var output []models.SmartLifecycle

	for rows.Next() {
		var res models.SmartLifecycle

		if err := rows.Scan(&res.CompanyId, &res.CompanyURL, pq.Array(&res.JobIDs)); err != nil {
			return nil, utils.ErrorHandler(err, "seek work company scan failed")
		}
		output = append(output, res)

	}
	if err := rows.Err(); err != nil {
		return nil, utils.ErrorHandler(err, "seek work company rows failed")
	}
	for _, greenLifecycle := range output {
		if _, err := s.db.Exec(
			`UPDATE company_smart SET visited = TRUE, last_scanned_at = now() WHERE company_id = $1`,
			greenLifecycle.CompanyId,
		); err != nil {
			return nil, utils.ErrorHandler(err, "update error on company_ash visited")
		}
	}

	return output, nil
}

func (s *PostgresStore) SendBambiweek(first_run bool, number_accounts int, companyname string) ([]models.JOB_SEARCH_TERM_BAMBIWEEK, error) {

	//rows, err := s.db.Query(`SELECT JOBS.job_id , company_apply_url from JOBS  JOIN JOB_METADATA on JOBS.job_id = JOB_METADATA.job_id JOIN JOB_LIFECYCLE on JOBS.job_id = JOB_LIFECYCLE.job_id WHERE JOB_LIFECYCLE.job_state LIKE 'LISTED' and company_apply_url LIKE '%workday%' limit 10;`)
	if companyname != "" {
		return s.SendBambiCompanyQuery(first_run, number_accounts, companyname)
	}
	if first_run == true {
		rows, err := s.db.Query(`SELECT job_id_link, job_url FROM BAMBI_LINK
		 WHERE visited = FALSE AND mid_run = FALSE LIMIT 1`)

		if err != nil {
			return nil, utils.ErrorHandler(err, "yep yep but no")
		}
		defer rows.Close()

		var results []models.JOB_SEARCH_TERM_BAMBIWEEK

		for rows.Next() {
			var jobID int
			var res models.JOB_SEARCH_TERM_BAMBIWEEK

			rows.Scan(&jobID, &res.Workflow_id)

			if _, err := s.db.Exec(
				`UPDATE BAMBI_LINK SET mid_run = TRUE WHERE job_id_link = $1`, jobID); err != nil {
				return nil, utils.ErrorHandler(err, "Update error on first run in GetSearchTerms function")
			}
			res.Job_id = strconv.Itoa(jobID)
			results = append(results, res)
		}
		rows.Close()
		return results, nil
	} else {
		if number_accounts != -1 { // backoff file will send -1 since they already updated table

			if _, err := s.db.Exec(
				`UPDATE BAMBI_LINK SET visited = TRUE, mid_run = FALSE WHERE job_id_link = $1`, number_accounts); err != nil {
				return nil, utils.ErrorHandler(err, "Update error on auto in GetSearchTerms function")
			}
		}

		query := "SELECT job_id_link , job_url FROM BAMBI_LINK where visited  = FALSE and mid_run = FALSE LIMIT 1;"

		row := s.db.QueryRow(query)

		var results []models.JOB_SEARCH_TERM_BAMBIWEEK

		var res models.JOB_SEARCH_TERM_BAMBIWEEK

		var jobId int
		err := row.Scan(&jobId, &res.Workflow_id)
		if err == sql.ErrNoRows {
			//at n last runs will be True for mid_run but have min count not equal to max which will return no rows
			fmt.Println("job done , waiting for remaining jobs to complete ")
			return nil, nil
		} else if err != nil {
			fmt.Println("something unexpected happened ")
			return nil, err
		} else {

			if _, err := s.db.Exec(
				`UPDATE BAMBI_LINK SET mid_run = TRUE WHERE job_id_link = $1`, jobId); err != nil {
				return nil, utils.ErrorHandler(err, "Update error claiming next job in GetSearchTerms function")
			}

		}
		res.Job_id = strconv.Itoa(jobId)
		results = append(results, res)

		return results, nil
	}
}

func (s *PostgresStore) SendBambiCompanyQuery(first_run bool, number_accounts int, companyname string) ([]models.JOB_SEARCH_TERM_BAMBIWEEK, error) {

	if first_run == true {

		rows, err := s.db.Query(`select company , careers_url from BAMBI_COMPANIES_ATHENA WHERE visited = FALSE AND mid_run = FALSE LIMIT 1;`)

		if err != nil {
			return nil, utils.ErrorHandler(err, "yep yep but no")
		}
		defer rows.Close()

		var results []models.JOB_SEARCH_TERM_BAMBIWEEK

		for rows.Next() {

			var res models.JOB_SEARCH_TERM_BAMBIWEEK

			rows.Scan(&res.CompanyName, &res.Workflow_id)

			if _, err := s.db.Exec(
				`UPDATE BAMBI_COMPANIES_ATHENA SET mid_run = TRUE WHERE company = $1`, res.CompanyName); err != nil {
				return nil, utils.ErrorHandler(err, "Update error on first run in GetSearchTerms function")
			}

			results = append(results, res)
		}
		rows.Close()
		return results, nil
	} else {
		if number_accounts != -1 { // backoff file will send -1 since they already updated table

			if _, err := s.db.Exec(
				`UPDATE BAMBI_COMPANIES_ATHENA SET visited = TRUE, mid_run = FALSE WHERE company = $1`, companyname); err != nil {
				return nil, utils.ErrorHandler(err, "Update error on auto in GetSearchTerms function")
			}
		}

		query := "select company , careers_url from BAMBI_COMPANIES_ATHENA WHERE visited = FALSE AND mid_run = FALSE LIMIT 1;"

		row := s.db.QueryRow(query)

		var results []models.JOB_SEARCH_TERM_BAMBIWEEK

		var res models.JOB_SEARCH_TERM_BAMBIWEEK

		err := row.Scan(&res.CompanyName, &res.Workflow_id)
		if err == sql.ErrNoRows {
			//at n last runs will be True for mid_run but have min count not equal to max which will return no rows
			fmt.Println("job done , waiting for remaining jobs to complete ")
			return nil, nil
		} else if err != nil {
			fmt.Println("something unexpected happened ")
			return nil, err
		} else {

			if _, err := s.db.Exec(
				`UPDATE BAMBI_COMPANIES_ATHENA SET mid_run = TRUE WHERE company = $1`, res.CompanyName); err != nil {
				return nil, utils.ErrorHandler(err, "Update error claiming next job in GetSearchTerms function")
			}

		}

		results = append(results, res)

		return results, nil

	}
}

func (s *PostgresStore) SeekBambiJdChecker(firstrun bool) ([]models.SeekBambiJob, error) {

	if firstrun == true {
		_, err := s.db.Exec(`
		UPDATE JOB_LIFECYCLE_BAMBI SET visited = FALSE WHERE job_state = FALSE`)
		if err != nil {
			return nil, utils.ErrorHandler(err, " first run errored on db output")
		}
	}
	//TODO fix compare againt open only and then aggreaget by company
	rows, err := s.db.Query(`SELECT JOBS_BAMBI.job_id, JOBS_BAMBI.company_id::text, jobs_bambi.company_name, jobs_bambi.api_endpoint, COALESCE(jobs_bambi.isremote, '') from JOBS_BAMBI JOIN job_lifecycle_bambi l ON l.job_id = jobs_bambi.job_id where l.job_state = TRUE and l.visited = False and not exists (SELECT from JOB_DESCRIPTIONS_BAMBI WHERE jobs_bambi.job_id = job_descriptions_bambi.job_id) limit 350;`)
	if err != nil {
		return nil, utils.ErrorHandler(err, "yep yep but no")
	}
	defer rows.Close()

	var results []models.SeekBambiJob

	for rows.Next() {

		var res models.SeekBambiJob

		rows.Scan(&res.JobID, &res.APIEndpoint)

		results = append(results, res)
	}
	if err := rows.Err(); err != nil {
		return nil, utils.ErrorHandler(err, "seek work company rows failed")
	}
	for _, greenLifecycle := range results {
		if _, err := s.db.Exec(
			`UPDATE JOB_LIFECYCLE_BAMBI SET visited = TRUE WHERE job_id = $1`,
			greenLifecycle.JobID,
		); err != nil {
			return nil, utils.ErrorHandler(err, "update error on company_ash visited")
		}
	}

	return results, nil
}

func (s *PostgresStore) SeekBambiLifecycle(firstrun bool) ([]models.BambiLifecycle, error) {

	if firstrun == true {
		_, err := s.db.Exec(`
		UPDATE COMPANY_BAMBI SET visited = FALSE`)
		if err != nil {
			return nil, utils.ErrorHandler(err, " first run errored on db output")
		}
	}
	rows, err := s.db.Query(`
		SELECT c.company_id,
		       c.job_board_public_url,
		       array_agg(j.job_id::text) AS job_ids
		FROM company_bambi c
		JOIN jobs_bambi j ON j.company_id = c.company_id
		JOIN job_lifecycle_bambi l ON l.job_id = j.job_id
		WHERE l.job_state = TRUE
		  AND c.visited = FALSE
		GROUP BY c.company_id, c.job_board_public_url, c.last_scanned_at
		ORDER BY c.last_scanned_at ASC NULLS FIRST
		LIMIT 1;
	`)
	if err != nil {
		return nil, utils.ErrorHandler(err, "seek bambi company query failed")
	}
	defer rows.Close()

	var output []models.BambiLifecycle

	for rows.Next() {
		var res models.BambiLifecycle

		if err := rows.Scan(&res.CompanyId, &res.CompanyURL, pq.Array(&res.JobIDs)); err != nil {
			return nil, utils.ErrorHandler(err, "seek bambi company scan failed")
		}
		output = append(output, res)

	}
	if err := rows.Err(); err != nil {
		return nil, utils.ErrorHandler(err, "seek bambi company rows failed")
	}
	for _, greenLifecycle := range output {
		if _, err := s.db.Exec(
			`UPDATE company_bambi SET visited = TRUE, last_scanned_at = now() WHERE company_id = $1`,
			greenLifecycle.CompanyId,
		); err != nil {
			return nil, utils.ErrorHandler(err, "update error on company_ash visited")
		}
	}

	return output, nil
}

func (s *PostgresStore) SendWorkaworkaweek(first_run bool, number_accounts int, companyname string) ([]models.JOB_SEARCH_TERM_WORKABWEEK, error) {

	//rows, err := s.db.Query(`SELECT JOBS.job_id , company_apply_url from JOBS  JOIN JOB_METADATA on JOBS.job_id = JOB_METADATA.job_id JOIN JOB_LIFECYCLE on JOBS.job_id = JOB_LIFECYCLE.job_id WHERE JOB_LIFECYCLE.job_state LIKE 'LISTED' and company_apply_url LIKE '%workday%' limit 10;`)
	if companyname != "" {
		return s.SendWorkabCompanyQuery(first_run, number_accounts, companyname)
	}

	if first_run == true {
		rows, err := s.db.Query(`SELECT job_id_link, job_url FROM WORKAB_LINK
		 WHERE visited = FALSE AND mid_run = FALSE LIMIT 1`)

		if err != nil {
			return nil, utils.ErrorHandler(err, "yep yep but no")
		}
		defer rows.Close()

		var results []models.JOB_SEARCH_TERM_WORKABWEEK

		for rows.Next() {
			var jobID int
			var res models.JOB_SEARCH_TERM_WORKABWEEK

			rows.Scan(&jobID, &res.Workflow_id)

			if _, err := s.db.Exec(
				`UPDATE WORKAB_LINK SET mid_run = TRUE WHERE job_id_link = $1`, jobID); err != nil {
				return nil, utils.ErrorHandler(err, "Update error on first run in GetSearchTerms function")
			}
			res.Job_id = strconv.Itoa(jobID)
			results = append(results, res)
		}
		rows.Close()
		return results, nil
	} else {
		if number_accounts != -1 { // backoff file will send -1 since they already updated table

			if _, err := s.db.Exec(
				`UPDATE WORKAB_LINK SET visited = TRUE, mid_run = FALSE WHERE job_id_link = $1`, number_accounts); err != nil {
				return nil, utils.ErrorHandler(err, "Update error on auto in GetSearchTerms function")
			}
		}

		query := "SELECT job_id_link , job_url FROM WORKAB_LINK where visited  = FALSE and mid_run = FALSE LIMIT 1;"

		row := s.db.QueryRow(query)

		var results []models.JOB_SEARCH_TERM_WORKABWEEK

		var res models.JOB_SEARCH_TERM_WORKABWEEK

		var jobId int
		err := row.Scan(&jobId, &res.Workflow_id)
		if err == sql.ErrNoRows {
			//at n last runs will be True for mid_run but have min count not equal to max which will return no rows
			fmt.Println("job done , waiting for remaining jobs to complete ")
			return nil, nil
		} else if err != nil {
			fmt.Println("something unexpected happened ")
			return nil, err
		} else {

			if _, err := s.db.Exec(
				`UPDATE WORKAB_LINK SET mid_run = TRUE WHERE job_id_link = $1`, jobId); err != nil {
				return nil, utils.ErrorHandler(err, "Update error claiming next job in GetSearchTerms function")
			}

		}
		res.Job_id = strconv.Itoa(jobId)
		results = append(results, res)

		return results, nil
	}
}

func (s *PostgresStore) SendWorkabCompanyQuery(first_run bool, number_accounts int, companyname string) ([]models.JOB_SEARCH_TERM_WORKABWEEK, error) {

	if first_run == true {

		rows, err := s.db.Query(`select company , careers_url from WORKAB_COMPANIES_ATHENA WHERE visited = FALSE AND mid_run = FALSE LIMIT 1;`)

		if err != nil {
			return nil, utils.ErrorHandler(err, "yep yep but no")
		}
		defer rows.Close()

		var results []models.JOB_SEARCH_TERM_WORKABWEEK

		for rows.Next() {

			var res models.JOB_SEARCH_TERM_WORKABWEEK

			rows.Scan(&res.CompanyName, &res.Workflow_id)

			if _, err := s.db.Exec(
				`UPDATE WORKAB_COMPANIES_ATHENA SET mid_run = TRUE WHERE company = $1`, res.CompanyName); err != nil {
				return nil, utils.ErrorHandler(err, "Update error on first run in GetSearchTerms function")
			}

			results = append(results, res)
		}
		rows.Close()
		return results, nil
	} else {
		if number_accounts != -1 { // backoff file will send -1 since they already updated table

			if _, err := s.db.Exec(
				`UPDATE WORKAB_COMPANIES_ATHENA SET visited = TRUE, mid_run = FALSE WHERE company = $1`, companyname); err != nil {
				return nil, utils.ErrorHandler(err, "Update error on auto in GetSearchTerms function")
			}
		}

		query := "select company , careers_url from WORKAB_COMPANIES_ATHENA WHERE visited = FALSE AND mid_run = FALSE LIMIT 1;"

		row := s.db.QueryRow(query)

		var results []models.JOB_SEARCH_TERM_WORKABWEEK

		var res models.JOB_SEARCH_TERM_WORKABWEEK

		err := row.Scan(&res.CompanyName, &res.Workflow_id)
		if err == sql.ErrNoRows {
			//at n last runs will be True for mid_run but have min count not equal to max which will return no rows
			fmt.Println("job done , waiting for remaining jobs to complete ")
			return nil, nil
		} else if err != nil {
			fmt.Println("something unexpected happened ")
			return nil, err
		} else {

			if _, err := s.db.Exec(
				`UPDATE WORKAB_COMPANIES_ATHENA SET mid_run = TRUE WHERE company = $1`, res.CompanyName); err != nil {
				return nil, utils.ErrorHandler(err, "Update error claiming next job in GetSearchTerms function")
			}

		}

		results = append(results, res)

		return results, nil

	}
}

func (s *PostgresStore) SeekWorkaworkaJdChecker(firstrun bool) ([]models.SeekWorkabJob, error) {

	if firstrun == true {
		_, err := s.db.Exec(`
		UPDATE JOB_LIFECYCLE_WORKAB SET visited = FALSE WHERE job_state = FALSE`)
		if err != nil {
			return nil, utils.ErrorHandler(err, " first run errored on db output")
		}
	}
	//TODO fix compare againt open only and then aggreaget by company
	rows, err := s.db.Query(`SELECT jobs_workab.job_id, jobs_workab.company_id, jobs_workab.company_name, jobs_workab.job_url, jobs_workab.api_endpoint from JOBS_WORKAB JOIN job_lifecycle_workab l ON l.job_id = jobs_workab.job_id where l.job_state = TRUE and l.visited = False and not exists (SELECT from JOB_DESCRIPTIONS_WORKAB WHERE jobs_workab.job_id = job_descriptions_workab.job_id) limit 350;`)
	if err != nil {
		return nil, utils.ErrorHandler(err, "yep yep but no")
	}

	defer rows.Close()

	var results []models.SeekWorkabJob

	for rows.Next() {

		var res models.SeekWorkabJob

		rows.Scan(&res.JobID, &res.APIEndpoint)

		results = append(results, res)
	}
	if err := rows.Err(); err != nil {
		return nil, utils.ErrorHandler(err, "seek work company rows failed")
	}
	for _, greenLifecycle := range results {
		if _, err := s.db.Exec(
			`UPDATE JOB_LIFECYCLE_WORKAB SET visited = TRUE WHERE job_id = $1`,
			greenLifecycle.JobID,
		); err != nil {
			return nil, utils.ErrorHandler(err, "update error on company_workab visited")
		}
	}

	return results, nil
}

func (s *PostgresStore) SeekWorkaworkaLifecycle(firstrun bool) ([]models.WorkaworkaLifecycle, error) {

	if firstrun == true {
		_, err := s.db.Exec(`
		UPDATE COMPANY_WORKAB SET visited = FALSE`)
		if err != nil {
			return nil, utils.ErrorHandler(err, " first run errored on db output")
		}
	}
	rows, err := s.db.Query(`
		SELECT c.company_id,
		       c.job_board_public_url,
		       array_agg(j.job_id::text) AS job_ids
		FROM company_workab c
		JOIN jobs_workab j ON j.company_id = c.company_id
		JOIN job_lifecycle_workab l ON l.job_id = j.job_id
		WHERE l.job_state = TRUE
		  AND c.visited = FALSE
		GROUP BY c.company_id, c.job_board_public_url, c.last_scanned_at
		ORDER BY c.last_scanned_at ASC NULLS FIRST
		LIMIT 1;
	`)
	if err != nil {
		return nil, utils.ErrorHandler(err, "seek bambi company query failed")
	}
	defer rows.Close()

	var output []models.WorkaworkaLifecycle

	for rows.Next() {
		var res models.WorkaworkaLifecycle

		if err := rows.Scan(&res.CompanyId, &res.CompanyURL, pq.Array(&res.JobIDs)); err != nil {
			return nil, utils.ErrorHandler(err, "seek bambi company scan failed")
		}
		output = append(output, res)

	}
	if err := rows.Err(); err != nil {
		return nil, utils.ErrorHandler(err, "seek bambi company rows failed")
	}
	for _, greenLifecycle := range output {
		if _, err := s.db.Exec(
			`UPDATE company_workab SET visited = TRUE, last_scanned_at = now() WHERE company_id = $1`,
			greenLifecycle.CompanyId,
		); err != nil {
			return nil, utils.ErrorHandler(err, "update error on company_ash visited")
		}
	}

	return output, nil
}

func (s *PostgresStore) QueryToJson(query string, args ...interface{}) ([]map[string]interface{}, []ColumnMeta, error) {

	db, err := ConnectDb(1)

	if err != nil {
		return nil, nil, utils.ErrorHandler(err, "db conn error")
	}

	defer db.Close()

	var currentUser string
	db.QueryRow("SELECT current_user").Scan(&currentUser)
	fmt.Println("CURRENT USER:", currentUser)

	var currentDb string
	db.QueryRow("SELECT current_database()").Scan(&currentDb)
	fmt.Println("CURRENT DB:", currentDb)

	fmt.Println("QUERY:", query)
	rows, err := db.Query(query, args...)
	if err != nil {
		fmt.Println("QUERY ERROR:", err)
		return nil, nil, err
	}

	defer rows.Close()

	//todo dep injection as param and rows.close instead of db.close
	cols, err := rows.Columns()
	if err != nil {
		return nil, nil, err
	}
	colTypes, err := rows.ColumnTypes()
	if err != nil {
		return nil, nil, err
	}

	scanTypes := make([]reflect.Type, len(colTypes))
	colMeta := make([]ColumnMeta, len(colTypes))

	for i, ct := range colTypes {
		scanTypes[i] = ct.ScanType()
		colMeta[i] = ColumnMeta{
			Name: ct.Name(),
			Type: ct.DatabaseTypeName(),
		}
	}

	var results []map[string]interface{}

	for rows.Next() {

		scanTargets := make([]interface{}, len(cols))

		for i, t := range scanTypes {
			scanTargets[i] = reflect.New(t).Interface()
		}

		if err := rows.Scan(scanTargets...); err != nil {
			return nil, nil, err
		}

		row := make(map[string]interface{})

		for i, col := range cols {
			row[col] = reflect.ValueOf(scanTargets[i]).Elem().Interface()
		}
		results = append(results, row)
	}
	return results, colMeta, rows.Err()
}

func (s *PostgresStore) SendRipQuery(first_run bool, number_accounts int, companyname string) ([]models.JOB_SEARCH_TERM_RIP, error) {

	if companyname != "" {
		return s.SendRipCompanyQuery(first_run, number_accounts, companyname)
	}
	//rows, err := s.db.Query(`SELECT JOBS.job_id , company_apply_url from JOBS  JOIN JOB_METADATA on JOBS.job_id = JOB_METADATA.job_id JOIN JOB_LIFECYCLE on JOBS.job_id = JOB_LIFECYCLE.job_id WHERE JOB_LIFECYCLE.job_state LIKE 'LISTED' and company_apply_url LIKE '%workday%' limit 10;`)
	if first_run == true {
		rows, err := s.db.Query(`SELECT job_id_link, job_url FROM RIP_LINK
		 WHERE visited = FALSE AND mid_run = FALSE LIMIT 1`)

		if err != nil {
			return nil, utils.ErrorHandler(err, "yep yep but no")
		}
		defer rows.Close()

		var results []models.JOB_SEARCH_TERM_RIP

		for rows.Next() {
			var jobID int
			var res models.JOB_SEARCH_TERM_RIP

			rows.Scan(&jobID, &res.Workflow_id)

			if _, err := s.db.Exec(
				`UPDATE RIP_LINK SET mid_run = TRUE WHERE job_id_link = $1`, jobID); err != nil {
				return nil, utils.ErrorHandler(err, "Update error on first run in GetSearchTerms function")
			}
			res.Job_id = strconv.Itoa(jobID)
			results = append(results, res)
		}
		rows.Close()
		return results, nil
	} else {
		if number_accounts != -1 { // backoff file will send -1 since they already updated table

			if _, err := s.db.Exec(
				`UPDATE RIP_LINK SET visited = TRUE, mid_run = FALSE WHERE job_id_link = $1`, number_accounts); err != nil {
				return nil, utils.ErrorHandler(err, "Update error on auto in GetSearchTerms function")
			}
		}

		query := "SELECT job_id_link , job_url FROM RIP_LINK where visited  = FALSE and mid_run = FALSE LIMIT 1;"

		row := s.db.QueryRow(query)

		var results []models.JOB_SEARCH_TERM_RIP

		var res models.JOB_SEARCH_TERM_RIP

		var jobId int
		err := row.Scan(&jobId, &res.Workflow_id)
		if err == sql.ErrNoRows {
			//at n last runs will be True for mid_run but have min count not equal to max which will return no rows
			fmt.Println("job done , waiting for remaining jobs to complete ")
			return nil, nil
		} else if err != nil {
			fmt.Println("something unexpected happened ")
			return nil, err
		} else {

			if _, err := s.db.Exec(
				`UPDATE RIP_LINK SET mid_run = TRUE WHERE job_id_link = $1`, jobId); err != nil {
				return nil, utils.ErrorHandler(err, "Update error claiming next job in GetSearchTerms function")
			}

		}
		res.Job_id = strconv.Itoa(jobId)
		results = append(results, res)

		return results, nil
	}
}

func (s *PostgresStore) SendRipCompanyQuery(first_run bool, number_accounts int, companyname string) ([]models.JOB_SEARCH_TERM_RIP, error) {

	if first_run == true {

		rows, err := s.db.Query(`select company , careers_url from RIP_COMPANIES_ATHENA WHERE visited = FALSE AND mid_run = FALSE LIMIT 1;`)

		if err != nil {
			return nil, utils.ErrorHandler(err, "yep yep but no")
		}
		defer rows.Close()

		var results []models.JOB_SEARCH_TERM_RIP

		for rows.Next() {

			var res models.JOB_SEARCH_TERM_RIP

			rows.Scan(&res.CompanyName, &res.Workflow_id)

			if _, err := s.db.Exec(
				`UPDATE RIP_COMPANIES_ATHENA SET mid_run = TRUE WHERE company = $1`, res.CompanyName); err != nil {
				return nil, utils.ErrorHandler(err, "Update error on first run in GetSearchTerms function")
			}

			results = append(results, res)
		}
		rows.Close()
		return results, nil
	} else {
		if number_accounts != -1 { // backoff file will send -1 since they already updated table

			if _, err := s.db.Exec(
				`UPDATE RIP_COMPANIES_ATHENA SET visited = TRUE, mid_run = FALSE WHERE company = $1`, companyname); err != nil {
				return nil, utils.ErrorHandler(err, "Update error on auto in GetSearchTerms function")
			}
		}

		query := "select company , careers_url from RIP_COMPANIES_ATHENA WHERE visited = FALSE AND mid_run = FALSE LIMIT 1;"

		row := s.db.QueryRow(query)

		var results []models.JOB_SEARCH_TERM_RIP

		var res models.JOB_SEARCH_TERM_RIP

		err := row.Scan(&res.CompanyName, &res.Workflow_id)
		if err == sql.ErrNoRows {
			//at n last runs will be True for mid_run but have min count not equal to max which will return no rows
			fmt.Println("job done , waiting for remaining jobs to complete ")
			return nil, nil
		} else if err != nil {
			fmt.Println("something unexpected happened ")
			return nil, err
		} else {

			if _, err := s.db.Exec(
				`UPDATE RIP_COMPANIES_ATHENA SET mid_run = TRUE WHERE company = $1`, res.CompanyName); err != nil {
				return nil, utils.ErrorHandler(err, "Update error claiming next job in GetSearchTerms function")
			}

		}

		results = append(results, res)

		return results, nil

	}
}

func (s *PostgresStore) SendRecruitQuery(first_run bool, number_accounts int, companyname string) ([]models.JOB_SEARCH_TERM_RECRUIT, error) {

	if companyname != "" {
		return s.SendRecruitCompanyQuery(first_run, number_accounts, companyname)
	}
	//rows, err := s.db.Query(`SELECT JOBS.job_id , company_apply_url from JOBS  JOIN JOB_METADATA on JOBS.job_id = JOB_METADATA.job_id JOIN JOB_LIFECYCLE on JOBS.job_id = JOB_LIFECYCLE.job_id WHERE JOB_LIFECYCLE.job_state LIKE 'LISTED' and company_apply_url LIKE '%workday%' limit 10;`)
	if first_run == true {
		rows, err := s.db.Query(`SELECT job_id_link, job_url FROM RECRUIT_LINK
		 WHERE visited = FALSE AND mid_run = FALSE LIMIT 1`)

		if err != nil {
			return nil, utils.ErrorHandler(err, "yep yep but no")
		}
		defer rows.Close()

		var results []models.JOB_SEARCH_TERM_RECRUIT

		for rows.Next() {
			var jobID int
			var res models.JOB_SEARCH_TERM_RECRUIT

			rows.Scan(&jobID, &res.Workflow_id)

			if _, err := s.db.Exec(
				`UPDATE RECRUIT_LINK SET mid_run = TRUE WHERE job_id_link = $1`, jobID); err != nil {
				return nil, utils.ErrorHandler(err, "Update error on first run in GetSearchTerms function")
			}
			res.Job_id = strconv.Itoa(jobID)
			results = append(results, res)
		}
		rows.Close()
		return results, nil
	} else {
		if number_accounts != -1 { // backoff file will send -1 since they already updated table

			if _, err := s.db.Exec(
				`UPDATE RECRUIT_LINK SET visited = TRUE, mid_run = FALSE WHERE job_id_link = $1`, number_accounts); err != nil {
				return nil, utils.ErrorHandler(err, "Update error on auto in GetSearchTerms function")
			}
		}

		query := "SELECT job_id_link , job_url FROM RECRUIT_LINK where visited  = FALSE and mid_run = FALSE LIMIT 1;"

		row := s.db.QueryRow(query)

		var results []models.JOB_SEARCH_TERM_RECRUIT

		var res models.JOB_SEARCH_TERM_RECRUIT

		var jobId int
		err := row.Scan(&jobId, &res.Workflow_id)
		if err == sql.ErrNoRows {
			//at n last runs will be True for mid_run but have min count not equal to max which will return no rows
			fmt.Println("job done , waiting for remaining jobs to complete ")
			return nil, nil
		} else if err != nil {
			fmt.Println("something unexpected happened ")
			return nil, err
		} else {

			if _, err := s.db.Exec(
				`UPDATE RECRUIT_LINK SET mid_run = TRUE WHERE job_id_link = $1`, jobId); err != nil {
				return nil, utils.ErrorHandler(err, "Update error claiming next job in GetSearchTerms function")
			}

		}
		res.Job_id = strconv.Itoa(jobId)
		results = append(results, res)

		return results, nil
	}
}

func (s *PostgresStore) SendRecruitCompanyQuery(first_run bool, number_accounts int, companyname string) ([]models.JOB_SEARCH_TERM_RECRUIT, error) {

	if first_run == true {

		rows, err := s.db.Query(`select company , careers_url from RECRUIT_COMPANIES_ATHENA WHERE visited = FALSE AND mid_run = FALSE LIMIT 1;`)

		if err != nil {
			return nil, utils.ErrorHandler(err, "yep yep but no")
		}
		defer rows.Close()

		var results []models.JOB_SEARCH_TERM_RECRUIT

		for rows.Next() {

			var res models.JOB_SEARCH_TERM_RECRUIT

			rows.Scan(&res.CompanyName, &res.Workflow_id)

			if _, err := s.db.Exec(
				`UPDATE RECRUIT_COMPANIES_ATHENA SET mid_run = TRUE WHERE company = $1`, res.CompanyName); err != nil {
				return nil, utils.ErrorHandler(err, "Update error on first run in GetSearchTerms function")
			}

			results = append(results, res)
		}
		rows.Close()
		return results, nil
	} else {
		if number_accounts != -1 { // backoff file will send -1 since they already updated table

			if _, err := s.db.Exec(
				`UPDATE RECRUIT_COMPANIES_ATHENA SET visited = TRUE, mid_run = FALSE WHERE company = $1`, companyname); err != nil {
				return nil, utils.ErrorHandler(err, "Update error on auto in GetSearchTerms function")
			}
		}

		query := "select company , careers_url from RECRUIT_COMPANIES_ATHENA WHERE visited = FALSE AND mid_run = FALSE LIMIT 1;"

		row := s.db.QueryRow(query)

		var results []models.JOB_SEARCH_TERM_RECRUIT

		var res models.JOB_SEARCH_TERM_RECRUIT

		err := row.Scan(&res.CompanyName, &res.Workflow_id)
		if err == sql.ErrNoRows {
			//at n last runs will be True for mid_run but have min count not equal to max which will return no rows
			fmt.Println("job done , waiting for remaining jobs to complete ")
			return nil, nil
		} else if err != nil {
			fmt.Println("something unexpected happened ")
			return nil, err
		} else {

			if _, err := s.db.Exec(
				`UPDATE RECRUIT_COMPANIES_ATHENA SET mid_run = TRUE WHERE company = $1`, res.CompanyName); err != nil {
				return nil, utils.ErrorHandler(err, "Update error claiming next job in GetSearchTerms function")
			}
		}
		results = append(results, res)
		return results, nil
	}
}

func (s *PostgresStore) SendBrezQuery(first_run bool, number_accounts int, companyname string) ([]models.JOB_SEARCH_TERM_BREZ, error) {

	if companyname != "" {
		return s.SendBrezCompanyQuery(first_run, number_accounts, companyname)
	}
	//rows, err := s.db.Query(`SELECT JOBS.job_id , company_apply_url from JOBS  JOIN JOB_METADATA on JOBS.job_id = JOB_METADATA.job_id JOIN JOB_LIFECYCLE on JOBS.job_id = JOB_LIFECYCLE.job_id WHERE JOB_LIFECYCLE.job_state LIKE 'LISTED' and company_apply_url LIKE '%workday%' limit 10;`)
	if first_run == true {
		rows, err := s.db.Query(`SELECT job_id_link, job_url FROM BREZ_LINK
		 WHERE visited = FALSE AND mid_run = FALSE LIMIT 1`)

		if err != nil {
			return nil, utils.ErrorHandler(err, "yep yep but no")
		}
		defer rows.Close()

		var results []models.JOB_SEARCH_TERM_BREZ

		for rows.Next() {
			var jobID int
			var res models.JOB_SEARCH_TERM_BREZ

			rows.Scan(&jobID, &res.Workflow_id)

			if _, err := s.db.Exec(
				`UPDATE BREZ_LINK SET mid_run = TRUE WHERE job_id_link = $1`, jobID); err != nil {
				return nil, utils.ErrorHandler(err, "Update error on first run in GetSearchTerms function")
			}
			res.Job_id = strconv.Itoa(jobID)
			results = append(results, res)
		}
		rows.Close()
		return results, nil
	} else {
		if number_accounts != -1 { // backoff file will send -1 since they already updated table

			if _, err := s.db.Exec(
				`UPDATE BREZ_LINK SET visited = TRUE, mid_run = FALSE WHERE job_id_link = $1`, number_accounts); err != nil {
				return nil, utils.ErrorHandler(err, "Update error on auto in GetSearchTerms function")
			}
		}

		query := "SELECT job_id_link , job_url FROM BREZ_LINK where visited  = FALSE and mid_run = FALSE LIMIT 1;"

		row := s.db.QueryRow(query)

		var results []models.JOB_SEARCH_TERM_BREZ

		var res models.JOB_SEARCH_TERM_BREZ

		var jobId int
		err := row.Scan(&jobId, &res.Workflow_id)
		if err == sql.ErrNoRows {
			//at n last runs will be True for mid_run but have min count not equal to max which will return no rows
			fmt.Println("job done , waiting for remaining jobs to complete ")
			return nil, nil
		} else if err != nil {
			fmt.Println("something unexpected happened ")
			return nil, err
		} else {

			if _, err := s.db.Exec(
				`UPDATE BREZ_LINK SET mid_run = TRUE WHERE job_id_link = $1`, jobId); err != nil {
				return nil, utils.ErrorHandler(err, "Update error claiming next job in GetSearchTerms function")
			}

		}
		res.Job_id = strconv.Itoa(jobId)
		results = append(results, res)

		return results, nil
	}
}

func (s *PostgresStore) SendBrezCompanyQuery(first_run bool, number_accounts int, companyname string) ([]models.JOB_SEARCH_TERM_BREZ, error) {

	if first_run == true {

		rows, err := s.db.Query(`select company , careers_url from BREZ_COMPANIES_ATHENA WHERE visited = FALSE AND mid_run = FALSE LIMIT 1;`)

		if err != nil {
			return nil, utils.ErrorHandler(err, "yep yep but no")
		}
		defer rows.Close()

		var results []models.JOB_SEARCH_TERM_BREZ

		for rows.Next() {

			var res models.JOB_SEARCH_TERM_BREZ

			rows.Scan(&res.CompanyName, &res.Workflow_id)

			if _, err := s.db.Exec(
				`UPDATE BREZ_COMPANIES_ATHENA SET mid_run = TRUE WHERE company = $1`, res.CompanyName); err != nil {
				return nil, utils.ErrorHandler(err, "Update error on first run in GetSearchTerms function")
			}

			results = append(results, res)
		}
		rows.Close()
		return results, nil
	} else {
		if number_accounts != -1 { // backoff file will send -1 since they already updated table

			if _, err := s.db.Exec(
				`UPDATE BREZ_COMPANIES_ATHENA SET visited = TRUE, mid_run = FALSE WHERE company = $1`, companyname); err != nil {
				return nil, utils.ErrorHandler(err, "Update error on auto in GetSearchTerms function")
			}
		}

		query := "select company , careers_url from BREZ_COMPANIES_ATHENA WHERE visited = FALSE AND mid_run = FALSE LIMIT 1;"

		row := s.db.QueryRow(query)

		var results []models.JOB_SEARCH_TERM_BREZ

		var res models.JOB_SEARCH_TERM_BREZ

		err := row.Scan(&res.CompanyName, &res.Workflow_id)
		if err == sql.ErrNoRows {
			//at n last runs will be True for mid_run but have min count not equal to max which will return no rows
			fmt.Println("job done , waiting for remaining jobs to complete ")
			return nil, nil
		} else if err != nil {
			fmt.Println("something unexpected happened ")
			return nil, err
		} else {

			if _, err := s.db.Exec(
				`UPDATE BREZ_COMPANIES_ATHENA SET mid_run = TRUE WHERE company = $1`, res.CompanyName); err != nil {
				return nil, utils.ErrorHandler(err, "Update error claiming next job in GetSearchTerms function")
			}
		}
		results = append(results, res)
		return results, nil
	}
}

func (s *PostgresStore) SendTailorQuery(first_run bool, number_accounts int, companyname string) ([]models.JOB_SEARCH_TERM_TAILOR, error) {

	if companyname != "" {
		return s.SendTailorCompanyQuery(first_run, number_accounts, companyname)
	}
	//rows, err := s.db.Query(`SELECT JOBS.job_id , company_apply_url from JOBS  JOIN JOB_METADATA on JOBS.job_id = JOB_METADATA.job_id JOIN JOB_LIFECYCLE on JOBS.job_id = JOB_LIFECYCLE.job_id WHERE JOB_LIFECYCLE.job_state LIKE 'LISTED' and company_apply_url LIKE '%workday%' limit 10;`)
	if first_run == true {
		rows, err := s.db.Query(`SELECT job_id_link, job_url FROM TAILOR_LINK
		 WHERE visited = FALSE AND mid_run = FALSE LIMIT 1`)

		if err != nil {
			return nil, utils.ErrorHandler(err, "yep yep but no")
		}
		defer rows.Close()

		var results []models.JOB_SEARCH_TERM_TAILOR

		for rows.Next() {
			var jobID int
			var res models.JOB_SEARCH_TERM_TAILOR

			rows.Scan(&jobID, &res.Workflow_id)

			if _, err := s.db.Exec(
				`UPDATE TAILOR_LINK SET mid_run = TRUE WHERE job_id_link = $1`, jobID); err != nil {
				return nil, utils.ErrorHandler(err, "Update error on first run in GetSearchTerms function")
			}
			res.Job_id = strconv.Itoa(jobID)
			results = append(results, res)
		}
		rows.Close()
		return results, nil
	} else {
		if number_accounts != -1 { // backoff file will send -1 since they already updated table

			if _, err := s.db.Exec(
				`UPDATE TAILOR_LINK SET visited = TRUE, mid_run = FALSE WHERE job_id_link = $1`, number_accounts); err != nil {
				return nil, utils.ErrorHandler(err, "Update error on auto in GetSearchTerms function")
			}
		}

		query := "SELECT job_id_link , job_url FROM TAILOR_LINK where visited  = FALSE and mid_run = FALSE LIMIT 1;"

		row := s.db.QueryRow(query)

		var results []models.JOB_SEARCH_TERM_TAILOR

		var res models.JOB_SEARCH_TERM_TAILOR

		var jobId int
		err := row.Scan(&jobId, &res.Workflow_id)
		if err == sql.ErrNoRows {
			//at n last runs will be True for mid_run but have min count not equal to max which will return no rows
			fmt.Println("job done , waiting for remaining jobs to complete ")
			return nil, nil
		} else if err != nil {
			fmt.Println("something unexpected happened ")
			return nil, err
		} else {

			if _, err := s.db.Exec(
				`UPDATE TAILOR_LINK SET mid_run = TRUE WHERE job_id_link = $1`, jobId); err != nil {
				return nil, utils.ErrorHandler(err, "Update error claiming next job in GetSearchTerms function")
			}

		}
		res.Job_id = strconv.Itoa(jobId)
		results = append(results, res)

		return results, nil
	}
}

func (s *PostgresStore) SendTailorCompanyQuery(first_run bool, number_accounts int, companyname string) ([]models.JOB_SEARCH_TERM_TAILOR, error) {

	if first_run == true {

		rows, err := s.db.Query(`select company , careers_url from TAILOR_COMPANIES_ATHENA WHERE visited = FALSE AND mid_run = FALSE LIMIT 1;`)

		if err != nil {
			return nil, utils.ErrorHandler(err, "yep yep but no")
		}
		defer rows.Close()

		var results []models.JOB_SEARCH_TERM_TAILOR

		for rows.Next() {

			var res models.JOB_SEARCH_TERM_TAILOR

			rows.Scan(&res.CompanyName, &res.Workflow_id)

			if _, err := s.db.Exec(
				`UPDATE TAILOR_COMPANIES_ATHENA SET mid_run = TRUE WHERE company = $1`, res.CompanyName); err != nil {
				return nil, utils.ErrorHandler(err, "Update error on first run in GetSearchTerms function")
			}
			log.Printf("got row: %+v", res)
			results = append(results, res)
		}
		rows.Close()
		return results, nil
	} else {
		if number_accounts != -1 { // backoff file will send -1 since they already updated table

			if _, err := s.db.Exec(
				`UPDATE TAILOR_COMPANIES_ATHENA SET visited = TRUE, mid_run = FALSE WHERE company = $1`, companyname); err != nil {
				return nil, utils.ErrorHandler(err, "Update error on auto in GetSearchTerms function")
			}
		}

		query := "select company , careers_url from TAILOR_COMPANIES_ATHENA WHERE visited = FALSE AND mid_run = FALSE LIMIT 1;"

		row := s.db.QueryRow(query)

		var results []models.JOB_SEARCH_TERM_TAILOR

		var res models.JOB_SEARCH_TERM_TAILOR

		err := row.Scan(&res.CompanyName, &res.Workflow_id)
		if err == sql.ErrNoRows {
			//at n last runs will be True for mid_run but have min count not equal to max which will return no rows
			fmt.Println("job done , waiting for remaining jobs to complete ")
			return nil, nil
		} else if err != nil {
			fmt.Println("something unexpected happened ")
			return nil, err
		} else {

			if _, err := s.db.Exec(
				`UPDATE TAILOR_COMPANIES_ATHENA SET mid_run = TRUE WHERE company = $1`, res.CompanyName); err != nil {
				return nil, utils.ErrorHandler(err, "Update error claiming next job in GetSearchTerms function")
			}
		}
		results = append(results, res)
		return results, nil
	}
}

func (s *PostgresStore) SeekRipLifecycle(firstrun bool) ([]models.RipLifecycle, error) {

	if firstrun == true {
		_, err := s.db.Exec(`
		UPDATE COMPANY_RIP SET visited = FALSE`)
		if err != nil {
			return nil, utils.ErrorHandler(err, " first run errored on db output")
		}
	}
	rows, err := s.db.Query(`
		SELECT c.company_id,
		       c.job_board_public_url,
		       array_agg(j.job_id::text) AS job_ids
		FROM company_rip c
		JOIN jobs_rip j ON j.company_id = c.company_id
		JOIN job_lifecycle_rip l ON l.job_id = j.job_id
		WHERE l.job_state = TRUE
		  AND c.visited = FALSE
		GROUP BY c.company_id, c.job_board_public_url, c.last_scanned_at
		ORDER BY c.last_scanned_at ASC NULLS FIRST
		LIMIT 1;
	`)
	if err != nil {
		return nil, utils.ErrorHandler(err, "seek orac company query failed")
	}
	defer rows.Close()

	var output []models.RipLifecycle

	for rows.Next() {
		var res models.RipLifecycle

		if err := rows.Scan(&res.CompanyId, &res.CompanyURL, pq.Array(&res.JobIDs)); err != nil {
			return nil, utils.ErrorHandler(err, "seek work company scan failed")
		}
		output = append(output, res)

	}
	if err := rows.Err(); err != nil {
		return nil, utils.ErrorHandler(err, "seek work company rows failed")
	}
	for _, greenLifecycle := range output {
		if _, err := s.db.Exec(
			`UPDATE company_rip SET visited = TRUE, last_scanned_at = now() WHERE company_id = $1`,
			greenLifecycle.CompanyId,
		); err != nil {
			return nil, utils.ErrorHandler(err, "update error on company_ash visited")
		}
	}

	return output, nil
}

func (s *PostgresStore) SeekRecruitLifecycle(firstrun bool) ([]models.RecruitLifecycle, error) {

	if firstrun == true {
		_, err := s.db.Exec(`
		UPDATE COMPANY_RECRUIT SET visited = FALSE`)
		if err != nil {
			return nil, utils.ErrorHandler(err, " first run errored on db output")
		}
	}
	rows, err := s.db.Query(`
		SELECT c.company_id,
		       c.job_board_public_url,
		       array_agg(j.job_id::text) AS job_ids
		FROM company_recruit c
		JOIN jobs_recruit j ON j.company_id = c.company_id
		JOIN job_lifecycle_recruit l ON l.job_id = j.job_id
		WHERE l.job_state = TRUE
		  AND c.visited = FALSE
		GROUP BY c.company_id, c.job_board_public_url, c.last_scanned_at
		ORDER BY c.last_scanned_at ASC NULLS FIRST
		LIMIT 1;
	`)
	if err != nil {
		return nil, utils.ErrorHandler(err, "seek recruit company query failed")
	}
	defer rows.Close()

	var output []models.RecruitLifecycle

	for rows.Next() {
		var res models.RecruitLifecycle

		if err := rows.Scan(&res.CompanyId, &res.CompanyURL, pq.Array(&res.JobIDs)); err != nil {
			return nil, utils.ErrorHandler(err, "seek work company scan failed")
		}
		output = append(output, res)

	}
	if err := rows.Err(); err != nil {
		return nil, utils.ErrorHandler(err, "seek work company rows failed")
	}
	for _, greenLifecycle := range output {
		if _, err := s.db.Exec(
			`UPDATE company_recruit SET visited = TRUE, last_scanned_at = now() WHERE company_id = $1`,
			greenLifecycle.CompanyId,
		); err != nil {
			return nil, utils.ErrorHandler(err, "update error on company_ash visited")
		}
	}

	return output, nil
}

func (s *PostgresStore) SeekBrezLifecycle(firstrun bool) ([]models.BrezLifecycle, error) {

	if firstrun == true {
		_, err := s.db.Exec(`
		UPDATE COMPANY_BREZ SET visited = FALSE`)
		if err != nil {
			return nil, utils.ErrorHandler(err, " first run errored on db output")
		}
	}
	rows, err := s.db.Query(`
		SELECT c.company_id,
		       c.job_board_public_url,
		       array_agg(j.job_id::text) AS job_ids
		FROM company_brez c
		JOIN jobs_brez j ON j.company_id = c.company_id
		JOIN job_lifecycle_brez l ON l.job_id = j.job_id
		WHERE l.job_state = TRUE
		  AND c.visited = FALSE
		GROUP BY c.company_id, c.job_board_public_url, c.last_scanned_at
		ORDER BY c.last_scanned_at ASC NULLS FIRST
		LIMIT 1;
	`)
	if err != nil {
		return nil, utils.ErrorHandler(err, "seek brez company query failed")
	}
	defer rows.Close()

	var output []models.BrezLifecycle

	for rows.Next() {
		var res models.BrezLifecycle

		if err := rows.Scan(&res.CompanyId, &res.CompanyURL, pq.Array(&res.JobIDs)); err != nil {
			return nil, utils.ErrorHandler(err, "seek work company scan failed")
		}
		output = append(output, res)

	}
	if err := rows.Err(); err != nil {
		return nil, utils.ErrorHandler(err, "seek work company rows failed")
	}
	for _, greenLifecycle := range output {
		if _, err := s.db.Exec(
			`UPDATE company_brez SET visited = TRUE, last_scanned_at = now() WHERE company_id = $1`,
			greenLifecycle.CompanyId,
		); err != nil {
			return nil, utils.ErrorHandler(err, "update error on company_ash visited")
		}
	}

	return output, nil
}

func (s *PostgresStore) SeekTailorLifecycle(firstrun bool) ([]models.TailorLifecycle, error) {

	if firstrun == true {
		_, err := s.db.Exec(`
		UPDATE COMPANY_TAILOR SET visited = FALSE`)
		if err != nil {
			return nil, utils.ErrorHandler(err, " first run errored on db output")
		}
	}
	rows, err := s.db.Query(`
		SELECT c.company_id,
		       c.job_board_public_url,
		       array_agg(j.job_id::text) AS job_ids
		FROM company_tailor c
		JOIN jobs_tailor j ON j.company_id = c.company_id
		JOIN job_lifecycle_tailor l ON l.job_id = j.job_id
		WHERE l.job_state = TRUE
		  AND c.visited = FALSE
		GROUP BY c.company_id, c.job_board_public_url, c.last_scanned_at
		ORDER BY c.last_scanned_at ASC NULLS FIRST
		LIMIT 1;
	`)
	if err != nil {
		return nil, utils.ErrorHandler(err, "seek tailor company query failed")
	}
	defer rows.Close()

	var output []models.TailorLifecycle

	for rows.Next() {
		var res models.TailorLifecycle

		if err := rows.Scan(&res.CompanyId, &res.CompanyURL, pq.Array(&res.JobIDs)); err != nil {
			return nil, utils.ErrorHandler(err, "seek work company scan failed")
		}
		output = append(output, res)

	}
	if err := rows.Err(); err != nil {
		return nil, utils.ErrorHandler(err, "seek work company rows failed")
	}
	for _, greenLifecycle := range output {
		if _, err := s.db.Exec(
			`UPDATE company_tailor SET visited = TRUE, last_scanned_at = now() WHERE company_id = $1`,
			greenLifecycle.CompanyId,
		); err != nil {
			return nil, utils.ErrorHandler(err, "update error on company_tailor visited")
		}
	}

	return output, nil
}

func (s *PostgresStore) SendZohoCompanyQuery(first_run bool, number_accounts int, companyname string) ([]models.JOB_SEARCH_TERM_ZOHO, error) {

	if first_run == true {

		rows, err := s.db.Query(`select company , careers_url from ZOHO_COMPANIES_ATHENA WHERE visited = FALSE AND mid_run = FALSE LIMIT 1;`)

		if err != nil {
			return nil, utils.ErrorHandler(err, "yep yep but no")
		}
		defer rows.Close()

		var results []models.JOB_SEARCH_TERM_ZOHO

		for rows.Next() {

			var res models.JOB_SEARCH_TERM_ZOHO

			rows.Scan(&res.CompanyName, &res.Workflow_id)

			if _, err := s.db.Exec(
				`UPDATE ZOHO_COMPANIES_ATHENA SET mid_run = TRUE WHERE company = $1`, res.CompanyName); err != nil {
				return nil, utils.ErrorHandler(err, "Update error on first run in GetSearchTerms function")
			}
			log.Printf("got row: %+v", res)
			results = append(results, res)
		}
		rows.Close()
		return results, nil
	} else {
		if number_accounts != -1 { // backoff file will send -1 since they already updated table

			if _, err := s.db.Exec(
				`UPDATE ZOHO_COMPANIES_ATHENA SET visited = TRUE, mid_run = FALSE WHERE company = $1`, companyname); err != nil {
				return nil, utils.ErrorHandler(err, "Update error on auto in GetSearchTerms function")
			}
		}

		query := "select company , careers_url from ZOHO_COMPANIES_ATHENA WHERE visited = FALSE AND mid_run = FALSE LIMIT 1;"

		row := s.db.QueryRow(query)

		var results []models.JOB_SEARCH_TERM_ZOHO

		var res models.JOB_SEARCH_TERM_ZOHO

		err := row.Scan(&res.CompanyName, &res.Workflow_id)
		if err == sql.ErrNoRows {
			//at n last runs will be True for mid_run but have min count not equal to max which will return no rows
			fmt.Println("job done , waiting for remaining jobs to complete ")
			return nil, nil
		} else if err != nil {
			fmt.Println("something unexpected happened ")
			return nil, err
		} else {

			if _, err := s.db.Exec(
				`UPDATE ZOHO_COMPANIES_ATHENA SET mid_run = TRUE WHERE company = $1`, res.CompanyName); err != nil {
				return nil, utils.ErrorHandler(err, "Update error claiming next job in GetSearchTerms function")
			}
		}
		results = append(results, res)
		return results, nil
	}
}

func (s *PostgresStore) SeekZohoLifecycle(firstrun bool) ([]models.ZohoLifecycle, error) {

	if firstrun == true {
		_, err := s.db.Exec(`
		UPDATE COMPANY_ZOHO SET visited = FALSE`)
		if err != nil {
			return nil, utils.ErrorHandler(err, " first run errored on db output")
		}
	}
	rows, err := s.db.Query(`
		SELECT c.company_id,
		       c.job_board_public_url,
		       array_agg(j.job_id::text) AS job_ids
		FROM company_zoho c
		JOIN jobs_zoho j ON j.company_id = c.company_id
		JOIN job_lifecycle_zoho l ON l.job_id = j.job_id
		WHERE l.job_state = TRUE
		  AND c.visited = FALSE
		GROUP BY c.company_id, c.job_board_public_url, c.last_scanned_at
		ORDER BY c.last_scanned_at ASC NULLS FIRST
		LIMIT 1;
	`)
	if err != nil {
		return nil, utils.ErrorHandler(err, "seek zoho company query failed")
	}
	defer rows.Close()

	var output []models.ZohoLifecycle

	for rows.Next() {
		var res models.ZohoLifecycle

		if err := rows.Scan(&res.CompanyId, &res.CompanyURL, pq.Array(&res.JobIDs)); err != nil {
			return nil, utils.ErrorHandler(err, "seek work company scan failed")
		}
		output = append(output, res)

	}
	if err := rows.Err(); err != nil {
		return nil, utils.ErrorHandler(err, "seek work company rows failed")
	}
	for _, greenLifecycle := range output {
		if _, err := s.db.Exec(
			`UPDATE company_zoho SET visited = TRUE, last_scanned_at = now() WHERE company_id = $1`,
			greenLifecycle.CompanyId,
		); err != nil {
			return nil, utils.ErrorHandler(err, "update error on company_zoho visited")
		}
	}

	return output, nil
}

func (s *PostgresStore) SendJazzCompanyQuery(first_run bool, number_accounts int, companyname string) ([]models.JOB_SEARCH_TERM_JAZZ, error) {

	if first_run == true {

		rows, err := s.db.Query(`select company , careers_url from JAZZ_COMPANIES_ATHENA WHERE visited = FALSE AND mid_run = FALSE LIMIT 1;`)

		if err != nil {
			return nil, utils.ErrorHandler(err, "yep yep but no")
		}
		defer rows.Close()

		var results []models.JOB_SEARCH_TERM_JAZZ

		for rows.Next() {

			var res models.JOB_SEARCH_TERM_JAZZ

			rows.Scan(&res.CompanyName, &res.Workflow_id)

			if _, err := s.db.Exec(
				`UPDATE JAZZ_COMPANIES_ATHENA SET mid_run = TRUE WHERE company = $1`, res.CompanyName); err != nil {
				return nil, utils.ErrorHandler(err, "Update error on first run in GetSearchTerms function")
			}
			log.Printf("got row: %+v", res)
			results = append(results, res)
		}
		rows.Close()
		return results, nil
	} else {
		if number_accounts != -1 { // backoff file will send -1 since they already updated table

			if _, err := s.db.Exec(
				`UPDATE JAZZ_COMPANIES_ATHENA SET visited = TRUE, mid_run = FALSE WHERE company = $1`, companyname); err != nil {
				return nil, utils.ErrorHandler(err, "Update error on auto in GetSearchTerms function")
			}
		}

		query := "select company , careers_url from JAZZ_COMPANIES_ATHENA WHERE visited = FALSE AND mid_run = FALSE LIMIT 1;"

		row := s.db.QueryRow(query)

		var results []models.JOB_SEARCH_TERM_JAZZ

		var res models.JOB_SEARCH_TERM_JAZZ

		err := row.Scan(&res.CompanyName, &res.Workflow_id)
		if err == sql.ErrNoRows {
			//at n last runs will be True for mid_run but have min count not equal to max which will return no rows
			fmt.Println("job done , waiting for remaining jobs to complete ")
			return nil, nil
		} else if err != nil {
			fmt.Println("something unexpected happened ")
			return nil, err
		} else {

			if _, err := s.db.Exec(
				`UPDATE JAZZ_COMPANIES_ATHENA SET mid_run = TRUE WHERE company = $1`, res.CompanyName); err != nil {
				return nil, utils.ErrorHandler(err, "Update error claiming next job in GetSearchTerms function")
			}
		}
		results = append(results, res)
		return results, nil
	}
}

func (s *PostgresStore) SeekJazzLifecycle(firstrun bool) ([]models.JazzLifecycle, error) {

	if firstrun == true {
		_, err := s.db.Exec(`
		UPDATE COMPANY_JAZZ SET visited = FALSE`)
		if err != nil {
			return nil, utils.ErrorHandler(err, " first run errored on db output")
		}
	}
	rows, err := s.db.Query(`
		SELECT c.company_id,
		       c.job_board_public_url,
		       array_agg(j.job_id::text) AS job_ids
		FROM company_jazz c
		JOIN jobs_jazz j ON j.company_id = c.company_id
		JOIN job_lifecycle_jazz l ON l.job_id = j.job_id
		WHERE l.job_state = TRUE
		  AND c.visited = FALSE
		GROUP BY c.company_id, c.job_board_public_url, c.last_scanned_at
		ORDER BY c.last_scanned_at ASC NULLS FIRST
		LIMIT 1;
	`)
	if err != nil {
		return nil, utils.ErrorHandler(err, "seek jazz company query failed")
	}
	defer rows.Close()

	var output []models.JazzLifecycle

	for rows.Next() {
		var res models.JazzLifecycle

		if err := rows.Scan(&res.CompanyId, &res.CompanyURL, pq.Array(&res.JobIDs)); err != nil {
			return nil, utils.ErrorHandler(err, "seek work company scan failed")
		}
		output = append(output, res)

	}
	if err := rows.Err(); err != nil {
		return nil, utils.ErrorHandler(err, "seek work company rows failed")
	}
	for _, greenLifecycle := range output {
		if _, err := s.db.Exec(
			`UPDATE company_jazz SET visited = TRUE, last_scanned_at = now() WHERE company_id = $1`,
			greenLifecycle.CompanyId,
		); err != nil {
			return nil, utils.ErrorHandler(err, "update error on company_zoho visited")
		}
	}

	return output, nil
}

func (s *PostgresStore) SendPinCompanyQuery(first_run bool, number_accounts int, companyname string) ([]models.JOB_SEARCH_TERM_PIN, error) {

	if first_run == true {

		rows, err := s.db.Query(`select company , careers_url from PIN_COMPANIES_ATHENA WHERE visited = FALSE AND mid_run = FALSE LIMIT 1;`)

		if err != nil {
			return nil, utils.ErrorHandler(err, "yep yep but no")
		}
		defer rows.Close()

		var results []models.JOB_SEARCH_TERM_PIN

		for rows.Next() {

			var res models.JOB_SEARCH_TERM_PIN

			rows.Scan(&res.CompanyName, &res.Workflow_id)

			if _, err := s.db.Exec(
				`UPDATE PIN_COMPANIES_ATHENA SET mid_run = TRUE WHERE company = $1`, res.CompanyName); err != nil {
				return nil, utils.ErrorHandler(err, "Update error on first run in GetSearchTerms function")
			}
			log.Printf("got row: %+v", res)
			results = append(results, res)
		}
		rows.Close()
		return results, nil
	} else {
		if number_accounts != -1 { // backoff file will send -1 since they already updated table

			if _, err := s.db.Exec(
				`UPDATE PIN_COMPANIES_ATHENA SET visited = TRUE, mid_run = FALSE WHERE company = $1`, companyname); err != nil {
				return nil, utils.ErrorHandler(err, "Update error on auto in GetSearchTerms function")
			}
		}

		query := "select company , careers_url from PIN_COMPANIES_ATHENA WHERE visited = FALSE AND mid_run = FALSE LIMIT 1;"

		row := s.db.QueryRow(query)

		var results []models.JOB_SEARCH_TERM_PIN

		var res models.JOB_SEARCH_TERM_PIN

		err := row.Scan(&res.CompanyName, &res.Workflow_id)
		if err == sql.ErrNoRows {
			//at n last runs will be True for mid_run but have min count not equal to max which will return no rows
			fmt.Println("job done , waiting for remaining jobs to complete ")
			return nil, nil
		} else if err != nil {
			fmt.Println("something unexpected happened ")
			return nil, err
		} else {

			if _, err := s.db.Exec(
				`UPDATE PIN_COMPANIES_ATHENA SET mid_run = TRUE WHERE company = $1`, res.CompanyName); err != nil {
				return nil, utils.ErrorHandler(err, "Update error claiming next job in GetSearchTerms function")
			}
		}
		results = append(results, res)
		return results, nil
	}
}

func (s *PostgresStore) SeekPinLifecycle(firstrun bool) ([]models.PinLifecycle, error) {

	if firstrun == true {
		_, err := s.db.Exec(`
		UPDATE COMPANY_PIN SET visited = FALSE`)
		if err != nil {
			return nil, utils.ErrorHandler(err, " first run errored on db output")
		}
	}
	rows, err := s.db.Query(`
		SELECT c.company_id,
		       c.job_board_public_url,
		       array_agg(j.job_id::text) AS job_ids
		FROM company_pin c
		JOIN jobs_pin j ON j.company_id = c.company_id
		JOIN job_lifecycle_pin l ON l.job_id = j.job_id
		WHERE l.job_state = TRUE
		  AND c.visited = FALSE
		GROUP BY c.company_id, c.job_board_public_url, c.last_scanned_at
		ORDER BY c.last_scanned_at ASC NULLS FIRST
		LIMIT 1;
	`)
	if err != nil {
		return nil, utils.ErrorHandler(err, "seek jazz company query failed")
	}
	defer rows.Close()

	var output []models.PinLifecycle

	for rows.Next() {
		var res models.PinLifecycle

		if err := rows.Scan(&res.CompanyId, &res.CompanyURL, pq.Array(&res.JobIDs)); err != nil {
			return nil, utils.ErrorHandler(err, "seek work company scan failed")
		}
		output = append(output, res)

	}
	if err := rows.Err(); err != nil {
		return nil, utils.ErrorHandler(err, "seek work company rows failed")
	}
	for _, greenLifecycle := range output {
		if _, err := s.db.Exec(
			`UPDATE company_pin SET visited = TRUE, last_scanned_at = now() WHERE company_id = $1`,
			greenLifecycle.CompanyId,
		); err != nil {
			return nil, utils.ErrorHandler(err, "update error on company_zoho visited")
		}
	}

	return output, nil
}

func (s *PostgresStore) SendViteCompanyQuery(first_run bool, number_accounts int, companyname string) ([]models.JOB_SEARCH_TERM_VITE, error) {

	if first_run == true {

		rows, err := s.db.Query(`select company , careers_url from VITE_COMPANIES_ATHENA WHERE visited = FALSE AND mid_run = FALSE LIMIT 1;`)

		if err != nil {
			return nil, utils.ErrorHandler(err, "yep yep but no")
		}
		defer rows.Close()

		var results []models.JOB_SEARCH_TERM_VITE

		for rows.Next() {

			var res models.JOB_SEARCH_TERM_VITE

			rows.Scan(&res.CompanyName, &res.Workflow_id)

			if _, err := s.db.Exec(
				`UPDATE VITE_COMPANIES_ATHENA SET mid_run = TRUE WHERE company = $1`, res.CompanyName); err != nil {
				return nil, utils.ErrorHandler(err, "Update error on first run in GetSearchTerms function")
			}
			log.Printf("got row: %+v", res)
			results = append(results, res)
		}
		rows.Close()
		return results, nil
	} else {
		if number_accounts != -1 { // backoff file will send -1 since they already updated table

			if _, err := s.db.Exec(
				`UPDATE VITE_COMPANIES_ATHENA SET visited = TRUE, mid_run = FALSE WHERE company = $1`, companyname); err != nil {
				return nil, utils.ErrorHandler(err, "Update error on auto in GetSearchTerms function")
			}
		}

		query := "select company , careers_url from VITE_COMPANIES_ATHENA WHERE visited = FALSE AND mid_run = FALSE LIMIT 1;"

		row := s.db.QueryRow(query)

		var results []models.JOB_SEARCH_TERM_VITE

		var res models.JOB_SEARCH_TERM_VITE

		err := row.Scan(&res.CompanyName, &res.Workflow_id)
		if err == sql.ErrNoRows {
			//at n last runs will be True for mid_run but have min count not equal to max which will return no rows
			fmt.Println("job done , waiting for remaining jobs to complete ")
			return nil, nil
		} else if err != nil {
			fmt.Println("something unexpected happened ")
			return nil, err
		} else {

			if _, err := s.db.Exec(
				`UPDATE VITE_COMPANIES_ATHENA SET mid_run = TRUE WHERE company = $1`, res.CompanyName); err != nil {
				return nil, utils.ErrorHandler(err, "Update error claiming next job in GetSearchTerms function")
			}
		}
		results = append(results, res)
		return results, nil
	}
}

func (s *PostgresStore) SeekViteLifecycle(firstrun bool) ([]models.ViteLifecycle, error) {

	if firstrun == true {
		_, err := s.db.Exec(`
		UPDATE COMPANY_JOBVITE SET visited = FALSE`)
		if err != nil {
			return nil, utils.ErrorHandler(err, " first run errored on db output")
		}
	}
	rows, err := s.db.Query(`
		SELECT c.company_id,
		       c.job_board_public_url ,
		       array_agg(j.job_id::text) AS job_ids
		FROM company_jobvite c
		JOIN jobs_jobvite j ON j.company_id = c.company_id
		JOIN job_lifecycle_jobvite l ON l.job_id = j.job_id
		WHERE l.job_state = TRUE
		  AND c.visited = FALSE
		GROUP BY c.company_id, c.job_board_public_url , c.last_scanned_at
		ORDER BY c.last_scanned_at ASC NULLS FIRST
		LIMIT 1;
	`)
	if err != nil {
		return nil, utils.ErrorHandler(err, "seek jazz company query failed")
	}
	defer rows.Close()

	var output []models.ViteLifecycle

	for rows.Next() {
		var res models.ViteLifecycle

		if err := rows.Scan(&res.CompanyId, &res.CompanyURL, pq.Array(&res.JobIDs)); err != nil {
			return nil, utils.ErrorHandler(err, "seek work company scan failed")
		}
		output = append(output, res)

	}
	if err := rows.Err(); err != nil {
		return nil, utils.ErrorHandler(err, "seek work company rows failed")
	}
	for _, greenLifecycle := range output {
		if _, err := s.db.Exec(
			`UPDATE company_jobvite SET visited = TRUE, last_scanned_at = now() WHERE company_id = $1`,
			greenLifecycle.CompanyId,
		); err != nil {
			return nil, utils.ErrorHandler(err, "update error on company_vite visited")
		}
	}

	return output, nil
}

func (s *PostgresStore) SendGemCompanyQuery(first_run bool, number_accounts int, companyname string) ([]models.JOB_SEARCH_TERM_GEM, error) {

	if first_run == true {

		rows, err := s.db.Query(`select company , careers_url from GEM_COMPANIES_ATHENA WHERE visited = FALSE AND mid_run = FALSE LIMIT 1;`)

		if err != nil {
			return nil, utils.ErrorHandler(err, "yep yep but no")
		}
		defer rows.Close()

		var results []models.JOB_SEARCH_TERM_GEM

		for rows.Next() {

			var res models.JOB_SEARCH_TERM_GEM

			rows.Scan(&res.CompanyName, &res.Workflow_id)

			if _, err := s.db.Exec(
				`UPDATE GEM_COMPANIES_ATHENA SET mid_run = TRUE WHERE company = $1`, res.CompanyName); err != nil {
				return nil, utils.ErrorHandler(err, "Update error on first run in GetSearchTerms function")
			}
			log.Printf("got row: %+v", res)
			results = append(results, res)
		}
		rows.Close()
		return results, nil
	} else {
		if number_accounts != -1 { // backoff file will send -1 since they already updated table

			if _, err := s.db.Exec(
				`UPDATE GEM_COMPANIES_ATHENA SET visited = TRUE, mid_run = FALSE WHERE company = $1`, companyname); err != nil {
				return nil, utils.ErrorHandler(err, "Update error on auto in GetSearchTerms function")
			}
		}

		query := "select company , careers_url from GEM_COMPANIES_ATHENA WHERE visited = FALSE AND mid_run = FALSE LIMIT 1;"

		row := s.db.QueryRow(query)

		var results []models.JOB_SEARCH_TERM_GEM

		var res models.JOB_SEARCH_TERM_GEM

		err := row.Scan(&res.CompanyName, &res.Workflow_id)
		if err == sql.ErrNoRows {
			//at n last runs will be True for mid_run but have min count not equal to max which will return no rows
			fmt.Println("job done , waiting for remaining jobs to complete ")
			return nil, nil
		} else if err != nil {
			fmt.Println("something unexpected happened ")
			return nil, err
		} else {

			if _, err := s.db.Exec(
				`UPDATE GEM_COMPANIES_ATHENA SET mid_run = TRUE WHERE company = $1`, res.CompanyName); err != nil {
				return nil, utils.ErrorHandler(err, "Update error claiming next job in GetSearchTerms function")
			}
		}
		results = append(results, res)
		return results, nil
	}
}

func (s *PostgresStore) SeekGemLifecycle(firstrun bool) ([]models.GemLifecycle, error) {

	if firstrun == true {
		_, err := s.db.Exec(`
		UPDATE COMPANY_GEM SET visited = FALSE`)
		if err != nil {
			return nil, utils.ErrorHandler(err, " first run errored on db output")
		}
	}
	rows, err := s.db.Query(`
		SELECT c.company_id,
		       c.job_board_public_url,
		       array_agg(j.job_id::text) AS job_ids
		FROM company_gem c
		JOIN jobs_gem j ON j.company_id = c.company_id
		JOIN job_lifecycle_gem l ON l.job_id = j.job_id
		WHERE l.job_state = TRUE
		  AND c.visited = FALSE
		GROUP BY c.company_id, c.job_board_public_url, c.last_scanned_at
		ORDER BY c.last_scanned_at ASC NULLS FIRST
		LIMIT 1;
	`)
	if err != nil {
		return nil, utils.ErrorHandler(err, "seek jazz company query failed")
	}
	defer rows.Close()

	var output []models.GemLifecycle

	for rows.Next() {
		var res models.GemLifecycle

		if err := rows.Scan(&res.CompanyId, &res.CompanyURL, pq.Array(&res.JobIDs)); err != nil {
			return nil, utils.ErrorHandler(err, "seek work company scan failed")
		}
		output = append(output, res)

	}
	if err := rows.Err(); err != nil {
		return nil, utils.ErrorHandler(err, "seek work company rows failed")
	}
	for _, greenLifecycle := range output {
		if _, err := s.db.Exec(
			`UPDATE company_gem SET visited = TRUE, last_scanned_at = now() WHERE company_id = $1`,
			greenLifecycle.CompanyId,
		); err != nil {
			return nil, utils.ErrorHandler(err, "update error on company_gem visited")
		}
	}

	return output, nil
}

func (s *PostgresStore) SendHomeCompanyQuery(first_run bool, number_accounts int, companyname string) ([]models.JOB_SEARCH_TERM_HOME, error) {

	if first_run == true {

		rows, err := s.db.Query(`select company , careers_url from HOME_COMPANIES_ATHENA WHERE visited = FALSE AND mid_run = FALSE LIMIT 1;`)

		if err != nil {
			return nil, utils.ErrorHandler(err, "yep yep but no")
		}
		defer rows.Close()

		var results []models.JOB_SEARCH_TERM_HOME

		for rows.Next() {

			var res models.JOB_SEARCH_TERM_HOME

			rows.Scan(&res.CompanyName, &res.Workflow_id)

			if _, err := s.db.Exec(
				`UPDATE HOME_COMPANIES_ATHENA SET mid_run = TRUE WHERE company = $1`, res.CompanyName); err != nil {
				return nil, utils.ErrorHandler(err, "Update error on first run in GetSearchTerms function")
			}
			log.Printf("got row: %+v", res)
			results = append(results, res)
		}
		rows.Close()
		return results, nil
	} else {
		if number_accounts != -1 { // backoff file will send -1 since they already updated table

			if _, err := s.db.Exec(
				`UPDATE HOME_COMPANIES_ATHENA SET visited = TRUE, mid_run = FALSE WHERE company = $1`, companyname); err != nil {
				return nil, utils.ErrorHandler(err, "Update error on auto in GetSearchTerms function")
			}
		}

		query := "select company , careers_url from HOME_COMPANIES_ATHENA WHERE visited = FALSE AND mid_run = FALSE LIMIT 1;"

		row := s.db.QueryRow(query)

		var results []models.JOB_SEARCH_TERM_HOME

		var res models.JOB_SEARCH_TERM_HOME

		err := row.Scan(&res.CompanyName, &res.Workflow_id)
		if err == sql.ErrNoRows {
			//at n last runs will be True for mid_run but have min count not equal to max which will return no rows
			fmt.Println("job done , waiting for remaining jobs to complete ")
			return nil, nil
		} else if err != nil {
			fmt.Println("something unexpected happened ")
			return nil, err
		} else {

			if _, err := s.db.Exec(
				`UPDATE HOME_COMPANIES_ATHENA SET mid_run = TRUE WHERE company = $1`, res.CompanyName); err != nil {
				return nil, utils.ErrorHandler(err, "Update error claiming next job in GetSearchTerms function")
			}
		}
		results = append(results, res)
		return results, nil
	}
}

func (s *PostgresStore) SeekHomeLifecycle(firstrun bool) ([]models.HomeLifecycle, error) {

	if firstrun == true {
		_, err := s.db.Exec(`
		UPDATE COMPANY_HOME SET visited = FALSE`)
		if err != nil {
			return nil, utils.ErrorHandler(err, " first run errored on db output")
		}
	}
	rows, err := s.db.Query(`
		SELECT c.company_id,
		       c.job_board_public_url,
		       array_agg(j.job_id::text) AS job_ids
		FROM company_home c
		JOIN jobs_home j ON j.company_id = c.company_id
		JOIN job_lifecycle_home l ON l.job_id = j.job_id
		WHERE l.job_state = TRUE
		  AND c.visited = FALSE
		GROUP BY c.company_id, c.job_board_public_url, c.last_scanned_at
		ORDER BY c.last_scanned_at ASC NULLS FIRST
		LIMIT 1;
	`)
	if err != nil {
		return nil, utils.ErrorHandler(err, "seek jazz company query failed")
	}
	defer rows.Close()

	var output []models.HomeLifecycle

	for rows.Next() {
		var res models.HomeLifecycle

		if err := rows.Scan(&res.CompanyId, &res.CompanyURL, pq.Array(&res.JobIDs)); err != nil {
			return nil, utils.ErrorHandler(err, "seek work company scan failed")
		}
		output = append(output, res)

	}
	if err := rows.Err(); err != nil {
		return nil, utils.ErrorHandler(err, "seek work company rows failed")
	}
	for _, greenLifecycle := range output {
		if _, err := s.db.Exec(
			`UPDATE company_home SET visited = TRUE, last_scanned_at = now() WHERE company_id = $1`,
			greenLifecycle.CompanyId,
		); err != nil {
			return nil, utils.ErrorHandler(err, "update error on company_home visited")
		}
	}

	return output, nil
}

func (s *PostgresStore) SendPersCompanyQuery(first_run bool, number_accounts int, companyname string) ([]models.JOB_SEARCH_TERM_PERS, error) {

	if first_run == true {

		rows, err := s.db.Query(`select company , careers_url from PERS_COMPANIES_ATHENA WHERE visited = FALSE AND mid_run = FALSE LIMIT 1;`)

		if err != nil {
			return nil, utils.ErrorHandler(err, "yep yep but no")
		}
		defer rows.Close()

		var results []models.JOB_SEARCH_TERM_PERS

		for rows.Next() {

			var res models.JOB_SEARCH_TERM_PERS

			rows.Scan(&res.CompanyName, &res.Workflow_id)

			if _, err := s.db.Exec(
				`UPDATE PERS_COMPANIES_ATHENA SET mid_run = TRUE WHERE company = $1`, res.CompanyName); err != nil {
				return nil, utils.ErrorHandler(err, "Update error on first run in GetSearchTerms function")
			}
			log.Printf("got row: %+v", res)
			results = append(results, res)
		}
		rows.Close()
		return results, nil
	} else {
		if number_accounts != -1 { // backoff file will send -1 since they already updated table

			if _, err := s.db.Exec(
				`UPDATE PERS_COMPANIES_ATHENA SET visited = TRUE, mid_run = FALSE WHERE company = $1`, companyname); err != nil {
				return nil, utils.ErrorHandler(err, "Update error on auto in GetSearchTerms function")
			}
		}

		query := "select company , careers_url from PERS_COMPANIES_ATHENA WHERE visited = FALSE AND mid_run = FALSE LIMIT 1;"

		row := s.db.QueryRow(query)

		var results []models.JOB_SEARCH_TERM_PERS

		var res models.JOB_SEARCH_TERM_PERS

		err := row.Scan(&res.CompanyName, &res.Workflow_id)
		if err == sql.ErrNoRows {
			//at n last runs will be True for mid_run but have min count not equal to max which will return no rows
			fmt.Println("job done , waiting for remaining jobs to complete ")
			return nil, nil
		} else if err != nil {
			fmt.Println("something unexpected happened ")
			return nil, err
		} else {

			if _, err := s.db.Exec(
				`UPDATE PERS_COMPANIES_ATHENA SET mid_run = TRUE WHERE company = $1`, res.CompanyName); err != nil {
				return nil, utils.ErrorHandler(err, "Update error claiming next job in GetSearchTerms function")
			}
		}
		results = append(results, res)
		return results, nil
	}
}

func (s *PostgresStore) SeekPersLifecycle(firstrun bool) ([]models.PersLifecycle, error) {

	if firstrun == true {
		_, err := s.db.Exec(`
		UPDATE COMPANY_PERS SET visited = FALSE`)
		if err != nil {
			return nil, utils.ErrorHandler(err, " first run errored on db output")
		}
	}
	rows, err := s.db.Query(`
		SELECT c.company_id,
		       c.job_board_public_url,
		       array_agg(j.job_id::text) AS job_ids
		FROM company_pers c
		JOIN jobs_pers j ON j.company_id = c.company_id
		JOIN job_lifecycle_pers l ON l.job_id = j.job_id
		WHERE l.job_state = TRUE
		  AND c.visited = FALSE
		GROUP BY c.company_id, c.job_board_public_url, c.last_scanned_at
		ORDER BY c.last_scanned_at ASC NULLS FIRST
		LIMIT 1;
	`)
	if err != nil {
		return nil, utils.ErrorHandler(err, "seek jazz company query failed")
	}
	defer rows.Close()

	var output []models.PersLifecycle

	for rows.Next() {
		var res models.PersLifecycle

		if err := rows.Scan(&res.CompanyId, &res.CompanyURL, pq.Array(&res.JobIDs)); err != nil {
			return nil, utils.ErrorHandler(err, "seek work company scan failed")
		}
		output = append(output, res)

	}
	if err := rows.Err(); err != nil {
		return nil, utils.ErrorHandler(err, "seek work company rows failed")
	}
	for _, greenLifecycle := range output {
		if _, err := s.db.Exec(
			`UPDATE company_pers SET visited = TRUE, last_scanned_at = now() WHERE company_id = $1`,
			greenLifecycle.CompanyId,
		); err != nil {
			return nil, utils.ErrorHandler(err, "update error on company_pers visited")
		}
	}

	return output, nil
}

func (s *PostgresStore) SendDovCompanyQuery(first_run bool, number_accounts int, companyname string) ([]models.JOB_SEARCH_TERM_DOV, error) {

	if first_run == true {

		rows, err := s.db.Query(`select company , careers_url from DOV_COMPANIES_ATHENA WHERE visited = FALSE AND mid_run = FALSE LIMIT 1;`)

		if err != nil {
			return nil, utils.ErrorHandler(err, "yep yep but no")
		}
		defer rows.Close()

		var results []models.JOB_SEARCH_TERM_DOV

		for rows.Next() {

			var res models.JOB_SEARCH_TERM_DOV

			rows.Scan(&res.CompanyName, &res.Workflow_id)

			if _, err := s.db.Exec(
				`UPDATE DOV_COMPANIES_ATHENA SET mid_run = TRUE WHERE company = $1`, res.CompanyName); err != nil {
				return nil, utils.ErrorHandler(err, "Update error on first run in GetSearchTerms function")
			}
			log.Printf("got row: %+v", res)
			results = append(results, res)
		}
		rows.Close()
		return results, nil
	} else {
		if number_accounts != -1 { // backoff file will send -1 since they already updated table

			if _, err := s.db.Exec(
				`UPDATE DOV_COMPANIES_ATHENA SET visited = TRUE, mid_run = FALSE WHERE company = $1`, companyname); err != nil {
				return nil, utils.ErrorHandler(err, "Update error on auto in GetSearchTerms function")
			}
		}

		query := "select company , careers_url from DOV_COMPANIES_ATHENA WHERE visited = FALSE AND mid_run = FALSE LIMIT 1;"

		row := s.db.QueryRow(query)

		var results []models.JOB_SEARCH_TERM_DOV

		var res models.JOB_SEARCH_TERM_DOV

		err := row.Scan(&res.CompanyName, &res.Workflow_id)
		if err == sql.ErrNoRows {
			//at n last runs will be True for mid_run but have min count not equal to max which will return no rows
			fmt.Println("job done , waiting for remaining jobs to complete ")
			return nil, nil
		} else if err != nil {
			fmt.Println("something unexpected happened ")
			return nil, err
		} else {

			if _, err := s.db.Exec(
				`UPDATE DOV_COMPANIES_ATHENA SET mid_run = TRUE WHERE company = $1`, res.CompanyName); err != nil {
				return nil, utils.ErrorHandler(err, "Update error claiming next job in GetSearchTerms function")
			}
		}
		results = append(results, res)
		return results, nil
	}
}

func (s *PostgresStore) SeekDovLifecycle(firstrun bool) ([]models.DovLifecycle, error) {

	if firstrun == true {
		_, err := s.db.Exec(`
		UPDATE COMPANY_DOV SET visited = FALSE`)
		if err != nil {
			return nil, utils.ErrorHandler(err, " first run errored on db output")
		}
	}
	rows, err := s.db.Query(`
		SELECT c.company_id,
		       c.job_board_public_url,
		       array_agg(j.job_id::text) AS job_ids
		FROM company_dov c
		JOIN jobs_dov j ON j.company_id = c.company_id
		JOIN job_lifecycle_dov l ON l.job_id = j.job_id
		WHERE l.job_state = TRUE
		  AND c.visited = FALSE
		GROUP BY c.company_id, c.job_board_public_url, c.last_scanned_at
		ORDER BY c.last_scanned_at ASC NULLS FIRST
		LIMIT 1;
	`)
	if err != nil {
		return nil, utils.ErrorHandler(err, "seek jazz company query failed")
	}
	defer rows.Close()

	var output []models.DovLifecycle

	for rows.Next() {
		var res models.DovLifecycle

		if err := rows.Scan(&res.CompanyId, &res.CompanyURL, pq.Array(&res.JobIDs)); err != nil {
			return nil, utils.ErrorHandler(err, "seek work company scan failed")
		}
		output = append(output, res)

	}
	if err := rows.Err(); err != nil {
		return nil, utils.ErrorHandler(err, "seek work company rows failed")
	}
	for _, greenLifecycle := range output {
		if _, err := s.db.Exec(
			`UPDATE company_dov SET visited = TRUE, last_scanned_at = now() WHERE company_id = $1`,
			greenLifecycle.CompanyId,
		); err != nil {
			return nil, utils.ErrorHandler(err, "update error on company_dov visited")
		}
	}

	return output, nil
}

func (s *PostgresStore) SendKekCompanyQuery(first_run bool, number_accounts int, companyname string) ([]models.JOB_SEARCH_TERM_KEK, error) {

	if first_run == true {

		rows, err := s.db.Query(`select company , careers_url from KEKA_COMPANIES_ATHENA WHERE visited = FALSE AND mid_run = FALSE LIMIT 1;`)

		if err != nil {
			return nil, utils.ErrorHandler(err, "yep yep but no")
		}
		defer rows.Close()

		var results []models.JOB_SEARCH_TERM_KEK

		for rows.Next() {

			var res models.JOB_SEARCH_TERM_KEK

			rows.Scan(&res.CompanyName, &res.Workflow_id)

			if _, err := s.db.Exec(
				`UPDATE KEKA_COMPANIES_ATHENA SET mid_run = TRUE WHERE company = $1`, res.CompanyName); err != nil {
				return nil, utils.ErrorHandler(err, "Update error on first run in GetSearchTerms function")
			}
			log.Printf("got row: %+v", res)
			results = append(results, res)
		}
		rows.Close()
		return results, nil
	} else {
		if number_accounts != -1 { // backoff file will send -1 since they already updated table

			if _, err := s.db.Exec(
				`UPDATE KEKA_COMPANIES_ATHENA SET visited = TRUE, mid_run = FALSE WHERE company = $1`, companyname); err != nil {
				return nil, utils.ErrorHandler(err, "Update error on auto in GetSearchTerms function")
			}
		}

		query := "select company , careers_url from KEKA_COMPANIES_ATHENA WHERE visited = FALSE AND mid_run = FALSE LIMIT 1;"

		row := s.db.QueryRow(query)

		var results []models.JOB_SEARCH_TERM_KEK

		var res models.JOB_SEARCH_TERM_KEK

		err := row.Scan(&res.CompanyName, &res.Workflow_id)
		if err == sql.ErrNoRows {
			//at n last runs will be True for mid_run but have min count not equal to max which will return no rows
			fmt.Println("job done , waiting for remaining jobs to complete ")
			return nil, nil
		} else if err != nil {
			fmt.Println("something unexpected happened ")
			return nil, err
		} else {

			if _, err := s.db.Exec(
				`UPDATE KEKA_COMPANIES_ATHENA SET mid_run = TRUE WHERE company = $1`, res.CompanyName); err != nil {
				return nil, utils.ErrorHandler(err, "Update error claiming next job in GetSearchTerms function")
			}
		}
		results = append(results, res)
		return results, nil
	}
}

func (s *PostgresStore) SeekKekLifecycle(firstrun bool) ([]models.KekLifecycle, error) {

	if firstrun == true {
		_, err := s.db.Exec(`
		UPDATE COMPANY_KEK SET visited = FALSE`)
		if err != nil {
			return nil, utils.ErrorHandler(err, " first run errored on db output")
		}
	}
	rows, err := s.db.Query(`
		SELECT c.company_id,
		       c.job_board_public_url,
		       array_agg(j.job_id::text) AS job_ids
		FROM company_kek c
		JOIN jobs_kek j ON j.company_id = c.company_id
		JOIN job_lifecycle_kek l ON l.job_id = j.job_id
		WHERE l.job_state = TRUE
		  AND c.visited = FALSE
		GROUP BY c.company_id, c.job_board_public_url, c.last_scanned_at
		ORDER BY c.last_scanned_at ASC NULLS FIRST
		LIMIT 1;
	`)
	if err != nil {
		return nil, utils.ErrorHandler(err, "seek jazz company query failed")
	}
	defer rows.Close()

	var output []models.KekLifecycle

	for rows.Next() {
		var res models.KekLifecycle

		if err := rows.Scan(&res.CompanyId, &res.CompanyURL, pq.Array(&res.JobIDs)); err != nil {
			return nil, utils.ErrorHandler(err, "seek work company scan failed")
		}
		output = append(output, res)

	}
	if err := rows.Err(); err != nil {
		return nil, utils.ErrorHandler(err, "seek work company rows failed")
	}
	for _, greenLifecycle := range output {
		if _, err := s.db.Exec(
			`UPDATE company_kek SET visited = TRUE, last_scanned_at = now() WHERE company_id = $1`,
			greenLifecycle.CompanyId,
		); err != nil {
			return nil, utils.ErrorHandler(err, "update error on company_dov visited")
		}
	}

	return output, nil
}

func (s *PostgresStore) SendHrmCompanyQuery(first_run bool, number_accounts int, companyname string) ([]models.JOB_SEARCH_TERM_HRM, error) {

	if first_run == true {

		rows, err := s.db.Query(`select company , careers_url from HRMDIRECT_COMPANIES_ATHENA WHERE visited = FALSE AND mid_run = FALSE LIMIT 1;`)

		if err != nil {
			return nil, utils.ErrorHandler(err, "yep yep but no")
		}
		defer rows.Close()

		var results []models.JOB_SEARCH_TERM_HRM

		for rows.Next() {

			var res models.JOB_SEARCH_TERM_HRM

			rows.Scan(&res.CompanyName, &res.Workflow_id)

			if _, err := s.db.Exec(
				`UPDATE HRMDIRECT_COMPANIES_ATHENA SET mid_run = TRUE WHERE company = $1`, res.CompanyName); err != nil {
				return nil, utils.ErrorHandler(err, "Update error on first run in GetSearchTerms function")
			}
			log.Printf("got row: %+v", res)
			results = append(results, res)
		}
		rows.Close()
		return results, nil
	} else {
		if number_accounts != -1 { // backoff file will send -1 since they already updated table

			if _, err := s.db.Exec(
				`UPDATE HRMDIRECT_COMPANIES_ATHENA SET visited = TRUE, mid_run = FALSE WHERE company = $1`, companyname); err != nil {
				return nil, utils.ErrorHandler(err, "Update error on auto in GetSearchTerms function")
			}
		}

		query := "select company , careers_url from HRMDIRECT_COMPANIES_ATHENA WHERE visited = FALSE AND mid_run = FALSE LIMIT 1;"

		row := s.db.QueryRow(query)

		var results []models.JOB_SEARCH_TERM_HRM

		var res models.JOB_SEARCH_TERM_HRM

		err := row.Scan(&res.CompanyName, &res.Workflow_id)
		if err == sql.ErrNoRows {
			//at n last runs will be True for mid_run but have min count not equal to max which will return no rows
			fmt.Println("job done , waiting for remaining jobs to complete ")
			return nil, nil
		} else if err != nil {
			fmt.Println("something unexpected happened ")
			return nil, err
		} else {

			if _, err := s.db.Exec(
				`UPDATE HRMDIRECT_COMPANIES_ATHENA SET mid_run = TRUE WHERE company = $1`, res.CompanyName); err != nil {
				return nil, utils.ErrorHandler(err, "Update error claiming next job in GetSearchTerms function")
			}
		}
		results = append(results, res)
		return results, nil
	}
}

func (s *PostgresStore) SeekHrmLifecycle(firstrun bool) ([]models.HrmLifecycle, error) {

	if firstrun == true {
		_, err := s.db.Exec(`
		UPDATE COMPANY_HRM SET visited = FALSE`)
		if err != nil {
			return nil, utils.ErrorHandler(err, " first run errored on db output")
		}
	}
	rows, err := s.db.Query(`
		SELECT c.company_id,
		       c.job_board_public_url,
		       array_agg(j.job_id::text) AS job_ids
		FROM company_hrm c
		JOIN jobs_hrm j ON j.company_id = c.company_id
		JOIN job_lifecycle_hrm l ON l.job_id = j.job_id
		WHERE l.job_state = TRUE
		  AND c.visited = FALSE
		GROUP BY c.company_id, c.job_board_public_url, c.last_scanned_at
		ORDER BY c.last_scanned_at ASC NULLS FIRST
		LIMIT 1;
	`)
	if err != nil {
		return nil, utils.ErrorHandler(err, "seek jazz company query failed")
	}
	defer rows.Close()

	var output []models.HrmLifecycle

	for rows.Next() {
		var res models.HrmLifecycle

		if err := rows.Scan(&res.CompanyId, &res.CompanyURL, pq.Array(&res.JobIDs)); err != nil {
			return nil, utils.ErrorHandler(err, "seek work company scan failed")
		}
		output = append(output, res)

	}
	if err := rows.Err(); err != nil {
		return nil, utils.ErrorHandler(err, "seek work company rows failed")
	}
	for _, greenLifecycle := range output {
		if _, err := s.db.Exec(
			`UPDATE company_hrm SET visited = TRUE, last_scanned_at = now() WHERE company_id = $1`,
			greenLifecycle.CompanyId,
		); err != nil {
			return nil, utils.ErrorHandler(err, "update error on company_dov visited")
		}
	}

	return output, nil
}

func (s *PostgresStore) SendSfCompanyQuery(first_run bool, number_accounts int, companyname string) ([]models.JOB_SEARCH_TERM_SF, error) {

	if first_run == true {

		rows, err := s.db.Query(`select company , careers_url from SF_COMPANIES_ATHENA WHERE visited = FALSE AND mid_run = FALSE LIMIT 1;`)

		if err != nil {
			return nil, utils.ErrorHandler(err, "yep yep but no")
		}
		defer rows.Close()

		var results []models.JOB_SEARCH_TERM_SF

		for rows.Next() {

			var res models.JOB_SEARCH_TERM_SF

			rows.Scan(&res.CompanyName, &res.Workflow_id)

			if _, err := s.db.Exec(
				`UPDATE SF_COMPANIES_ATHENA SET mid_run = TRUE WHERE company = $1`, res.CompanyName); err != nil {
				return nil, utils.ErrorHandler(err, "Update error on first run in GetSearchTerms function")
			}
			log.Printf("got row: %+v", res)
			results = append(results, res)
		}
		rows.Close()
		return results, nil
	} else {
		if number_accounts != -1 { // backoff file will send -1 since they already updated table

			if _, err := s.db.Exec(
				`UPDATE SF_COMPANIES_ATHENA SET visited = TRUE, mid_run = FALSE WHERE company = $1`, companyname); err != nil {
				return nil, utils.ErrorHandler(err, "Update error on auto in GetSearchTerms function")
			}
		}

		query := "select company , careers_url from SF_COMPANIES_ATHENA WHERE visited = FALSE AND mid_run = FALSE LIMIT 1;"

		row := s.db.QueryRow(query)

		var results []models.JOB_SEARCH_TERM_SF

		var res models.JOB_SEARCH_TERM_SF

		err := row.Scan(&res.CompanyName, &res.Workflow_id)
		if err == sql.ErrNoRows {
			//at n last runs will be True for mid_run but have min count not equal to max which will return no rows
			fmt.Println("job done , waiting for remaining jobs to complete ")
			return nil, nil
		} else if err != nil {
			fmt.Println("something unexpected happened ")
			return nil, err
		} else {

			if _, err := s.db.Exec(
				`UPDATE SF_COMPANIES_ATHENA SET mid_run = TRUE WHERE company = $1`, res.CompanyName); err != nil {
				return nil, utils.ErrorHandler(err, "Update error claiming next job in GetSearchTerms function")
			}
		}
		results = append(results, res)
		return results, nil
	}
}

func (s *PostgresStore) SeekSfLifecycle(firstrun bool) ([]models.SfLifecycle, error) {

	if firstrun == true {
		_, err := s.db.Exec(`
		UPDATE COMPANY_SF SET visited = FALSE`)
		if err != nil {
			return nil, utils.ErrorHandler(err, " first run errored on db output")
		}
	}
	rows, err := s.db.Query(`
		SELECT c.company_id,
		       c.job_board_public_url,
		       array_agg(j.job_id::text) AS job_ids
		FROM company_sf c
		JOIN jobs_sf j ON j.company_id = c.company_id
		JOIN job_lifecycle_sf l ON l.job_id = j.job_id
		WHERE l.job_state = TRUE
		  AND c.visited = FALSE
		GROUP BY c.company_id, c.job_board_public_url, c.last_scanned_at
		ORDER BY c.last_scanned_at ASC NULLS FIRST
		LIMIT 1;
	`)
	if err != nil {
		return nil, utils.ErrorHandler(err, "seek jazz company query failed")
	}
	defer rows.Close()

	var output []models.SfLifecycle

	for rows.Next() {
		var res models.SfLifecycle

		if err := rows.Scan(&res.CompanyId, &res.CompanyURL, pq.Array(&res.JobIDs)); err != nil {
			return nil, utils.ErrorHandler(err, "seek work company scan failed")
		}
		output = append(output, res)

	}
	if err := rows.Err(); err != nil {
		return nil, utils.ErrorHandler(err, "seek work company rows failed")
	}
	for _, greenLifecycle := range output {
		if _, err := s.db.Exec(
			`UPDATE company_sf SET visited = TRUE, last_scanned_at = now() WHERE company_id = $1`,
			greenLifecycle.CompanyId,
		); err != nil {
			return nil, utils.ErrorHandler(err, "update error on company_dov visited")
		}
	}

	return output, nil
}

func (s *PostgresStore) SendManaCompanyQuery(first_run bool, number_accounts int, companyname string) ([]models.JOB_SEARCH_TERM_MANA, error) {

	if first_run == true {

		rows, err := s.db.Query(`select company , careers_url from MANATAL_COMPANIES_ATHENA WHERE visited = FALSE AND mid_run = FALSE LIMIT 1;`)

		if err != nil {
			return nil, utils.ErrorHandler(err, "yep yep but no")
		}
		defer rows.Close()

		var results []models.JOB_SEARCH_TERM_MANA

		for rows.Next() {

			var res models.JOB_SEARCH_TERM_MANA

			rows.Scan(&res.CompanyName, &res.Workflow_id)

			if _, err := s.db.Exec(
				`UPDATE MANATAL_COMPANIES_ATHENA SET mid_run = TRUE WHERE company = $1`, res.CompanyName); err != nil {
				return nil, utils.ErrorHandler(err, "Update error on first run in GetSearchTerms function")
			}
			log.Printf("got row: %+v", res)
			results = append(results, res)
		}
		rows.Close()
		return results, nil
	} else {
		if number_accounts != -1 { // backoff file will send -1 since they already updated table

			if _, err := s.db.Exec(
				`UPDATE MANATAL_COMPANIES_ATHENA SET visited = TRUE, mid_run = FALSE WHERE company = $1`, companyname); err != nil {
				return nil, utils.ErrorHandler(err, "Update error on auto in GetSearchTerms function")
			}
		}

		query := "select company , careers_url from MANATAL_COMPANIES_ATHENA WHERE visited = FALSE AND mid_run = FALSE LIMIT 1;"

		row := s.db.QueryRow(query)

		var results []models.JOB_SEARCH_TERM_MANA

		var res models.JOB_SEARCH_TERM_MANA

		err := row.Scan(&res.CompanyName, &res.Workflow_id)
		if err == sql.ErrNoRows {
			//at n last runs will be True for mid_run but have min count not equal to max which will return no rows
			fmt.Println("job done , waiting for remaining jobs to complete ")
			return nil, nil
		} else if err != nil {
			fmt.Println("something unexpected happened ")
			return nil, err
		} else {

			if _, err := s.db.Exec(
				`UPDATE MANATAL_COMPANIES_ATHENA SET mid_run = TRUE WHERE company = $1`, res.CompanyName); err != nil {
				return nil, utils.ErrorHandler(err, "Update error claiming next job in GetSearchTerms function")
			}
		}
		results = append(results, res)
		return results, nil
	}
}

func (s *PostgresStore) SeekManaLifecycle(firstrun bool) ([]models.ManaLifecycle, error) {

	if firstrun == true {
		_, err := s.db.Exec(`
		UPDATE COMPANY_MANA SET visited = FALSE`)
		if err != nil {
			return nil, utils.ErrorHandler(err, " first run errored on db output")
		}
	}
	rows, err := s.db.Query(`
		SELECT c.company_id,
		       c.job_board_public_url  ,
		       array_agg(j.job_id::text) AS job_ids
		FROM company_mana c
		JOIN jobs_mana j ON j.company_id = c.company_id
		JOIN job_lifecycle_mana l ON l.job_id = j.job_id
		WHERE l.job_state = TRUE
		  AND c.visited = FALSE
		GROUP BY c.company_id, c.job_board_public_url  , c.last_scanned_at
		ORDER BY c.last_scanned_at ASC NULLS FIRST
		LIMIT 1;
	`)
	if err != nil {
		return nil, utils.ErrorHandler(err, "seek jazz company query failed")
	}
	defer rows.Close()

	var output []models.ManaLifecycle

	for rows.Next() {
		var res models.ManaLifecycle

		if err := rows.Scan(&res.CompanyId, &res.CompanyURL, pq.Array(&res.JobIDs)); err != nil {
			return nil, utils.ErrorHandler(err, "seek work company scan failed")
		}
		output = append(output, res)

	}
	if err := rows.Err(); err != nil {
		return nil, utils.ErrorHandler(err, "seek work company rows failed")
	}
	for _, greenLifecycle := range output {
		if _, err := s.db.Exec(
			`UPDATE company_mana SET visited = TRUE, last_scanned_at = now() WHERE company_id = $1`,
			greenLifecycle.CompanyId,
		); err != nil {
			return nil, utils.ErrorHandler(err, "update error on company_dov visited")
		}
	}

	return output, nil
}

func (s *PostgresStore) SendIcimCompanyQuery(first_run bool, number_accounts int, companyname string) ([]models.JOB_SEARCH_TERM_ICIM, error) {

	if first_run == true {

		rows, err := s.db.Query(`select company , careers_url from ICIM_COMPANIES_ATHENA WHERE visited = FALSE AND mid_run = FALSE LIMIT 1;`)

		if err != nil {
			return nil, utils.ErrorHandler(err, "yep yep but no")
		}
		defer rows.Close()

		var results []models.JOB_SEARCH_TERM_ICIM

		for rows.Next() {

			var res models.JOB_SEARCH_TERM_ICIM

			rows.Scan(&res.CompanyName, &res.Workflow_id)

			if _, err := s.db.Exec(
				`UPDATE ICIM_COMPANIES_ATHENA SET mid_run = TRUE WHERE company = $1`, res.CompanyName); err != nil {
				return nil, utils.ErrorHandler(err, "Update error on first run in GetSearchTerms function")
			}
			log.Printf("got row: %+v", res)
			results = append(results, res)
		}
		rows.Close()
		return results, nil
	} else {
		if number_accounts != -1 { // backoff file will send -1 since they already updated table

			if _, err := s.db.Exec(
				`UPDATE ICIM_COMPANIES_ATHENA SET visited = TRUE, mid_run = FALSE WHERE company = $1`, companyname); err != nil {
				return nil, utils.ErrorHandler(err, "Update error on auto in GetSearchTerms function")
			}
		}

		query := "select company , careers_url from ICIM_COMPANIES_ATHENA WHERE visited = FALSE AND mid_run = FALSE LIMIT 1;"

		row := s.db.QueryRow(query)

		var results []models.JOB_SEARCH_TERM_ICIM

		var res models.JOB_SEARCH_TERM_ICIM

		err := row.Scan(&res.CompanyName, &res.Workflow_id)
		if err == sql.ErrNoRows {
			//at n last runs will be True for mid_run but have min count not equal to max which will return no rows
			fmt.Println("job done , waiting for remaining jobs to complete ")
			return nil, nil
		} else if err != nil {
			fmt.Println("something unexpected happened ")
			return nil, err
		} else {

			if _, err := s.db.Exec(
				`UPDATE ICIM_COMPANIES_ATHENA SET mid_run = TRUE WHERE company = $1`, res.CompanyName); err != nil {
				return nil, utils.ErrorHandler(err, "Update error claiming next job in GetSearchTerms function")
			}
		}
		results = append(results, res)
		return results, nil
	}
}

func (s *PostgresStore) SeekIcimLifecycle(firstrun bool) ([]models.IcimLifecycle, error) {

	if firstrun == true {
		_, err := s.db.Exec(`
		UPDATE COMPANY_ICIM SET visited = FALSE`)
		if err != nil {
			return nil, utils.ErrorHandler(err, " first run errored on db output")
		}
	}
	rows, err := s.db.Query(`
		SELECT c.company_id,
		       c.job_board_public_url,
		       array_agg(j.job_id::text) AS job_ids
		FROM company_icim c
		JOIN jobs_icim j ON j.company_id = c.company_id
		JOIN job_lifecycle_icim l ON l.job_id = j.job_id
		WHERE l.job_state = TRUE
		  AND c.visited = FALSE
		GROUP BY c.company_id, c.job_board_public_url, c.last_scanned_at
		ORDER BY c.last_scanned_at ASC NULLS FIRST
		LIMIT 1;
	`)
	if err != nil {
		return nil, utils.ErrorHandler(err, "seek jazz company query failed")
	}
	defer rows.Close()

	var output []models.IcimLifecycle

	for rows.Next() {
		var res models.IcimLifecycle

		if err := rows.Scan(&res.CompanyId, &res.CompanyURL, pq.Array(&res.JobIDs)); err != nil {
			return nil, utils.ErrorHandler(err, "seek work company scan failed")
		}
		output = append(output, res)

	}
	if err := rows.Err(); err != nil {
		return nil, utils.ErrorHandler(err, "seek work company rows failed")
	}
	for _, greenLifecycle := range output {
		if _, err := s.db.Exec(
			`UPDATE company_icim SET visited = TRUE, last_scanned_at = now() WHERE company_id = $1`,
			greenLifecycle.CompanyId,
		); err != nil {
			return nil, utils.ErrorHandler(err, "update error on company_dov visited")
		}
	}

	return output, nil
}
