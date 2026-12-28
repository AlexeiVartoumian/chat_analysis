package handlers

import (
	"api/auth"
	"api/models"
	"api/repository/sqlconnect"
	"api/utils"
	"bufio"
	"bytes"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"sync"
	"time"
)

type Handler struct {
	Store *sqlconnect.PostgresStore
}

func NewHandler(store *sqlconnect.PostgresStore) *Handler {
	return &Handler{Store: store}
}

func updateLambda(search_term string) error {

	cmd := exec.Command("/venv/bin/python3", "/home/ubuntu/update_search.py", search_term)

	if err := cmd.Run(); err != nil {
		return utils.ErrorHandler(err, "program did not execute")
	}
	return nil

}

func (h *Handler) SemanticSearch(w http.ResponseWriter, r *http.Request) {

	//
	if r.Method != http.MethodPost {
		http.Error(w, r.Method, http.StatusBadRequest)
		http.Error(w, "mthod not allowed", http.StatusMethodNotAllowed)
	}

	//todo sanitize input
	body, err := io.ReadAll(r.Body)

	if err != nil {
		http.Error(w, "Invalid requestr body", http.StatusBadRequest)
	}
	defer r.Body.Close()

	search_term := string(body)

	err = updateLambda(search_term)

	if err != nil {
		log.Println(err)
		http.Error(w, "Problem executing", http.StatusInternalServerError)
	}
	w.Header().Set("Content-Type", "application/json")
	response := struct {
		Status string `json:"status"`
	}{
		Status: fmt.Sprintf(" successfully sent request for %s", search_term),
	}
	json.NewEncoder(w).Encode(response)

}
func (h *Handler) CompanyUrlOnly(w http.ResponseWriter, r *http.Request) {

	CompanyLinks, err := sqlconnect.OnlyUrlOnCompanySite()

	if err != nil {
		http.Error(w, "Invalid request Body", http.StatusBadRequest)
		return
	}
	fmt.Println("here is yout data", CompanyLinks)

	response := struct {
		Status string                        `json:"status"`
		Count  int                           `json:"count"`
		Data   []sqlconnect.UrlOnCompanySite `json:"data"`
	}{
		Status: "success",
		Count:  len(CompanyLinks),
		Data:   CompanyLinks,
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// TODO make middleware function so not anyone can do
func (h *Handler) SeekExpiredRoles(w http.ResponseWriter, r *http.Request) {

	LiveRoles, err := h.Store.SeekExpired()

	if err != nil {
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}
	fmt.Println("here is your data", LiveRoles)

	payload, _ := json.Marshal(LiveRoles)
	auto := "false"
	cmd := exec.Command("python3", "/home/ubuntu/backfill.py", "live", auto)

	cmd.Stdin = bytes.NewReader(payload)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		log.Printf("backfill.py failed %v", err)
	}

}

func (h *Handler) SeekReopenedRoles(w http.ResponseWriter, r *http.Request) {

	LiveRoles, err := h.Store.SeekReopened()

	if err != nil {
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}
	fmt.Println("here is your data", LiveRoles)

	payload, _ := json.Marshal(LiveRoles)
	auto := "false"
	cmd := exec.Command("python3", "/home/ubuntu/backfill.py", "suspended", auto)

	cmd.Stdin = bytes.NewReader(payload)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		log.Printf("backfill.py failed %v", err)
	}

}

// old func
func GetLastThreeDays(w http.ResponseWriter, r *http.Request) {
	recentJobs, err := sqlconnect.LastThreeDaysJobs()

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	fmt.Println("here is yout data", recentJobs)
	response := struct {
		Status string                     `json:"status"`
		Count  int                        `json:"count"`
		Data   []sqlconnect.LastThreeDays `json:"data"`
	}{
		Status: "success",
		Count:  len(recentJobs),
		Data:   recentJobs,
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)

}

func (h *Handler) HandleQuery(w http.ResponseWriter, r *http.Request) {

	var req struct {
		Query string        `json:"query"`
		Args  []interface{} `json:"args"`
	}
	decoder := json.NewDecoder(r.Body)
	decoder.UseNumber()

	if err := decoder.Decode(&req); err != nil {
		http.Error(w, err.Error(), 400)
		return
	}
	results, cols, err := h.Store.QueryToJson(req.Query, req.Args...)

	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(sqlconnect.QueryResponse{
		Columns: cols,
		Count:   len(results),
		Rows:    results,
	})
}

// risk it
func (h *Handler) PostApiKey(w http.ResponseWriter, r *http.Request) {

	generator := auth.NewAPIKeyGenerator()
	hasher := auth.NewKeyHasher()

	db, err := sqlconnect.ConnectDb()
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	store := sqlconnect.NewPostgresStore(db)
	// Generate new key
	fullKey, keyID, err := generator.Generate()
	if err != nil {
		http.Error(w, "Failed to generate key", http.StatusInternalServerError)
		return
	}

	lordOfTheRings, sqlerrnorows := store.ThereCanBeOnlyOne()

	if lordOfTheRings == -1 {
		utils.ErrorHandler(sqlerrnorows, "arrg this function did not fully execute")
		http.Error(w, "apologies this did not work ", http.StatusBadRequest)

		return

	}
	// if lordOfTheRings != sql.ErrNoRows {
	// 	utils.ErrorHandler(lordOfTheRings, "arrg")
	// 	http.Error(w, "welcome to db dear guest :) here is your api key", http.StatusBadRequest)
	// 	// do something
	// 	return
	// }
	// Hash the key for storage
	hashedKey, err := hasher.Hash(fullKey)
	if err != nil {
		http.Error(w, "Failed to hash key", http.StatusInternalServerError)
		return
	}
	//TODO fix userid creation logic right now hardcoding
	// Create key record
	var scopecheck models.Scope
	var UserId string
	scopecheck = models.ScopeRead

	if sqlerrnorows == sql.ErrNoRows {
		scopecheck = models.ScopeAdmin
		UserId = "00000000-0000-0000-0000-000000000001"
	} else {

		UserId = fmt.Sprintf("00000000-0000-0000-0000-00000000000%s", strconv.Itoa(lordOfTheRings+1))
	}

	//TODO refactor! delete me endpoint
	if lordOfTheRings > 2 {

		http.Error(w, "maximum db users reached ! plz use this endpoint to delete your key. /deleteme", http.StatusBadRequest)
		// do something
		return
	}

	apiKey := &models.APIKey{
		KeyID:     keyID,
		HashedKey: hashedKey,
		//Name:      r.FormValue("name"),
		Name:   fmt.Sprintf("mykey_%s", strconv.Itoa(1+lordOfTheRings)),
		UserID: UserId, // temp placeholder
		//ProjectID: r.FormValue("project_id"),
		ProjectID: "00000000-0000-0000-0000-000000000002",
		Scopes:    []models.Scope{scopecheck},
		RateLimit: 1000,
		IsActive:  true,
	}

	if err := store.Create(r.Context(), apiKey); err != nil {
		log.Println("Failed to store key:", err)
		http.Error(w, "Failed to store key", http.StatusInternalServerError)
		return
	}

	// Return the full key to the user (only shown once!)
	w.Header().Set("Content-Type", "application/json")
	if sqlerrnorows == sql.ErrNoRows {

		w.Write([]byte(`{ hey you admin "api_key": "` + fullKey + `", "key_id": "` + keyID + `"}`))
	} else {

		w.Write([]byte(`{welcome to db dear guest :) here is your api key : "api_key": "` + fullKey + `", "key_id": "` + keyID + `"}`))
	}

}

func (h *Handler) InsertToDb(w http.ResponseWriter, r *http.Request) {

	SeenFileKeys, err := h.Store.GetKeys()

	if err != nil {
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	fmt.Println("here is your data", len(SeenFileKeys))

	file, err := os.Create("/home/ubuntu/keystest.txt")

	if err != nil {
		http.Error(w, "Internal server error writing file", http.StatusInternalServerError)
		return
	}
	defer file.Close()

	writer := bufio.NewWriter(file)

	for _, line := range SeenFileKeys {
		fmt.Fprintln(writer, line)
	}

	if err := writer.Flush(); err != nil {
		http.Error(w, "internal server error flushing file", http.StatusInternalServerError)
		return
	}

}

func (h *Handler) SqsBlaster(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodPost {
		http.Error(w, r.Method, http.StatusBadRequest)
		http.Error(w, "method not allowed ", http.StatusMethodNotAllowed)
	}

	body, err := io.ReadAll(r.Body)

	if err != nil {
		http.Error(w, "Invalid requestr body", http.StatusBadRequest)
	}
	defer r.Body.Close()

	first_run_and_number_accounts := string(body)
	first_run := false
	number_accounts := 0
	//TODO dont use data for identification use something else
	if strings.Contains(first_run_and_number_accounts, "first") {

		first_run = true
		number_accounts, err = strconv.Atoi(strings.Split(first_run_and_number_accounts, " ")[1])

		if err != nil {
			log.Println(err)
			http.Error(w, "Problem executing most likely data in unexpected format", http.StatusInternalServerError)
		}

	} else {
		number_accounts, err = strconv.Atoi(first_run_and_number_accounts)
		if err != nil {
			log.Println(err)
			http.Error(w, "Problem executing most likely data in unexpected format", http.StatusInternalServerError)
		}
	}

	fmt.Println(first_run_and_number_accounts)

	SearchTerms, err := h.Store.GetSearchTerms(first_run, number_accounts, "SEARCH_TERM")

	if err != nil {
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	if SearchTerms == nil {
		fmt.Println("Job Done either second last run or last run ")
		return
	}

	fmt.Println("here is your data", SearchTerms, len(SearchTerms))

	payload := SendToSqs(SearchTerms)

	w.Header().Set("Content-Type", "application/json")

	response := struct {
		Status     string `json:"status"`
		StatusCode int
	}{
		Status:     fmt.Sprintf(" Successfully blasted sqs. have a good day %d", len(payload)),
		StatusCode: 200,
	}

	json.NewEncoder(w).Encode(response)

}

func SendToSqs(SearchTerms []sqlconnect.SearchTerm) []byte {
	payload, _ := json.Marshal(SearchTerms)

	cmd := exec.Command("python3", "/home/ubuntu/sqsblaster.py")

	cmd.Stdin = bytes.NewReader(payload)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		log.Printf("sqsblaster.py failed %v", err)
	}
	return payload
}

// need three or two args . one is first run , bool . second is filetype
// eg curl -H "Authorization: Bearer mykey" http://localhost/seekAuto  -d 'first live'
func (h *Handler) SeekExpiredAuto(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodPost {
		http.Error(w, r.Method, http.StatusBadRequest)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}

	body, err := io.ReadAll(r.Body)

	first_run_and_file_type := string(body)
	fmt.Println(first_run_and_file_type)
	first_run := false
	//var filetype *string
	//TODO dont use data for identification use something else
	var roles []string

	var filetype string
	if strings.Contains(first_run_and_file_type, "first") {
		first_run = true
		filetype = strings.Split(first_run_and_file_type, " ")[1]

		if err != nil {
			log.Println(err)
			http.Error(w, "Problem executing first run data could be unexpected format", http.StatusBadRequest)
		}
		roles, err = h.Store.SeekExpiredAuto(filetype, first_run)

	} else {
		filetype = first_run_and_file_type

		roles, err = h.Store.SeekExpiredAuto(filetype, first_run)
	}

	if err != nil {
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	if roles == nil {
		fmt.Sprintf("Job Done for %s", filetype)
		return
	}
	payload, _ := json.Marshal(roles)

	auto := "true"
	cmd := exec.Command("python3", "/home/ubuntu/backfill.py", filetype, auto)

	cmd.Stdin = bytes.NewReader(payload)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		log.Printf("backfill.py failed %v", err)
	}

	response := struct {
		Status     string `json:"status"`
		StatusCode int
	}{
		Status:     fmt.Sprintf(" Successfully sent auto. have a good day %d", len(roles)),
		StatusCode: 200,
	}

	json.NewEncoder(w).Encode(response)
}

// should be expobackoff will pass fileid from lambda. for now only search term to update .
func (h *Handler) Backoff(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodPost {
		http.Error(w, r.Method, http.StatusBadRequest)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	body, err := io.ReadAll(r.Body)
	if err != nil {
		log.Println(err)
		http.Error(w, "Problem reading could be unexpected format", http.StatusBadRequest)
		return
	}

	type BackoffSearchTerms struct {
		Search_term_id int `json:"search_term_id"`
		Timestamp      int `json:"timestamp"`
	}

	// if minus 1 then we know that it came from orchestrator . in which case reset the sql search term.
	// if timestamp though then use scheduler for next call.
	var Search_term BackoffSearchTerms

	err = json.Unmarshal(body, &Search_term)
	if err != nil {
		log.Println(err)
		http.Error(w, "Problem ummarshalling json could be unexpected format", http.StatusBadRequest)
		return
	}

	err = h.Store.BackoffUpdate(Search_term.Search_term_id)

	if err != nil {
		log.Println(err)
		http.Error(w, "Problem with db update on backoff searchtermid", http.StatusBadRequest)
		return
	}

	if Search_term.Timestamp != -1 {

		//do time.dofunc
		delay := time.Until(time.Unix(int64(Search_term.Timestamp), 0))

		time.AfterFunc(delay, func() {

			search_term, err := h.Store.GetSearchTerms(false, -1, "SEARCH_TERM")
			if err != nil {
				log.Println("error getting search terms", err)
				return
			}

			if search_term == nil {
				fmt.Println("Job Done either second last run or last run ")
				return
			}

			fmt.Println("here is your data", search_term, len(search_term))

			payload := SendToSqs(search_term)

			log.Printf("successfully blasted sqs, %d items sent", len(payload))
		})
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusAccepted)
	json.NewEncoder(w).Encode(map[string]string{
		"status": "scheduled",
	})

}

// for manual runs only todo make auto
func SeekScroller(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodPost {
		http.Error(w, r.Method, http.StatusBadRequest)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}

	body, err := io.ReadAll(r.Body)

	if err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
	}
	defer r.Body.Close()

	search_term := string(body)

	cmd := exec.Command("python3", "/home/ubuntu/scroller.py", search_term)

	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		log.Printf("scroller.py failed %v", err)
	}

}

func (h *Handler) SeekCompanyDeed(w http.ResponseWriter, r *http.Request) {

	FreshCompany, err := h.Store.SeekCompanyChecker()

	if err != nil {
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	payload, _ := json.Marshal(FreshCompany)

	cmd := exec.Command("python3", "/home/ubuntu/scroller.py")

	cmd.Stdin = bytes.NewReader(payload)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		log.Printf("scroller.py failed %v", err)
	}

}

// TODO MAKE SCROOLERV2 a loop for sqlconnect.SearchTerm array
// func SendToScroller(SearchTerms []sqlconnect.SearchTerm) []byte {
func SendToScroller(SearchTerms []sqlconnect.SearchTerm) {
	//payload, _ := json.Marshal(SearchTerms)
	search_term := SearchTerms[0].Search_term
	search_term_id := strconv.Itoa(SearchTerms[0].Search_term_id)

	cmd := exec.Command("python3", "/home/ubuntu/scrollerv2.py", search_term, search_term_id)

	//cmd.Stdin = bytes.NewReader(payload)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		log.Printf("scrollerv2.py failed %v", err)
	}
	//return payload
}

// func SendToScrollersqs(SearchTerms []sqlconnect.SearchTerm) {
// 	//payload, _ := json.Marshal(SearchTerms)

// 	search_term := SearchTerms[0].Search_term
// 	search_term_id := strconv.Itoa(SearchTerms[0].Search_term_id)

// 	cmd := exec.Command("python3", "/home/ubuntu/scrollerv3.py", search_term, search_term_id)

// 	//cmd.Stdin = bytes.NewReader(payload)
// 	cmd.Stdout = os.Stdout
// 	cmd.Stderr = os.Stderr

// 	if err := cmd.Run(); err != nil {
// 		log.Printf("scrollerv3.py failed %v", err)
// 	}
// 	//return payload
// }

func SendToScrollersqs(SearchTerms []sqlconnect.SearchTerm) {
	//payload, _ := json.Marshal(SearchTerms)

	for _, term := range SearchTerms {
		search_term := term.Search_term
		search_term_id := strconv.Itoa(term.Search_term_id)
		cmd := exec.Command("python3", "/home/ubuntu/scrollerv3.py", search_term, search_term_id)

		//cmd.Stdin = bytes.NewReader(payload)
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr

		if err := cmd.Run(); err != nil {
			log.Printf("scrollerv3.py failed %v", err)
		}
		time.Sleep(3 * time.Second)
	}

	//return payload
}

// summon the elector counts! //change this to array and pass in as stdin
func SummonSpot(term sqlconnect.SearchTerm, instance_id string, firstrun string) error {

	search_term := term.Search_term
	search_term_id := strconv.Itoa(term.Search_term_id)

	if firstrun == "yes" {
		// then instance id is None
		cmd := exec.Command("python3", "/home/ubuntu/sendssm.py", "yes", search_term, search_term_id, "")

		if err := cmd.Run(); err != nil {
			return utils.ErrorHandler(err, "program did not execute")
		}

		return nil
	}
	cmd := exec.Command("python3", "/home/ubuntu/sendssm.py", "no", search_term, search_term_id, instance_id)

	if err := cmd.Run(); err != nil {
		return utils.ErrorHandler(err, "program did not execute")
	}

	return nil
}

func SummonSpotv2(SearchTerms []sqlconnect.SearchTerm, instance_id string, firstrun string, filepath string) ([]byte, error) {

	payload, _ := json.Marshal(SearchTerms)

	if firstrun == "yes" {
		// then instance id is None
		cmd := exec.Command("python3", filepath, "yes", "")
		cmd.Stdin = bytes.NewReader(payload)
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr

		if err := cmd.Run(); err != nil {
			return nil, utils.ErrorHandler(err, "program did not execute")
		}

		return payload, nil
	}
	cmd := exec.Command("python3", filepath, "no", instance_id)
	cmd.Stdin = bytes.NewReader(payload)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		return nil, utils.ErrorHandler(err, "program did not execute")
	}

	return payload, nil
}

type BlastRequest struct {
	FirstRun       bool   `json:"first_run"`
	NumberAccounts int    `json:"number_accounts"`
	InstanceID     string `json:"instance_id,omitempty"`
}

// like deed blaster but for spot
func (h *Handler) SpotDeedBlaster(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodPost {
		http.Error(w, r.Method, http.StatusBadRequest)
		http.Error(w, "method not allowed ", http.StatusMethodNotAllowed)
	}

	var req BlastRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		log.Println(err)
		http.Error(w, "Invalid Request body", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	SearchTerms, err := h.Store.GetSearchTerms(req.FirstRun, req.NumberAccounts, "SEARCH_TERM_DEED")

	if err != nil {
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	if SearchTerms == nil {
		fmt.Println("Job Done either second last run or last run ")
		return
	}

	fmt.Println("here is your data", SearchTerms, len(SearchTerms))

	//SendToScroller(SearchTerms)
	//SendToScrollersqs(SearchTerms)
	firstRunStr := "no"
	if req.FirstRun {
		firstRunStr = "yes"
	}
	// if err := SummonSpot(SearchTerms[0], req.InstanceID, firstRunStr); err != nil {
	// 	log.Println(err)
	// 	http.Error(w, "Problem summoning spot instance", http.StatusInternalServerError)
	// 	return
	// }
	payload, err := SummonSpotv2(SearchTerms, req.InstanceID, firstRunStr, "/home/ubuntu/sendssm2.py")
	if err != nil {
		log.Println(err)
		http.Error(w, "Problem summoning spot instance", http.StatusInternalServerError)
		return
	}

	fmt.Println("blasted the spot", len(payload))

	w.Header().Set("Content-Type", "application/json")

	response := struct {
		Status     string `json:"status"`
		StatusCode int
	}{
		Status:     fmt.Sprintf(" Successfully blasted summonspot. have a good day"),
		StatusCode: 200,
	}

	json.NewEncoder(w).Encode(response)
}
func (h *Handler) DeedBlaster(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodPost {
		http.Error(w, r.Method, http.StatusBadRequest)
		http.Error(w, "method not allowed ", http.StatusMethodNotAllowed)
	}

	body, err := io.ReadAll(r.Body)

	if err != nil {
		http.Error(w, "Invalid requestr body", http.StatusBadRequest)
	}
	defer r.Body.Close()

	first_run_and_number_accounts := string(body)
	first_run := false
	number_accounts := 0
	//TODO dont use data for identification use something else
	if strings.Contains(first_run_and_number_accounts, "first") {

		first_run = true
		number_accounts, err = strconv.Atoi(strings.Split(first_run_and_number_accounts, " ")[1])

		if err != nil {
			log.Println(err)
			http.Error(w, "Problem executing most likely data in unexpected format", http.StatusInternalServerError)
		}

	} else {
		number_accounts, err = strconv.Atoi(first_run_and_number_accounts)
		if err != nil {
			log.Println(err)
			http.Error(w, "Problem executing most likely data in unexpected format", http.StatusInternalServerError)
		}
	}

	fmt.Println(first_run_and_number_accounts)

	SearchTerms, err := h.Store.GetSearchTerms(first_run, number_accounts, "SEARCH_TERM_DEED")

	if err != nil {
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	if SearchTerms == nil {
		fmt.Println("Job Done either second last run or last run ")
		return
	}

	fmt.Println("here is your data", SearchTerms, len(SearchTerms))

	//SendToScroller(SearchTerms)
	SendToScrollersqs(SearchTerms)

	w.Header().Set("Content-Type", "application/json")

	response := struct {
		Status     string `json:"status"`
		StatusCode int
	}{
		Status:     fmt.Sprintf(" Successfully blasted scroller. have a good day"),
		StatusCode: 200,
	}

	json.NewEncoder(w).Encode(response)

}

func (h *Handler) SeekAutoCompany(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodPost {
		http.Error(w, r.Method, http.StatusBadRequest)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}

	var req BlastRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {

		log.Println(err)
		http.Error(w, "INvalid req body", http.StatusBadRequest)
	}
	defer r.Body.Close()

	firstRunStr := "false"
	if req.FirstRun {
		firstRunStr = "true"
	}

	if firstRunStr == "true" {

		// NumberAccounts := strconv.Itoa(req.NumberAccounts)
		for index := range req.NumberAccounts {
			fmt.Println(index)
			var CompaniesDeets, err = h.Store.GetCompanyDeets()

			if err != nil {
				log.Println(err)
				http.Error(w, "Problem reading from db could be unexpected format", http.StatusInternalServerError)
				return
			}
			if CompaniesDeets == nil {
				fmt.Println("Job Done either second last run or last run ")
				return
			}

			payload, _ := json.Marshal(CompaniesDeets)

			cmd := exec.Command("python3", "/home/ubuntu/details.py", "1", firstRunStr, "")
			cmd.Stdin = bytes.NewReader(payload)
			cmd.Stdout = os.Stdout
			cmd.Stderr = os.Stderr
			if err := cmd.Run(); err != nil {
				log.Printf("details.py failed %v", err)
			}
			time.Sleep(3 * time.Second)
			fmt.Println("blasted the spot", len(payload))
		}
	} else {
		var CompaniesDeets, err = h.Store.GetCompanyDeets()
		if err != nil {
			log.Println(err)
			http.Error(w, "Problem reading from db could be unexpected format", http.StatusInternalServerError)
			return
		}
		if CompaniesDeets == nil {
			fmt.Println("Job Done either second last run or last run ")
			return
		}
		payload, _ := json.Marshal(CompaniesDeets)
		cmd := exec.Command("python3", "/home/ubuntu/details.py", "1", firstRunStr, req.InstanceID)
		cmd.Stdin = bytes.NewReader(payload)
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		if err := cmd.Run(); err != nil {
			log.Printf("details.py failed %v", err)
		}
		fmt.Println("blasted the spot", len(payload))
	}
	//fmt.Println("blasted the spot", len(payload))

	w.Header().Set("Content-Type", "application/json")

	response := struct {
		Status     string `json:"status"`
		StatusCode int
	}{
		Status:     fmt.Sprintf(" Successfully blasted companylinks. have a good day"),
		StatusCode: 200,
	}

	json.NewEncoder(w).Encode(response)

}
func (h *Handler) RedirectIndLinkerAuto(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodPost {
		http.Error(w, r.Method, http.StatusBadRequest)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}

	var req BlastRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		log.Println(err)
		http.Error(w, "Invalid request body", http.StatusBadRequest)
	}
	defer r.Body.Close()

	//then its automatic
	var JobRedirect_DEED, err = h.Store.RedirectIndAuto(req.FirstRun)
	if err != nil {
		log.Println(err)
		http.Error(w, "Problem reading from db could be unexpected format", http.StatusInternalServerError)
		return
	}

	if JobRedirect_DEED == nil {
		return
	}
	payload, _ := json.Marshal(JobRedirect_DEED)
	numberof := strconv.Itoa(req.NumberAccounts)
	cmd := exec.Command("python3", "/home/ubuntu/redirecterauto.py", numberof, strconv.FormatBool(req.FirstRun), req.InstanceID)
	cmd.Stdin = bytes.NewReader(payload)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		log.Printf("redirectireerauto.py failed %v", err)
	}

	response := struct {
		Status     string `json:"status"`
		StatusCode int
	}{
		Status:     fmt.Sprintf(" please implement"),
		StatusCode: 200,
	}

	json.NewEncoder(w).Encode(response)

}

func (h *Handler) RedirectIndLinkerold(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodPost {
		http.Error(w, r.Method, http.StatusBadRequest)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}

	body, err := io.ReadAll(r.Body)
	if err != nil {
		log.Println(err)
		http.Error(w, "problem readinf could be unexpected format", http.StatusBadRequest)
	}

	if string(body) == "True" {
		//then its automatic

		response := struct {
			Status     string `json:"status"`
			StatusCode int
		}{
			Status:     fmt.Sprintf(" please implement"),
			StatusCode: 200,
		}

		json.NewEncoder(w).Encode(response)
	} else {

		var JobRedirect_DEED, err = h.Store.RedirectInd()

		if err != nil {
			log.Println(err)
			http.Error(w, "Problem reading from db could be unexpected format", http.StatusInternalServerError)
			return
		}

		payload, _ := json.Marshal(JobRedirect_DEED)
		auto := "false"

		cmd := exec.Command("python3", "/home/ubuntu/redirecter.py", auto)
		cmd.Stdin = bytes.NewReader(payload)
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr

		if err := cmd.Run(); err != nil {
			log.Printf("redirecter.py failed %v", err)
		}

	}

}

func (h *Handler) SeekExpiredAutoDeed(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodPost {
		http.Error(w, r.Method, http.StatusBadRequest)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}

	var req BlastRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		log.Println(err)
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	for account := range req.NumberAccounts {
		isFirstAccountOnFirstRun := req.FirstRun && account == 0

		accountRoles, err := h.Store.SeekExpiredAutoDeed(isFirstAccountOnFirstRun)
		if err != nil {
			log.Println(err)
			http.Error(w, "Internal server error", http.StatusInternalServerError)
			return
		}

		if len(accountRoles) == 0 {
			fmt.Printf("account %d: no roles, skipping\n", account)
			continue
		}

		payload, err := json.Marshal(accountRoles)
		if err != nil {
			log.Println(err)
			http.Error(w, "Internal server error", http.StatusInternalServerError)
			return
		}

		cmd := exec.Command("python3", "/home/ubuntu/deedbackfill.py",
			strconv.Itoa(account), strconv.FormatBool(req.FirstRun), req.InstanceID)
		cmd.Stdin = bytes.NewReader(payload)
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr

		if err := cmd.Run(); err != nil {
			log.Printf("deedbackfill.py failed for account %d: %v", account, err)
			http.Error(w, "Internal server error", http.StatusInternalServerError)
			return
		}

		response := struct {
			Status     string `json:"status"`
			StatusCode int
		}{
			Status: fmt.Sprintf("Successfully sent autodeed. have a nice day %d", len(accountRoles)),
		}

		json.NewEncoder(w).Encode(response)
		time.Sleep(1 * time.Second)

	}

}

func (h *Handler) SeekAshLead(w http.ResponseWriter, r *http.Request) {
	// no need to check method — mux pattern "POST /seekAshLead" already enforces this

	var req BlastRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		log.Println(err)
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	//dont expect this to be a recurring job
	JobAshLead, err := h.Store.RedirectAshLead()
	if err != nil {
		log.Println(err)
		http.Error(w, "problem reading from db, could be unexpected format", http.StatusInternalServerError)
		return
	}

	payload, err := json.Marshal(JobAshLead)
	if err != nil {
		log.Println(err)
		http.Error(w, "failed to marshal job data", http.StatusInternalServerError)
		return
	}

	numberof := strconv.Itoa(req.NumberAccounts)
	cmd := exec.Command("python3", "/home/ubuntu/ashlead.py", numberof, strconv.FormatBool(req.FirstRun), req.InstanceID)
	cmd.Stdin = bytes.NewReader(payload)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Start(); err != nil {
		log.Println(err)
		http.Error(w, "failed to start job", http.StatusInternalServerError)
		return
	}
	go func() {
		if err := cmd.Wait(); err != nil {
			log.Printf("ashlead.py (%s) exited with error: %v", req.InstanceID, err)
		}
	}()

	w.WriteHeader(http.StatusOK)
}

func (h *Handler) SeekAshCompany(w http.ResponseWriter, r *http.Request) {
	// no need to check method — mux pattern "POST /seekAshLead" already enforces this

	var req BlastRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		log.Println(err)
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	firstRunStr := "false"
	if req.FirstRun {
		firstRunStr = "true"
	} //wtf
	if firstRunStr == "true" {
		for index := range req.NumberAccounts {
			fmt.Println(index)
			var AshbCompany []models.AshCompany
			var err error
			if index == 0 {
				AshbCompany, err = h.Store.SeekAshCompany(true)
			} else {
				AshbCompany, err = h.Store.SeekAshCompany(false)
			}
			if err != nil {
				log.Println(err)
				http.Error(w, "problem reading from db, could be unexpected format", http.StatusInternalServerError)
				return
			}

			payload, err := json.Marshal(AshbCompany)
			if err != nil {
				log.Println(err)
				http.Error(w, "failed to marshal job data", http.StatusInternalServerError)
				return
			}

			numberof := strconv.Itoa(req.NumberAccounts)
			cmd := exec.Command("python3", "/home/ubuntu/ashcompany.py", numberof, strconv.FormatBool(req.FirstRun), req.InstanceID)
			cmd.Stdin = bytes.NewReader(payload)
			cmd.Stdout = os.Stdout
			cmd.Stderr = os.Stderr

			if err := cmd.Start(); err != nil {
				log.Println(err)
				http.Error(w, "failed to start job", http.StatusInternalServerError)
				return
			}
			go func() {
				if err := cmd.Wait(); err != nil {
					log.Printf("ashcompany.py (%s) exited with error: %v", req.InstanceID, err)
				}
			}()
		}
	} else {
		AshbCompany, err := h.Store.SeekAshCompany(false)
		if err != nil {
			log.Println(err)
			http.Error(w, "problem reading from db, could be unexpected format", http.StatusInternalServerError)
			return
		}
		if len(AshbCompany) == 0 {
			fmt.Println("Job Done either second last run or last run ")
			return
		}
		payload, err := json.Marshal(AshbCompany)
		if err != nil {
			log.Println(err)
			http.Error(w, "failed to marshal job data", http.StatusInternalServerError)
			return
		}

		numberof := strconv.Itoa(req.NumberAccounts)
		cmd := exec.Command("python3", "/home/ubuntu/ashcompany.py", numberof, strconv.FormatBool(req.FirstRun), req.InstanceID)
		cmd.Stdin = bytes.NewReader(payload)
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr

		if err := cmd.Start(); err != nil {
			log.Println(err)
			http.Error(w, "failed to start job", http.StatusInternalServerError)
			return
		}
		go func() {
			if err := cmd.Wait(); err != nil {
				log.Printf("ashcompany.py (%s) exited with error: %v", req.InstanceID, err)
			}
		}()
	}

	w.WriteHeader(http.StatusOK)
}

func (h *Handler) SeekGreenCompany(w http.ResponseWriter, r *http.Request) {

	var req BlastRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		log.Println(err)
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	JobsGreenCompany, err := h.Store.SeekGreenCompany()

	if err != nil {
		log.Println(err)
		http.Error(w, "problem reading from db could be unexpected format", http.StatusInternalServerError)
	}

	payload, err := json.Marshal(JobsGreenCompany)
	if err != nil {
		log.Println(err)
		http.Error(w, "failed to marshal job data", http.StatusInternalServerError)
		return
	}
	numberof := strconv.Itoa(req.NumberAccounts)
	cmd := exec.Command("python3", "/home/ubuntu/greenbycompany.py", numberof, strconv.FormatBool(req.FirstRun), req.InstanceID)
	cmd.Stdin = bytes.NewReader(payload)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Start(); err != nil {
		log.Println(err)
		http.Error(w, "failed to start job", http.StatusInternalServerError)
		return
	}
	go func() {
		if err := cmd.Wait(); err != nil {
			log.Printf("greenbycompany.py (%s) exited with error: %v", req.InstanceID, err)
		}
	}()

	w.WriteHeader(http.StatusOK)
}

func (h *Handler) SeekGreenLead(w http.ResponseWriter, r *http.Request) {
	// no need to check method — mux pattern "POST /seekAshLead" already enforces this

	var req BlastRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		log.Println(err)
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	//dont expect this to be a recurring job

	JobAshLead, err := h.Store.RedirectGreenLead()
	if err != nil {
		log.Println(err)
		http.Error(w, "problem reading from db, could be unexpected format", http.StatusInternalServerError)
		return
	}

	payload, err := json.Marshal(JobAshLead)
	if err != nil {
		log.Println(err)
		http.Error(w, "failed to marshal job data", http.StatusInternalServerError)
		return
	}

	numberof := strconv.Itoa(req.NumberAccounts)
	cmd := exec.Command("python3", "/home/ubuntu/greenlead.py", numberof, strconv.FormatBool(req.FirstRun), req.InstanceID)
	cmd.Stdin = bytes.NewReader(payload)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Start(); err != nil {
		log.Println(err)
		http.Error(w, "failed to start job", http.StatusInternalServerError)
		return
	}
	go func() {
		if err := cmd.Wait(); err != nil {
			log.Printf("greenlead.py (%s) exited with error: %v", req.InstanceID, err)
		}
	}()

	w.WriteHeader(http.StatusOK)
}

func (h *Handler) SeekGreenLeadLink(w http.ResponseWriter, r *http.Request) {
	// no need to check method — mux pattern "POST /seekAshLead" already enforces this

	var req BlastRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		log.Println(err)
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	//dont expect this to be a recurring job

	JobAshLead, err := h.Store.RedirectLinkGreen()
	if err != nil {
		log.Println(err)
		http.Error(w, "problem reading from db, could be unexpected format", http.StatusInternalServerError)
		return
	}

	payload, err := json.Marshal(JobAshLead)
	if err != nil {
		log.Println(err)
		http.Error(w, "failed to marshal job data", http.StatusInternalServerError)
		return
	}

	numberof := strconv.Itoa(req.NumberAccounts)
	cmd := exec.Command("python3", "/home/ubuntu/greenlead.py", numberof, strconv.FormatBool(req.FirstRun), req.InstanceID)
	cmd.Stdin = bytes.NewReader(payload)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Start(); err != nil {
		log.Println(err)
		http.Error(w, "failed to start job", http.StatusInternalServerError)
		return
	}
	go func() {
		if err := cmd.Wait(); err != nil {
			log.Printf("greenlead.py (%s) exited with error: %v", req.InstanceID, err)
		}
	}()

	w.WriteHeader(http.StatusOK)
}

func (h *Handler) SeekAshLeadLink(w http.ResponseWriter, r *http.Request) {
	// no need to check method — mux pattern "POST /seekAshLead" already enforces this

	var req BlastRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		log.Println(err)
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	//dont expect this to be a recurring job
	JobAshLead, err := h.Store.RedirectLinkAsh()
	if err != nil {
		log.Println(err)
		http.Error(w, "problem reading from db, could be unexpected format", http.StatusInternalServerError)
		return
	}

	payload, err := json.Marshal(JobAshLead)
	if err != nil {
		log.Println(err)
		http.Error(w, "failed to marshal job data", http.StatusInternalServerError)
		return
	}

	numberof := strconv.Itoa(req.NumberAccounts)
	cmd := exec.Command("python3", "/home/ubuntu/ashlead.py", numberof, strconv.FormatBool(req.FirstRun), req.InstanceID)
	cmd.Stdin = bytes.NewReader(payload)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Start(); err != nil {
		log.Println(err)
		http.Error(w, "failed to start job", http.StatusInternalServerError)
		return

	}
	go func() {
		if err := cmd.Wait(); err != nil {
			log.Printf("ashlead.py (%s) exited with error: %v", req.InstanceID, err)
		}
	}()

	w.WriteHeader(http.StatusOK)
}

func (h *Handler) SeekGreenJd(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodPost {
		http.Error(w, r.Method, http.StatusBadRequest)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}

	var req BlastRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {

		log.Println(err)
		http.Error(w, "INvalid req body", http.StatusBadRequest)
	}
	defer r.Body.Close()
	firstRunStr := "false"
	if req.FirstRun {
		firstRunStr = "true"
	}

	if firstRunStr == "true" {
		for index := range req.NumberAccounts {
			fmt.Println(index)
			MissingJd, err := h.Store.SeekGreenJdChecker()

			if err != nil {
				http.Error(w, "Internal server error", http.StatusInternalServerError)
				return
			}
			payload, _ := json.Marshal(MissingJd)

			cmd := exec.Command("python3", "/home/ubuntu/seekgreenjd.py", "1", firstRunStr, "")
			cmd.Stdin = bytes.NewReader(payload)
			cmd.Stdout = os.Stdout
			cmd.Stderr = os.Stderr

			if err := cmd.Run(); err != nil {
				log.Printf("details.py failed %v", err)

			}
			time.Sleep(3 * time.Second)
			fmt.Println("blasted the spot", len(payload))
		}
	} else {
		MissingJd, err := h.Store.SeekGreenJdChecker()

		if err != nil {
			http.Error(w, "Internal server error", http.StatusInternalServerError)
			return
		}
		payload, _ := json.Marshal(MissingJd)

		cmd := exec.Command("python3", "/home/ubuntu/seekgreenjd.py", "1", firstRunStr, req.InstanceID)
		cmd.Stdin = bytes.NewReader(payload)
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		if err := cmd.Run(); err != nil {
			log.Printf("details.py failed %v", err)
		}

	}
	w.Header().Set("Content-Type", "application/json")

	response := struct {
		Status     string `json:"status"`
		StatusCode int
	}{
		Status:     fmt.Sprintf(" Successfully blasted jds. have a good day"),
		StatusCode: 200,
	}

	json.NewEncoder(w).Encode(response)

}

func (h *Handler) SeekAshJd(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodPost {
		http.Error(w, r.Method, http.StatusBadRequest)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}

	var req BlastRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {

		log.Println(err)
		http.Error(w, "INvalid req body", http.StatusBadRequest)
	}
	defer r.Body.Close()
	firstRunStr := "false"
	if req.FirstRun {
		firstRunStr = "true"
	}

	if firstRunStr == "true" {
		for index := range req.NumberAccounts {
			fmt.Println(index)
			MissingJd, err := h.Store.SeekAshJdChecker()

			if err != nil {
				http.Error(w, "Internal server error", http.StatusInternalServerError)
				return
			}
			payload, _ := json.Marshal(MissingJd)

			cmd := exec.Command("python3", "/home/ubuntu/seekashjd.py", "1", firstRunStr, "")
			cmd.Stdin = bytes.NewReader(payload)
			cmd.Stdout = os.Stdout
			cmd.Stderr = os.Stderr

			if err := cmd.Run(); err != nil {
				log.Printf("details.py failed %v", err)

			}
			time.Sleep(3 * time.Second)
			fmt.Println("blasted the spot", len(payload))
		}
	} else {
		MissingJd, err := h.Store.SeekAshJdChecker()

		if err != nil {
			http.Error(w, "Internal server error", http.StatusInternalServerError)
			return
		}
		payload, _ := json.Marshal(MissingJd)

		cmd := exec.Command("python3", "/home/ubuntu/seekashjd.py", "1", firstRunStr, req.InstanceID)
		cmd.Stdin = bytes.NewReader(payload)
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		if err := cmd.Run(); err != nil {
			log.Printf("details.py failed %v", err)
		}

	}
	w.Header().Set("Content-Type", "application/json")

	response := struct {
		Status     string `json:"status"`
		StatusCode int
	}{
		Status:     fmt.Sprintf(" Successfully blasted jds. have a good day"),
		StatusCode: 200,
	}

	json.NewEncoder(w).Encode(response)

}

func (h *Handler) SeekDeedJd(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodPost {
		http.Error(w, r.Method, http.StatusBadRequest)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}

	var req BlastRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {

		log.Println(err)
		http.Error(w, "INvalid req body", http.StatusBadRequest)
	}
	defer r.Body.Close()
	firstRunStr := "false"
	if req.FirstRun {
		firstRunStr = "true"
	}

	if firstRunStr == "true" {
		for index := range req.NumberAccounts {
			fmt.Println(index)
			MissingJd, err := h.Store.SeekDeedJdChecker()

			if err != nil {
				http.Error(w, "Internal server error", http.StatusInternalServerError)
				return
			}
			payload, _ := json.Marshal(MissingJd)

			cmd := exec.Command("python3", "/home/ubuntu/seekdeedjd.py", "1", firstRunStr, "")
			cmd.Stdin = bytes.NewReader(payload)
			cmd.Stdout = os.Stdout
			cmd.Stderr = os.Stderr

			if err := cmd.Run(); err != nil {
				log.Printf("details.py failed %v", err)

			}
			time.Sleep(3 * time.Second)
			fmt.Println("blasted the spot", len(payload))
		}
	} else {
		MissingJd, err := h.Store.SeekDeedJdChecker()

		if err != nil {
			http.Error(w, "Internal server error", http.StatusInternalServerError)
			return
		}
		payload, _ := json.Marshal(MissingJd)

		cmd := exec.Command("python3", "/home/ubuntu/seekdeedjd.py", "1", firstRunStr, req.InstanceID)
		cmd.Stdin = bytes.NewReader(payload)
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		if err := cmd.Run(); err != nil {
			log.Printf("details.py failed %v", err)
		}

	}
	w.Header().Set("Content-Type", "application/json")

	response := struct {
		Status     string `json:"status"`
		StatusCode int
	}{
		Status:     fmt.Sprintf(" Successfully blasted jds. have a good day"),
		StatusCode: 200,
	}

	json.NewEncoder(w).Encode(response)

}

func (h *Handler) SendWorkweekJd(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodPost {
		http.Error(w, r.Method, http.StatusBadRequest)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}

	var req BlastRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {

		log.Println(err)
		http.Error(w, "INvalid req body", http.StatusBadRequest)
	}
	defer r.Body.Close()
	firstRunStr := "false"
	if req.FirstRun {
		firstRunStr = "true"
	}

	if firstRunStr == "true" {
		for index := range req.NumberAccounts {
			fmt.Println(index)
			MissingJd, err := h.Store.SeekWorkJdChecker(true)

			if err != nil {
				http.Error(w, "Internal server error", http.StatusInternalServerError)
				return
			}
			payload, _ := json.Marshal(MissingJd)

			cmd := exec.Command("python3", "/home/ubuntu/seekworkjd.py", "1", firstRunStr, "")
			cmd.Stdin = bytes.NewReader(payload)
			cmd.Stdout = os.Stdout
			cmd.Stderr = os.Stderr

			if err := cmd.Run(); err != nil {
				log.Printf("details.py failed %v", err)

			}
			time.Sleep(3 * time.Second)
			fmt.Println("blasted the spot", len(payload))
		}
	} else {
		MissingJd, err := h.Store.SeekWorkJdChecker(false)

		if err != nil {
			http.Error(w, "Internal server error", http.StatusInternalServerError)
			return
		}
		payload, _ := json.Marshal(MissingJd)

		cmd := exec.Command("python3", "/home/ubuntu/seekworkjd.py", "1", firstRunStr, req.InstanceID)
		cmd.Stdin = bytes.NewReader(payload)
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		if err := cmd.Run(); err != nil {
			log.Printf("details.py failed %v", err)
		}

	}
	w.Header().Set("Content-Type", "application/json")

	response := struct {
		Status     string `json:"status"`
		StatusCode int
	}{
		Status:     fmt.Sprintf(" Successfully blasted jds. have a good day"),
		StatusCode: 200,
	}

	json.NewEncoder(w).Encode(response)

}
func (h *Handler) SendWorkweek(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodPost {
		http.Error(w, r.Method, http.StatusBadRequest)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}

	var req BlastRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {

		log.Println(err)
		http.Error(w, "INvalid req body", http.StatusBadRequest)
	}
	defer r.Body.Close()
	firstRunStr := "false"
	if req.FirstRun {
		firstRunStr = "true"
	}

	if firstRunStr == "true" {
		for index := range req.NumberAccounts {
			fmt.Println(index)
			Urls, err := h.Store.SendWorkweek(req.FirstRun, req.NumberAccounts, req.InstanceID)

			if err != nil {
				http.Error(w, "Internal server error", http.StatusInternalServerError)
				return
			}
			payload, _ := json.Marshal(Urls)

			cmd := exec.Command("python3", "/home/ubuntu/sendworkweek.py", "1", firstRunStr, "")
			cmd.Stdin = bytes.NewReader(payload)
			cmd.Stdout = os.Stdout
			cmd.Stderr = os.Stderr

			if err := cmd.Run(); err != nil {
				log.Printf("details.py failed %v", err)

			}
			time.Sleep(3 * time.Second)
			fmt.Println("blasted the spot", len(payload))
		}
	} else {
		Urls, err := h.Store.SendWorkweek(req.FirstRun, req.NumberAccounts, req.InstanceID)

		if err != nil {
			http.Error(w, "Internal server error", http.StatusInternalServerError)
			return
		}
		payload, _ := json.Marshal(Urls)

		cmd := exec.Command("python3", "/home/ubuntu/sendworkweek.py", "1", firstRunStr, req.InstanceID)
		cmd.Stdin = bytes.NewReader(payload)
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		if err := cmd.Run(); err != nil {
			log.Printf("details.py failed %v", err)
		}

	}
	w.Header().Set("Content-Type", "application/json")

	response := struct {
		Status     string `json:"status"`
		StatusCode int
	}{
		Status:     fmt.Sprintf(" Successfully blasted jds. have a good day"),
		StatusCode: 200,
	}

	json.NewEncoder(w).Encode(response)

}

func (h *Handler) SendLev(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodPost {
		http.Error(w, r.Method, http.StatusBadRequest)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}

	var req BlastRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {

		log.Println(err)
		http.Error(w, "INvalid req body", http.StatusBadRequest)
	}
	defer r.Body.Close()
	firstRunStr := "false"
	if req.FirstRun {
		firstRunStr = "true"
	}

	if firstRunStr == "true" {

		Urls, err := h.Store.SendLevQuery(req.FirstRun, req.NumberAccounts, req.InstanceID)

		if err != nil {
			http.Error(w, "Internal server error", http.StatusInternalServerError)
			return
		}
		payload, _ := json.Marshal(Urls)

		cmd := exec.Command("python3", "/home/ubuntu/levblaster.py")
		cmd.Stdin = bytes.NewReader(payload)
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr

		if err := cmd.Run(); err != nil {
			log.Printf("details.py failed %v", err)

		}
		time.Sleep(3 * time.Second)
		fmt.Println("blasted the spot", len(payload))

	} else {
		//todo convert at send time to integer
		Urls, err := h.Store.SendLevQuery(req.FirstRun, req.NumberAccounts, req.InstanceID)

		if err != nil {
			http.Error(w, "Internal server error", http.StatusInternalServerError)
			return
		}
		payload, _ := json.Marshal(Urls)

		cmd := exec.Command("python3", "/home/ubuntu/levblaster.py")
		cmd.Stdin = bytes.NewReader(payload)
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		if err := cmd.Run(); err != nil {
			log.Printf("details.py failed %v", err)
		}

	}
	w.Header().Set("Content-Type", "application/json")

	response := struct {
		Status     string `json:"status"`
		StatusCode int
	}{
		Status:     fmt.Sprintf(" Successfully blasted jds. have a good day"),
		StatusCode: 200,
	}

	json.NewEncoder(w).Encode(response)

}

func (h *Handler) SendlevCompany(w http.ResponseWriter, r *http.Request) {
	// no need to check method — mux pattern "POST /seekAshLead" already enforces this

	var req BlastRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		log.Println(err)
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	firstRunStr := "false"
	if req.FirstRun {
		firstRunStr = "true"
	}
	if firstRunStr == "true" {
		for index := range req.NumberAccounts {
			fmt.Println(index)
			var JobAshCompany []models.LevCompany
			var err error
			if index == 0 {
				JobAshCompany, err = h.Store.SeekLevCompany(true)
			}
			JobAshCompany, err = h.Store.SeekLevCompany(false)
			if err != nil {
				log.Println(err)
				http.Error(w, "problem reading from db, could be unexpected format", http.StatusInternalServerError)
				return
			}

			payload, err := json.Marshal(JobAshCompany)
			if err != nil {
				log.Println(err)
				http.Error(w, "failed to marshal job data", http.StatusInternalServerError)
				return
			}

			cmd := exec.Command("python3", "/home/ubuntu/levcompany.py")
			cmd.Stdin = bytes.NewReader(payload)
			cmd.Stdout = os.Stdout
			cmd.Stderr = os.Stderr

			if err := cmd.Start(); err != nil {
				log.Println(err)
				http.Error(w, "failed to start job", http.StatusInternalServerError)
				return
			}
			go func() {
				if err := cmd.Wait(); err != nil {
					log.Printf("levcompany.py (%s) exited with error: %v", req.InstanceID, err)
				}
			}()
			time.Sleep(3 * time.Second)
			fmt.Println("blasted the spot", len(payload))
		}
	} else {
		JobAshCompany, err := h.Store.SeekLevCompany(false)
		if err != nil {
			log.Println(err)
			http.Error(w, "problem reading from db, could be unexpected format", http.StatusInternalServerError)
			return
		}
		if len(JobAshCompany) == 0 {
			fmt.Println("Job Done either second last run or last run ")
			return
		}
		payload, err := json.Marshal(JobAshCompany)
		if err != nil {
			log.Println(err)
			http.Error(w, "failed to marshal job data", http.StatusInternalServerError)
			return
		}

		cmd := exec.Command("python3", "/home/ubuntu/levcompany.py")
		cmd.Stdin = bytes.NewReader(payload)
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr

		if err := cmd.Start(); err != nil {
			log.Println(err)
			http.Error(w, "failed to start job", http.StatusInternalServerError)
			return
		}
		go func() {
			if err := cmd.Wait(); err != nil {
				log.Printf("levcompany.py (%s) exited with error: %v", req.InstanceID, err)
			}
		}()
	}
	w.Header().Set("Content-Type", "application/json")

	response := struct {
		Status     string `json:"status"`
		StatusCode int
	}{
		Status:     fmt.Sprintf(" Successfully blasted levcompany. have a good day"),
		StatusCode: 200,
	}

	json.NewEncoder(w).Encode(response)
}

func (h *Handler) SendGreenLifecycle(w http.ResponseWriter, r *http.Request) {
	// no need to check method — mux pattern "POST /seekAshLead" already enforces this

	var req BlastRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		log.Println(err)
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	firstRunStr := "false"
	if req.FirstRun {
		firstRunStr = "true"
	} //wtf
	if firstRunStr == "true" {
		for index := range req.NumberAccounts {
			fmt.Println(index)
			var JobAshCompany []models.GreenLifecycle
			var err error
			if index == 0 {
				JobAshCompany, err = h.Store.SeekGreenLifecycle(true)
			}
			JobAshCompany, err = h.Store.SeekGreenLifecycle(false)
			if err != nil {
				log.Println(err)
				http.Error(w, "problem reading from db, could be unexpected format", http.StatusInternalServerError)
				return
			}

			payload, err := json.Marshal(JobAshCompany)
			if err != nil {
				log.Println(err)
				http.Error(w, "failed to marshal job data", http.StatusInternalServerError)
				return
			}

			numberof := strconv.Itoa(req.NumberAccounts)
			cmd := exec.Command("python3", "/home/ubuntu/greenlifecycle.py", numberof, strconv.FormatBool(req.FirstRun), req.InstanceID)
			cmd.Stdin = bytes.NewReader(payload)
			cmd.Stdout = os.Stdout
			cmd.Stderr = os.Stderr

			if err := cmd.Start(); err != nil {
				log.Println(err)
				http.Error(w, "failed to start job", http.StatusInternalServerError)
				return
			}
			go func() {
				if err := cmd.Wait(); err != nil {
					log.Printf("greenlifecycle.py (%s) exited with error: %v", req.InstanceID, err)
				}
			}()
		}
	} else {
		JobAshCompany, err := h.Store.SeekGreenLifecycle(false)
		if err != nil {
			log.Println(err)
			http.Error(w, "problem reading from db, could be unexpected format", http.StatusInternalServerError)
			return
		}
		if len(JobAshCompany) == 0 {
			fmt.Println("Job Done either second last run or last run ")
			return
		}
		payload, err := json.Marshal(JobAshCompany)
		if err != nil {
			log.Println(err)
			http.Error(w, "failed to marshal job data", http.StatusInternalServerError)
			return
		}

		numberof := strconv.Itoa(req.NumberAccounts)
		cmd := exec.Command("python3", "/home/ubuntu/greenlifecycle.py", numberof, strconv.FormatBool(req.FirstRun), req.InstanceID)
		cmd.Stdin = bytes.NewReader(payload)
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr

		if err := cmd.Start(); err != nil {
			log.Println(err)
			http.Error(w, "failed to start job", http.StatusInternalServerError)
			return
		}
		go func() {
			if err := cmd.Wait(); err != nil {
				log.Printf("greenlifecycle.py (%s) exited with error: %v", req.InstanceID, err)
			}
		}()
	}

	w.WriteHeader(http.StatusOK)
}

func (h *Handler) SeekGreen(w http.ResponseWriter, r *http.Request) {
	// no need to check method — mux pattern "POST /seekAshLead" already enforces this

	var req BlastRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		log.Println(err)
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	firstRunStr := "false"
	if req.FirstRun {
		firstRunStr = "true"
	} //wtf
	if firstRunStr == "true" {
		for index := range req.NumberAccounts {
			fmt.Println(index)
			var JobAshCompany []models.JOB_SEARCH_TERM_GREEN
			var err error

			JobAshCompany, err = h.Store.SendGreenCompanyQuery(req.FirstRun, req.NumberAccounts, req.InstanceID)

			if err != nil {
				log.Println(err)
				http.Error(w, "problem reading from db, could be unexpected format", http.StatusInternalServerError)
				return
			}

			payload, err := json.Marshal(JobAshCompany)
			if err != nil {
				log.Println(err)
				http.Error(w, "failed to marshal job data", http.StatusInternalServerError)
				return
			}

			numberof := strconv.Itoa(req.NumberAccounts)
			cmd := exec.Command("python3", "/home/ubuntu/sendgreen.py", numberof, strconv.FormatBool(req.FirstRun), req.InstanceID)
			cmd.Stdin = bytes.NewReader(payload)
			cmd.Stdout = os.Stdout
			cmd.Stderr = os.Stderr

			if err := cmd.Start(); err != nil {
				log.Println(err)
				http.Error(w, "failed to start job", http.StatusInternalServerError)
				return
			}
			go func() {
				if err := cmd.Wait(); err != nil {
					log.Printf("sendgreen.py (%s) exited with error: %v", req.InstanceID, err)
				}
			}()
		}
	} else {
		JobAshCompany, err := h.Store.SendGreenCompanyQuery(req.FirstRun, req.NumberAccounts, req.InstanceID)
		if err != nil {
			log.Println(err)
			http.Error(w, "problem reading from db, could be unexpected format", http.StatusInternalServerError)
			return
		}
		if len(JobAshCompany) == 0 {
			fmt.Println("Job Done either second last run or last run ")
			return
		}
		payload, err := json.Marshal(JobAshCompany)
		if err != nil {
			log.Println(err)
			http.Error(w, "failed to marshal job data", http.StatusInternalServerError)
			return
		}

		numberof := strconv.Itoa(req.NumberAccounts)
		cmd := exec.Command("python3", "/home/ubuntu/sendgreen.py", numberof, strconv.FormatBool(req.FirstRun), req.InstanceID)
		cmd.Stdin = bytes.NewReader(payload)
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr

		if err := cmd.Start(); err != nil {
			log.Println(err)
			http.Error(w, "failed to start job", http.StatusInternalServerError)
			return
		}
		go func() {
			if err := cmd.Wait(); err != nil {
				log.Printf("sendgreen.py (%s) exited with error: %v", req.InstanceID, err)
			}
		}()
	}

	w.WriteHeader(http.StatusOK)
}

func (h *Handler) SeekAsh(w http.ResponseWriter, r *http.Request) {
	// no need to check method — mux pattern "POST /seekAshLead" already enforces this

	var req BlastRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		log.Println(err)
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	firstRunStr := "false"
	if req.FirstRun {
		firstRunStr = "true"
	} //wtf
	if firstRunStr == "true" {
		for index := range req.NumberAccounts {
			fmt.Println(index)
			var JobAshCompany []models.JOB_SEARCH_TERM_ASH
			var err error

			JobAshCompany, err = h.Store.SendAshCompanyQuery(req.FirstRun, req.NumberAccounts, req.InstanceID)

			if err != nil {
				log.Println(err)
				http.Error(w, "problem reading from db, could be unexpected format", http.StatusInternalServerError)
				return
			}

			payload, err := json.Marshal(JobAshCompany)
			if err != nil {
				log.Println(err)
				http.Error(w, "failed to marshal job data", http.StatusInternalServerError)
				return
			}

			numberof := strconv.Itoa(req.NumberAccounts)
			cmd := exec.Command("python3", "/home/ubuntu/sendash.py", numberof, strconv.FormatBool(req.FirstRun), req.InstanceID)
			cmd.Stdin = bytes.NewReader(payload)
			cmd.Stdout = os.Stdout
			cmd.Stderr = os.Stderr

			if err := cmd.Start(); err != nil {
				log.Println(err)
				http.Error(w, "failed to start job", http.StatusInternalServerError)
				return
			}
			go func() {
				if err := cmd.Wait(); err != nil {
					log.Printf("sendash.py (%s) exited with error: %v", req.InstanceID, err)
				}
			}()
		}
	} else {
		JobAshCompany, err := h.Store.SendAshCompanyQuery(req.FirstRun, req.NumberAccounts, req.InstanceID)
		if err != nil {
			log.Println(err)
			http.Error(w, "problem reading from db, could be unexpected format", http.StatusInternalServerError)
			return
		}
		if len(JobAshCompany) == 0 {
			fmt.Println("Job Done either second last run or last run ")
			return
		}
		payload, err := json.Marshal(JobAshCompany)
		if err != nil {
			log.Println(err)
			http.Error(w, "failed to marshal job data", http.StatusInternalServerError)
			return
		}

		numberof := strconv.Itoa(req.NumberAccounts)
		cmd := exec.Command("python3", "/home/ubuntu/sendash.py", numberof, strconv.FormatBool(req.FirstRun), req.InstanceID)
		cmd.Stdin = bytes.NewReader(payload)
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr

		if err := cmd.Start(); err != nil {
			log.Println(err)
			http.Error(w, "failed to start job", http.StatusInternalServerError)
			return
		}
		go func() {
			if err := cmd.Wait(); err != nil {
				log.Printf("sendash.py (%s) exited with error: %v", req.InstanceID, err)
			}
		}()
	}

	w.WriteHeader(http.StatusOK)
}

func (h *Handler) SendWorkLifecycle(w http.ResponseWriter, r *http.Request) {
	// no need to check method — mux pattern "POST /seekAshLead" already enforces this

	var req BlastRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		log.Println(err)
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	firstRunStr := "false"
	if req.FirstRun {
		firstRunStr = "true"
	} //wtf
	if firstRunStr == "true" {
		for index := range req.NumberAccounts {
			fmt.Println(index)
			var JobAshCompany []models.WorkLifecycle
			var err error
			if index == 0 {
				JobAshCompany, err = h.Store.SeekWorkLifecycle(true)
			} else {
				JobAshCompany, err = h.Store.SeekWorkLifecycle(false)
			}

			if err != nil {
				log.Println(err)
				http.Error(w, "problem reading from db, could be unexpected format", http.StatusInternalServerError)
				return
			}

			payload, err := json.Marshal(JobAshCompany)
			if err != nil {
				log.Println(err)
				http.Error(w, "failed to marshal job data", http.StatusInternalServerError)
				return
			}

			numberof := strconv.Itoa(req.NumberAccounts)
			cmd := exec.Command("python3", "/home/ubuntu/worklifecycle.py", numberof, strconv.FormatBool(req.FirstRun), req.InstanceID)
			cmd.Stdin = bytes.NewReader(payload)
			cmd.Stdout = os.Stdout
			cmd.Stderr = os.Stderr

			if err := cmd.Start(); err != nil {
				log.Println(err)
				http.Error(w, "failed to start job", http.StatusInternalServerError)
				return
			}
			go func() {
				if err := cmd.Wait(); err != nil {
					log.Printf("worklifecycle.py (%s) exited with error: %v", req.InstanceID, err)
				}
			}()
		}
	} else {
		JobAshCompany, err := h.Store.SeekWorkLifecycle(false)
		if err != nil {
			log.Println(err)
			http.Error(w, "problem reading from db, could be unexpected format", http.StatusInternalServerError)
			return
		}
		if len(JobAshCompany) == 0 {
			fmt.Println("Job Done either second last run or last run ")
			return
		}
		payload, err := json.Marshal(JobAshCompany)
		if err != nil {
			log.Println(err)
			http.Error(w, "failed to marshal job data", http.StatusInternalServerError)
			return
		}

		numberof := strconv.Itoa(req.NumberAccounts)
		cmd := exec.Command("python3", "/home/ubuntu/worklifecycle.py", numberof, strconv.FormatBool(req.FirstRun), req.InstanceID)
		cmd.Stdin = bytes.NewReader(payload)
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr

		if err := cmd.Start(); err != nil {
			log.Println(err)
			http.Error(w, "failed to start job", http.StatusInternalServerError)
			return
		}
		go func() {
			if err := cmd.Wait(); err != nil {
				log.Printf("workflifecycle.py (%s) exited with error: %v", req.InstanceID, err)
			}
		}()
	}

	w.WriteHeader(http.StatusOK)
}

func (h *Handler) SendOrac(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodPost {
		http.Error(w, r.Method, http.StatusBadRequest)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}

	var req BlastRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {

		log.Println(err)
		http.Error(w, "INvalid req body", http.StatusBadRequest)
	}
	defer r.Body.Close()
	firstRunStr := "false"
	if req.FirstRun {
		firstRunStr = "true"
	}

	if firstRunStr == "true" {
		for index := range req.NumberAccounts {
			fmt.Println(index)
			Urls, err := h.Store.SendOracQuery(req.FirstRun, req.NumberAccounts, req.InstanceID)

			if err != nil {
				http.Error(w, "Internal server error", http.StatusInternalServerError)
				return
			}
			payload, _ := json.Marshal(Urls)

			cmd := exec.Command("python3", "/home/ubuntu/sendorac.py", "1", firstRunStr, "")
			cmd.Stdin = bytes.NewReader(payload)
			cmd.Stdout = os.Stdout
			cmd.Stderr = os.Stderr

			if err := cmd.Run(); err != nil {
				log.Printf("details.py failed %v", err)

			}
			time.Sleep(3 * time.Second)
			fmt.Println("blasted the spot", len(payload))
		}
	} else {
		Urls, err := h.Store.SendOracQuery(req.FirstRun, req.NumberAccounts, req.InstanceID)

		if err != nil {
			http.Error(w, "Internal server error", http.StatusInternalServerError)
			return
		}
		payload, _ := json.Marshal(Urls)

		cmd := exec.Command("python3", "/home/ubuntu/sendorac.py", "1", firstRunStr, req.InstanceID)
		cmd.Stdin = bytes.NewReader(payload)
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		if err := cmd.Run(); err != nil {
			log.Printf("details.py failed %v", err)
		}

	}
	w.Header().Set("Content-Type", "application/json")

	response := struct {
		Status     string `json:"status"`
		StatusCode int
	}{
		Status:     fmt.Sprintf(" Successfully blasted jds. have a good day"),
		StatusCode: 200,
	}

	json.NewEncoder(w).Encode(response)

}

func oracScript(instanceID string) string {
	switch instanceID {
	case "gcp":
		return "/home/ubuntu/sendoracgcp.py"
	case "oci", "orac":
		return "/home/ubuntu/sendoracoci.py"
	case "azure":
		return "/home/ubuntu/sendoracazure.py"
	default:
		return "/home/ubuntu/sendorac.py"
	}
}

func oracFinalScript(instanceID string) string {
	if p := oracScript(instanceID); p != "/home/ubuntu/sendorac.py" {
		return p
	}
	return "/home/ubuntu/sendoracgcp.py"
}

func (h *Handler) SendOracLifecycle(w http.ResponseWriter, r *http.Request) {
	// no need to check method — mux pattern "POST /seekAshLead" already enforces this

	var req BlastRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		log.Println(err)
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	if req.FirstRun {
		for index := range req.NumberAccounts {
			fmt.Println(index)
			var JobOracCompany []models.OracLifecycle
			var err error
			if index == 0 {
				JobOracCompany, err = h.Store.SeekOracLifecycle(true, req.InstanceID)
			} else {
				JobOracCompany, err = h.Store.SeekOracLifecycle(false, req.InstanceID)
			}
			if err != nil {
				log.Println(err)
				http.Error(w, "problem reading from db, could be unexpected format", http.StatusInternalServerError)
				return
			}

			payload, err := json.Marshal(JobOracCompany)
			if err != nil {
				log.Println(err)
				http.Error(w, "failed to marshal job data", http.StatusInternalServerError)
				return
			}
			if err := runSendScript(oracScript(req.InstanceID), payload, req); err != nil {
				http.Error(w, "failed to start job", http.StatusInternalServerError)
				return
			}
		}
	} else {
		JobOracCompany, err := h.Store.SeekOracLifecycle(false, req.InstanceID)
		if err != nil {
			log.Println(err)
			http.Error(w, "problem reading from db, could be unexpected format", http.StatusInternalServerError)
			return
		}

		if len(JobOracCompany) == 0 || req.InstanceID == "final" {
			fmt.Println("Job Done either second last run or last run ")
			final := []models.OracLifecycle{{CompanyURL: "final"}}
			payload, err := json.Marshal(final)
			if err != nil {
				log.Println(err)
				http.Error(w, "failed to marshal job data", http.StatusInternalServerError)
				return
			}
			if err := runSendScript(oracFinalScript(req.InstanceID), payload, req); err != nil {
				http.Error(w, "failed to start job", http.StatusInternalServerError)
				return
			}
			w.WriteHeader(http.StatusOK)
			return
		}

		payload, err := json.Marshal(JobOracCompany)
		if err != nil {
			log.Println(err)
			http.Error(w, "failed to marshal job data", http.StatusInternalServerError)
			return
		}
		if err := runSendScript(oracScript(req.InstanceID), payload, req); err != nil {
			http.Error(w, "failed to start job", http.StatusInternalServerError)
			return
		}
	}

	w.WriteHeader(http.StatusOK)
}

// runSendScript starts the send script with the payload on stdin and doesn't wait for it.
func runSendScript(filepath string, payload []byte, req BlastRequest) error {
	cmd := exec.Command("/venv/bin/python3", filepath,
		strconv.Itoa(req.NumberAccounts), strconv.FormatBool(req.FirstRun), req.InstanceID)
	cmd.Stdin = bytes.NewReader(payload)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Start(); err != nil {
		log.Println(err)
		return err
	}
	go func() {
		if err := cmd.Wait(); err != nil {
			log.Printf("filepath (%s) (%s) exited with error: %v", filepath, req.InstanceID, err)
		}
	}()
	return nil
}

func (h *Handler) SendOracJd(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodPost {
		http.Error(w, r.Method, http.StatusBadRequest)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}

	var req BlastRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {

		log.Println(err)
		http.Error(w, "INvalid req body", http.StatusBadRequest)
	}
	defer r.Body.Close()
	firstRunStr := "false"
	if req.FirstRun {
		firstRunStr = "true"
	}

	if firstRunStr == "true" {
		for index := range req.NumberAccounts {
			fmt.Println(index)
			MissingJd, err := h.Store.SeekOracJdChecker(true)

			if err != nil {
				http.Error(w, "Internal server error", http.StatusInternalServerError)
				return
			}
			payload, _ := json.Marshal(MissingJd)

			cmd := exec.Command("python3", "/home/ubuntu/sendorac.py", "1", firstRunStr, "")
			cmd.Stdin = bytes.NewReader(payload)
			cmd.Stdout = os.Stdout
			cmd.Stderr = os.Stderr

			if err := cmd.Run(); err != nil {
				log.Printf("details.py failed %v", err)

			}
			time.Sleep(3 * time.Second)
			fmt.Println("blasted the spot", len(payload))
		}
	} else {
		MissingJd, err := h.Store.SeekOracJdChecker(false)

		if err != nil {
			http.Error(w, "Internal server error", http.StatusInternalServerError)
			return
		}
		payload, _ := json.Marshal(MissingJd)

		cmd := exec.Command("python3", "/home/ubuntu/sendorac.py", "1", firstRunStr, req.InstanceID)
		cmd.Stdin = bytes.NewReader(payload)
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		if err := cmd.Run(); err != nil {
			log.Printf("details.py failed %v", err)
		}

	}
	w.Header().Set("Content-Type", "application/json")

	response := struct {
		Status     string `json:"status"`
		StatusCode int
	}{
		Status:     fmt.Sprintf(" Successfully blasted jds. have a good day"),
		StatusCode: 200,
	}

	json.NewEncoder(w).Encode(response)

}

type OracFinalized struct {
	Workflow string `json:"workflow"`
	Object   string `json:"object"`
	Files    int    `json:"files"`
	URL      string `json:"url"`
}

var loadMu sync.Mutex

func (h *Handler) OracFinalized(w http.ResponseWriter, r *http.Request) {
	var req OracFinalized
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.URL == "" {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}
	payload, _ := json.Marshal(req)

	go func() {

		fetch := exec.Command("/venv/bin/python3", "/home/ubuntu/fetchgcpzip.py")
		fetch.Stdin = bytes.NewReader(payload)
		fetch.Stdout, fetch.Stderr = os.Stdout, os.Stderr
		if err := fetch.Run(); err != nil {
			log.Printf("fetchgcpzip (%s) exited with error: %v", req.Object, err)
			return
		}

		loadMu.Lock()
		defer loadMu.Unlock()
		load := exec.Command("/venv/bin/python3", "/home/ubuntu/listbucketoraczip.py")
		load.Dir = "/home/ubuntu"
		load.Stdout, load.Stderr = os.Stdout, os.Stderr

		if err := load.Run(); err != nil {
			log.Printf("load_orac after %s failed: %v", req.Object, err)
		}
	}()
	w.WriteHeader(http.StatusOK) // reply now; the download runs in the background
}

func (h *Handler) SendSmart(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodPost {
		http.Error(w, r.Method, http.StatusBadRequest)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}

	var req BlastRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {

		log.Println(err)
		http.Error(w, "INvalid req body", http.StatusBadRequest)
	}
	defer r.Body.Close()
	firstRunStr := "false"
	if req.FirstRun {
		firstRunStr = "true"
	}

	if firstRunStr == "true" {
		for index := range req.NumberAccounts {
			fmt.Println(index)
			Urls, err := h.Store.SendSmartQuery(req.FirstRun, req.NumberAccounts, req.InstanceID)

			if err != nil {
				http.Error(w, "Internal server error", http.StatusInternalServerError)
				return
			}
			payload, _ := json.Marshal(Urls)

			cmd := exec.Command("python3", "/home/ubuntu/sendsmart.py", "1", firstRunStr, "")
			cmd.Stdin = bytes.NewReader(payload)
			cmd.Stdout = os.Stdout
			cmd.Stderr = os.Stderr

			if err := cmd.Run(); err != nil {
				log.Printf("details.py failed %v", err)

			}
			time.Sleep(3 * time.Second)
			fmt.Println("blasted the spot", len(payload))
		}
	} else {
		Urls, err := h.Store.SendSmartQuery(req.FirstRun, req.NumberAccounts, req.InstanceID)

		if err != nil {
			http.Error(w, "Internal server error", http.StatusInternalServerError)
			return
		}
		payload, _ := json.Marshal(Urls)

		cmd := exec.Command("python3", "/home/ubuntu/sendsmart.py", "1", firstRunStr, req.InstanceID)
		cmd.Stdin = bytes.NewReader(payload)
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		if err := cmd.Run(); err != nil {
			log.Printf("details.py failed %v", err)
		}

	}
	w.Header().Set("Content-Type", "application/json")

	response := struct {
		Status     string `json:"status"`
		StatusCode int
	}{
		Status:     fmt.Sprintf(" Successfully blasted jds. have a good day"),
		StatusCode: 200,
	}

	json.NewEncoder(w).Encode(response)

}

func (h *Handler) SendSmartJD(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodPost {
		http.Error(w, r.Method, http.StatusBadRequest)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}

	var req BlastRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {

		log.Println(err)
		http.Error(w, "INvalid req body", http.StatusBadRequest)
	}
	defer r.Body.Close()
	firstRunStr := "false"
	if req.FirstRun {
		firstRunStr = "true"
	}

	if firstRunStr == "true" {
		for index := range req.NumberAccounts {
			fmt.Println(index)
			Urls, err := h.Store.SeekSmartJdChecker(req.FirstRun)

			if err != nil {
				http.Error(w, "Internal server error", http.StatusInternalServerError)
				return
			}
			payload, _ := json.Marshal(Urls)

			cmd := exec.Command("python3", "/home/ubuntu/sendsmart.py", "1", firstRunStr, "")
			cmd.Stdin = bytes.NewReader(payload)
			cmd.Stdout = os.Stdout
			cmd.Stderr = os.Stderr

			if err := cmd.Run(); err != nil {
				log.Printf("details.py failed %v", err)

			}
			time.Sleep(3 * time.Second)
			fmt.Println("blasted the spot", len(payload))
		}
	} else {
		Urls, err := h.Store.SeekSmartJdChecker(req.FirstRun)

		if err != nil {
			http.Error(w, "Internal server error", http.StatusInternalServerError)
			return
		}
		payload, _ := json.Marshal(Urls)

		cmd := exec.Command("python3", "/home/ubuntu/sendsmart.py", "1", firstRunStr, req.InstanceID)
		cmd.Stdin = bytes.NewReader(payload)
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		if err := cmd.Run(); err != nil {
			log.Printf("details.py failed %v", err)
		}

	}
	w.Header().Set("Content-Type", "application/json")

	response := struct {
		Status     string `json:"status"`
		StatusCode int
	}{
		Status:     fmt.Sprintf(" Successfully blasted jds. have a good day"),
		StatusCode: 200,
	}

	json.NewEncoder(w).Encode(response)

}

func (h *Handler) SendSmartLifecycle(w http.ResponseWriter, r *http.Request) {
	// no need to check method — mux pattern "POST /seekAshLead" already enforces this

	var req BlastRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		log.Println(err)
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	firstRunStr := "false"
	if req.FirstRun {
		firstRunStr = "true"
	} //wtf
	if firstRunStr == "true" {
		for index := range req.NumberAccounts {
			fmt.Println(index)
			var JobSmartCompany []models.SmartLifecycle
			var err error
			if index == 0 {
				JobSmartCompany, err = h.Store.SeekSmartLifecycle(true)
			} else {
				JobSmartCompany, err = h.Store.SeekSmartLifecycle(false)
			}

			if err != nil {
				log.Println(err)
				http.Error(w, "problem reading from db, could be unexpected format", http.StatusInternalServerError)
				return
			}

			payload, err := json.Marshal(JobSmartCompany)
			if err != nil {
				log.Println(err)
				http.Error(w, "failed to marshal job data", http.StatusInternalServerError)
				return
			}

			numberof := strconv.Itoa(req.NumberAccounts)
			cmd := exec.Command("python3", "/home/ubuntu/sendsmart.py", numberof, strconv.FormatBool(req.FirstRun), req.InstanceID)
			cmd.Stdin = bytes.NewReader(payload)
			cmd.Stdout = os.Stdout
			cmd.Stderr = os.Stderr

			if err := cmd.Start(); err != nil {
				log.Println(err)
				http.Error(w, "failed to start job", http.StatusInternalServerError)
				return
			}
			go func() {
				if err := cmd.Wait(); err != nil {
					log.Printf("sendsmart.py (%s) exited with error: %v", req.InstanceID, err)
				}
			}()
		}
	} else {
		JobsmartCompany, err := h.Store.SeekSmartLifecycle(false)
		if err != nil {
			log.Println(err)
			http.Error(w, "problem reading from db, could be unexpected format", http.StatusInternalServerError)
			return
		}
		if len(JobsmartCompany) == 0 {
			fmt.Println("Job Done either second last run or last run ")
			return
		}
		payload, err := json.Marshal(JobsmartCompany)
		if err != nil {
			log.Println(err)
			http.Error(w, "failed to marshal job data", http.StatusInternalServerError)
			return
		}

		numberof := strconv.Itoa(req.NumberAccounts)
		cmd := exec.Command("python3", "/home/ubuntu/sendsmart.py", numberof, strconv.FormatBool(req.FirstRun), req.InstanceID)
		cmd.Stdin = bytes.NewReader(payload)
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr

		if err := cmd.Start(); err != nil {
			log.Println(err)
			http.Error(w, "failed to start job", http.StatusInternalServerError)
			return
		}
		go func() {
			if err := cmd.Wait(); err != nil {
				log.Printf("sendsmart.py (%s) exited with error: %v", req.InstanceID, err)
			}
		}()
	}

	w.WriteHeader(http.StatusOK)
}

func (h *Handler) SendBambi(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodPost {
		http.Error(w, r.Method, http.StatusBadRequest)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}

	var req BlastRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {

		log.Println(err)
		http.Error(w, "INvalid req body", http.StatusBadRequest)
	}
	defer r.Body.Close()
	firstRunStr := "false"
	if req.FirstRun {
		firstRunStr = "true"
	}

	if firstRunStr == "true" {
		for index := range req.NumberAccounts {
			fmt.Println(index)
			Urls, err := h.Store.SendBambiweek(req.FirstRun, req.NumberAccounts, req.InstanceID)

			if err != nil {
				http.Error(w, "Internal server error", http.StatusInternalServerError)
				return
			}
			payload, _ := json.Marshal(Urls)

			cmd := exec.Command("python3", "/home/ubuntu/sendbambiweek.py", "1", firstRunStr, "")
			cmd.Stdin = bytes.NewReader(payload)
			cmd.Stdout = os.Stdout
			cmd.Stderr = os.Stderr

			if err := cmd.Run(); err != nil {
				log.Printf("details.py failed %v", err)

			}
			time.Sleep(3 * time.Second)
			fmt.Println("blasted the spot", len(payload))
		}
	} else {
		Urls, err := h.Store.SendBambiweek(req.FirstRun, req.NumberAccounts, req.InstanceID)

		if err != nil {
			http.Error(w, "Internal server error", http.StatusInternalServerError)
			return
		}
		payload, _ := json.Marshal(Urls)

		cmd := exec.Command("python3", "/home/ubuntu/sendbambiweek.py", "1", firstRunStr, req.InstanceID)
		cmd.Stdin = bytes.NewReader(payload)
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		if err := cmd.Run(); err != nil {
			log.Printf("details.py failed %v", err)
		}

	}
	w.Header().Set("Content-Type", "application/json")

	response := struct {
		Status     string `json:"status"`
		StatusCode int
	}{
		Status:     fmt.Sprintf(" Successfully blasted jds. have a good day"),
		StatusCode: 200,
	}

	json.NewEncoder(w).Encode(response)

}

func (h *Handler) SendBambiJD(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodPost {
		http.Error(w, r.Method, http.StatusBadRequest)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}

	var req BlastRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {

		log.Println(err)
		http.Error(w, "INvalid req body", http.StatusBadRequest)
	}
	defer r.Body.Close()
	firstRunStr := "false"
	if req.FirstRun {
		firstRunStr = "true"
	}

	if firstRunStr == "true" {
		for index := range req.NumberAccounts {
			fmt.Println(index)
			MissingJd, err := h.Store.SeekBambiJdChecker(true)

			if err != nil {
				http.Error(w, "Internal server error", http.StatusInternalServerError)
				return
			}
			payload, _ := json.Marshal(MissingJd)

			cmd := exec.Command("python3", "/home/ubuntu/seekbambijd.py", "1", firstRunStr, "")
			cmd.Stdin = bytes.NewReader(payload)
			cmd.Stdout = os.Stdout
			cmd.Stderr = os.Stderr

			if err := cmd.Run(); err != nil {
				log.Printf("details.py failed %v", err)

			}
			time.Sleep(3 * time.Second)
			fmt.Println("blasted the spot", len(payload))
		}
	} else {
		MissingJd, err := h.Store.SeekBambiJdChecker(false)

		if err != nil {
			http.Error(w, "Internal server error", http.StatusInternalServerError)
			return
		}
		payload, _ := json.Marshal(MissingJd)

		cmd := exec.Command("python3", "/home/ubuntu/seekbambijd.py", "1", firstRunStr, req.InstanceID)
		cmd.Stdin = bytes.NewReader(payload)
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		if err := cmd.Run(); err != nil {
			log.Printf("details.py failed %v", err)
		}

	}
	w.Header().Set("Content-Type", "application/json")

	response := struct {
		Status     string `json:"status"`
		StatusCode int
	}{
		Status:     fmt.Sprintf(" Successfully blasted jds. have a good day"),
		StatusCode: 200,
	}

	json.NewEncoder(w).Encode(response)

}

func (h *Handler) SendBambiLifecycle(w http.ResponseWriter, r *http.Request) {
	// no need to check method — mux pattern "POST /seekAshLead" already enforces this

	var req BlastRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		log.Println(err)
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	firstRunStr := "false"
	if req.FirstRun {
		firstRunStr = "true"
	} //wtf
	if firstRunStr == "true" {
		for index := range req.NumberAccounts {
			fmt.Println(index)
			var JobAshCompany []models.BambiLifecycle
			var err error
			if index == 0 {
				JobAshCompany, err = h.Store.SeekBambiLifecycle(true)
			} else {
				JobAshCompany, err = h.Store.SeekBambiLifecycle(false)
			}

			if err != nil {
				log.Println(err)
				http.Error(w, "problem reading from db, could be unexpected format", http.StatusInternalServerError)
				return
			}

			payload, err := json.Marshal(JobAshCompany)
			if err != nil {
				log.Println(err)
				http.Error(w, "failed to marshal job data", http.StatusInternalServerError)
				return
			}

			numberof := strconv.Itoa(req.NumberAccounts)
			cmd := exec.Command("python3", "/home/ubuntu/bambilifecycle.py", numberof, strconv.FormatBool(req.FirstRun), req.InstanceID)
			cmd.Stdin = bytes.NewReader(payload)
			cmd.Stdout = os.Stdout
			cmd.Stderr = os.Stderr

			if err := cmd.Start(); err != nil {
				log.Println(err)
				http.Error(w, "failed to start job", http.StatusInternalServerError)
				return
			}
			go func() {
				if err := cmd.Wait(); err != nil {
					log.Printf("bambilifecycle.py (%s) exited with error: %v", req.InstanceID, err)
				}
			}()
		}
	} else {
		JobAshCompany, err := h.Store.SeekBambiLifecycle(false)
		if err != nil {
			log.Println(err)
			http.Error(w, "problem reading from db, could be unexpected format", http.StatusInternalServerError)
			return
		}
		if len(JobAshCompany) == 0 {
			fmt.Println("Job Done either second last run or last run ")
			return
		}
		payload, err := json.Marshal(JobAshCompany)
		if err != nil {
			log.Println(err)
			http.Error(w, "failed to marshal job data", http.StatusInternalServerError)
			return
		}

		numberof := strconv.Itoa(req.NumberAccounts)
		cmd := exec.Command("python3", "/home/ubuntu/bambilifecycle.py", numberof, strconv.FormatBool(req.FirstRun), req.InstanceID)
		cmd.Stdin = bytes.NewReader(payload)
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr

		if err := cmd.Start(); err != nil {
			log.Println(err)
			http.Error(w, "failed to start job", http.StatusInternalServerError)
			return
		}
		go func() {
			if err := cmd.Wait(); err != nil {
				log.Printf("workflifecycle.py (%s) exited with error: %v", req.InstanceID, err)
			}
		}()
	}

	w.WriteHeader(http.StatusOK)
}

func (h *Handler) SendWorkaworka(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodPost {
		http.Error(w, r.Method, http.StatusBadRequest)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}

	var req BlastRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {

		log.Println(err)
		http.Error(w, "INvalid req body", http.StatusBadRequest)
	}
	defer r.Body.Close()
	firstRunStr := "false"
	if req.FirstRun {
		firstRunStr = "true"
	}

	if firstRunStr == "true" {
		for index := range req.NumberAccounts {
			fmt.Println(index)
			Urls, err := h.Store.SendWorkaworkaweek(req.FirstRun, req.NumberAccounts, req.InstanceID)

			if err != nil {
				http.Error(w, "Internal server error", http.StatusInternalServerError)
				return
			}
			payload, _ := json.Marshal(Urls)

			cmd := exec.Command("python3", "/home/ubuntu/sendworka.py", "1", firstRunStr, "")
			cmd.Stdin = bytes.NewReader(payload)
			cmd.Stdout = os.Stdout
			cmd.Stderr = os.Stderr

			if err := cmd.Run(); err != nil {
				log.Printf("details.py failed %v", err)

			}
			time.Sleep(3 * time.Second)
			fmt.Println("blasted the spot", len(payload))
		}
	} else {
		Urls, err := h.Store.SendWorkaworkaweek(req.FirstRun, req.NumberAccounts, req.InstanceID)

		if err != nil {
			http.Error(w, "Internal server error", http.StatusInternalServerError)
			return
		}
		payload, _ := json.Marshal(Urls)

		cmd := exec.Command("python3", "/home/ubuntu/sendworka.py", "1", firstRunStr, req.InstanceID)
		cmd.Stdin = bytes.NewReader(payload)
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		if err := cmd.Run(); err != nil {
			log.Printf("details.py failed %v", err)
		}

	}
	w.Header().Set("Content-Type", "application/json")

	response := struct {
		Status     string `json:"status"`
		StatusCode int
	}{
		Status:     fmt.Sprintf(" Successfully blasted jds. have a good day"),
		StatusCode: 200,
	}

	json.NewEncoder(w).Encode(response)

}

func (h *Handler) SendWorkaworkaJD(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodPost {
		http.Error(w, r.Method, http.StatusBadRequest)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}

	var req BlastRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {

		log.Println(err)
		http.Error(w, "INvalid req body", http.StatusBadRequest)
	}
	defer r.Body.Close()
	firstRunStr := "false"
	if req.FirstRun {
		firstRunStr = "true"
	}

	if firstRunStr == "true" {
		for index := range req.NumberAccounts {
			fmt.Println(index)
			MissingJd, err := h.Store.SeekWorkaworkaJdChecker(true)

			if err != nil {
				http.Error(w, "Internal server error", http.StatusInternalServerError)
				return
			}
			payload, _ := json.Marshal(MissingJd)

			cmd := exec.Command("python3", "/home/ubuntu/seekworkajd.py", "1", firstRunStr, "")
			cmd.Stdin = bytes.NewReader(payload)
			cmd.Stdout = os.Stdout
			cmd.Stderr = os.Stderr

			if err := cmd.Run(); err != nil {
				log.Printf("details.py failed %v", err)

			}
			time.Sleep(3 * time.Second)
			fmt.Println("blasted the spot", len(payload))
		}
	} else {
		MissingJd, err := h.Store.SeekWorkaworkaJdChecker(false)

		if err != nil {
			http.Error(w, "Internal server error", http.StatusInternalServerError)
			return
		}
		payload, _ := json.Marshal(MissingJd)

		cmd := exec.Command("python3", "/home/ubuntu/seekworkajd.py", "1", firstRunStr, req.InstanceID)
		cmd.Stdin = bytes.NewReader(payload)
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		if err := cmd.Run(); err != nil {
			log.Printf("details.py failed %v", err)
		}

	}
	w.Header().Set("Content-Type", "application/json")

	response := struct {
		Status     string `json:"status"`
		StatusCode int
	}{
		Status:     fmt.Sprintf(" Successfully blasted jds. have a good day"),
		StatusCode: 200,
	}

	json.NewEncoder(w).Encode(response)

}

func (h *Handler) SendWorkaworkaLifecycle(w http.ResponseWriter, r *http.Request) {
	// no need to check method — mux pattern "POST /seekAshLead" already enforces this

	var req BlastRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		log.Println(err)
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	firstRunStr := "false"
	if req.FirstRun {
		firstRunStr = "true"
	} //wtf
	if firstRunStr == "true" {
		for index := range req.NumberAccounts {
			fmt.Println(index)
			var JobAshCompany []models.WorkaworkaLifecycle
			var err error
			if index == 0 {
				JobAshCompany, err = h.Store.SeekWorkaworkaLifecycle(true)
			} else {
				JobAshCompany, err = h.Store.SeekWorkaworkaLifecycle(false)
			}

			if err != nil {
				log.Println(err)
				http.Error(w, "problem reading from db, could be unexpected format", http.StatusInternalServerError)
				return
			}

			payload, err := json.Marshal(JobAshCompany)
			if err != nil {
				log.Println(err)
				http.Error(w, "failed to marshal job data", http.StatusInternalServerError)
				return
			}

			numberof := strconv.Itoa(req.NumberAccounts)
			cmd := exec.Command("python3", "/home/ubuntu/workaworkalifecycle.py", numberof, strconv.FormatBool(req.FirstRun), req.InstanceID)
			cmd.Stdin = bytes.NewReader(payload)
			cmd.Stdout = os.Stdout
			cmd.Stderr = os.Stderr

			if err := cmd.Start(); err != nil {
				log.Println(err)
				http.Error(w, "failed to start job", http.StatusInternalServerError)
				return
			}
			go func() {
				if err := cmd.Wait(); err != nil {
					log.Printf("workaworkalifecycle.py (%s) exited with error: %v", req.InstanceID, err)
				}
			}()
		}
	} else {
		JobAshCompany, err := h.Store.SeekWorkaworkaLifecycle(false)
		if err != nil {
			log.Println(err)
			http.Error(w, "problem reading from db, could be unexpected format", http.StatusInternalServerError)
			return
		}
		if len(JobAshCompany) == 0 {
			fmt.Println("Job Done either second last run or last run ")
			return
		}
		payload, err := json.Marshal(JobAshCompany)
		if err != nil {
			log.Println(err)
			http.Error(w, "failed to marshal job data", http.StatusInternalServerError)
			return
		}

		numberof := strconv.Itoa(req.NumberAccounts)
		cmd := exec.Command("python3", "/home/ubuntu/workaworkalifecycle.py", numberof, strconv.FormatBool(req.FirstRun), req.InstanceID)
		cmd.Stdin = bytes.NewReader(payload)
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr

		if err := cmd.Start(); err != nil {
			log.Println(err)
			http.Error(w, "failed to start job", http.StatusInternalServerError)
			return
		}
		go func() {
			if err := cmd.Wait(); err != nil {
				log.Printf("workaworkalifecycle.py (%s) exited with error: %v", req.InstanceID, err)
			}
		}()
	}

	w.WriteHeader(http.StatusOK)
}

func (h *Handler) SendRip(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodPost {
		http.Error(w, r.Method, http.StatusBadRequest)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}

	var req BlastRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {

		log.Println(err)
		http.Error(w, "INvalid req body", http.StatusBadRequest)
	}
	defer r.Body.Close()
	firstRunStr := "false"
	if req.FirstRun {
		firstRunStr = "true"
	}

	if firstRunStr == "true" {
		for index := range req.NumberAccounts {
			fmt.Println(index)
			Urls, err := h.Store.SendRipQuery(req.FirstRun, req.NumberAccounts, req.InstanceID)

			if err != nil {
				http.Error(w, "Internal server error", http.StatusInternalServerError)
				return
			}
			payload, _ := json.Marshal(Urls)

			cmd := exec.Command("python3", "/home/ubuntu/sendrip.py", "1", firstRunStr, "")
			cmd.Stdin = bytes.NewReader(payload)
			cmd.Stdout = os.Stdout
			cmd.Stderr = os.Stderr

			if err := cmd.Run(); err != nil {
				log.Printf("details.py failed %v", err)

			}
			time.Sleep(3 * time.Second)
			fmt.Println("blasted the spot", len(payload))
		}
	} else {
		Urls, err := h.Store.SendRipQuery(req.FirstRun, req.NumberAccounts, req.InstanceID)

		if err != nil {
			http.Error(w, "Internal server error", http.StatusInternalServerError)
			return
		}
		payload, _ := json.Marshal(Urls)

		cmd := exec.Command("python3", "/home/ubuntu/sendrip.py", "1", firstRunStr, req.InstanceID)
		cmd.Stdin = bytes.NewReader(payload)
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		if err := cmd.Run(); err != nil {
			log.Printf("details.py failed %v", err)
		}

	}
	w.Header().Set("Content-Type", "application/json")

	response := struct {
		Status     string `json:"status"`
		StatusCode int
	}{
		Status:     fmt.Sprintf(" Successfully blasted jds. have a good day"),
		StatusCode: 200,
	}

	json.NewEncoder(w).Encode(response)
}

func (h *Handler) SendRecruit(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodPost {
		http.Error(w, r.Method, http.StatusBadRequest)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}

	var req BlastRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {

		log.Println(err)
		http.Error(w, "INvalid req body", http.StatusBadRequest)
	}
	defer r.Body.Close()
	firstRunStr := "false"
	if req.FirstRun {
		firstRunStr = "true"
	}

	if firstRunStr == "true" {
		for index := range req.NumberAccounts {
			fmt.Println(index)
			Urls, err := h.Store.SendRecruitQuery(req.FirstRun, req.NumberAccounts, req.InstanceID)

			if err != nil {
				http.Error(w, "Internal server error", http.StatusInternalServerError)
				return
			}
			payload, _ := json.Marshal(Urls)

			cmd := exec.Command("python3", "/home/ubuntu/sendrecruit.py", "1", firstRunStr, "")
			cmd.Stdin = bytes.NewReader(payload)
			cmd.Stdout = os.Stdout
			cmd.Stderr = os.Stderr

			if err := cmd.Run(); err != nil {
				log.Printf("details.py failed %v", err)

			}
			time.Sleep(3 * time.Second)
			fmt.Println("blasted the spot", len(payload))
		}
	} else {
		Urls, err := h.Store.SendRecruitQuery(req.FirstRun, req.NumberAccounts, req.InstanceID)

		if err != nil {
			http.Error(w, "Internal server error", http.StatusInternalServerError)
			return
		}
		payload, _ := json.Marshal(Urls)

		cmd := exec.Command("python3", "/home/ubuntu/sendrecruit.py", "1", firstRunStr, req.InstanceID)
		cmd.Stdin = bytes.NewReader(payload)
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		if err := cmd.Run(); err != nil {
			log.Printf("details.py failed %v", err)
		}

	}
	w.Header().Set("Content-Type", "application/json")

	response := struct {
		Status     string `json:"status"`
		StatusCode int
	}{
		Status:     fmt.Sprintf(" Successfully blasted jds. have a good day"),
		StatusCode: 200,
	}

	json.NewEncoder(w).Encode(response)

}

func (h *Handler) SendBrez(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodPost {
		http.Error(w, r.Method, http.StatusBadRequest)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}

	var req BlastRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {

		log.Println(err)
		http.Error(w, "INvalid req body", http.StatusBadRequest)
	}
	defer r.Body.Close()
	firstRunStr := "false"
	if req.FirstRun {
		firstRunStr = "true"
	}

	if firstRunStr == "true" {
		for index := range req.NumberAccounts {
			fmt.Println(index)
			Urls, err := h.Store.SendBrezQuery(req.FirstRun, req.NumberAccounts, req.InstanceID)

			if err != nil {
				http.Error(w, "Internal server error", http.StatusInternalServerError)
				return
			}
			payload, _ := json.Marshal(Urls)

			cmd := exec.Command("python3", "/home/ubuntu/sendbrez.py", "1", firstRunStr, "")
			cmd.Stdin = bytes.NewReader(payload)
			cmd.Stdout = os.Stdout
			cmd.Stderr = os.Stderr

			if err := cmd.Run(); err != nil {
				log.Printf("details.py failed %v", err)
			}
			time.Sleep(3 * time.Second)
			fmt.Println("blasted the spot", len(payload))
		}
	} else {
		Urls, err := h.Store.SendBrezQuery(req.FirstRun, req.NumberAccounts, req.InstanceID)

		if err != nil {
			http.Error(w, "Internal server error", http.StatusInternalServerError)
			return
		}
		payload, _ := json.Marshal(Urls)

		cmd := exec.Command("python3", "/home/ubuntu/sendbrez.py", "1", firstRunStr, req.InstanceID)
		cmd.Stdin = bytes.NewReader(payload)
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		if err := cmd.Run(); err != nil {
			log.Printf("details.py failed %v", err)
		}

	}
	w.Header().Set("Content-Type", "application/json")

	response := struct {
		Status     string `json:"status"`
		StatusCode int
	}{
		Status:     fmt.Sprintf(" Successfully blasted jds. have a good day"),
		StatusCode: 200,
	}
	json.NewEncoder(w).Encode(response)
}

func (h *Handler) SendTailor(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodPost {
		http.Error(w, r.Method, http.StatusBadRequest)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}

	var req BlastRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {

		log.Println(err)
		http.Error(w, "INvalid req body", http.StatusBadRequest)
	}
	defer r.Body.Close()
	firstRunStr := "false"
	if req.FirstRun {
		firstRunStr = "true"
	}

	if firstRunStr == "true" {
		for index := range req.NumberAccounts {
			fmt.Println(index)
			Urls, err := h.Store.SendTailorQuery(req.FirstRun, req.NumberAccounts, req.InstanceID)

			if err != nil {
				http.Error(w, "Internal server error", http.StatusInternalServerError)
				return
			}
			payload, _ := json.Marshal(Urls)
			log.Printf("err=%v len=%d isNil=%v Urls=%+v", err, len(Urls), Urls == nil, Urls)

			cmd := exec.Command("python3", "/home/ubuntu/sendtailor.py", "1", firstRunStr, "")
			cmd.Stdin = bytes.NewReader(payload)
			cmd.Stdout = os.Stdout
			cmd.Stderr = os.Stderr

			if err := cmd.Run(); err != nil {
				log.Printf("details.py failed %v", err)
			}
			time.Sleep(3 * time.Second)
			fmt.Println("blasted the spot", len(payload))
		}
	} else {
		Urls, err := h.Store.SendTailorQuery(req.FirstRun, req.NumberAccounts, req.InstanceID)

		if err != nil {
			http.Error(w, "Internal server error", http.StatusInternalServerError)
			return
		}
		payload, _ := json.Marshal(Urls)

		cmd := exec.Command("python3", "/home/ubuntu/sendtailor.py", "1", firstRunStr, req.InstanceID)
		cmd.Stdin = bytes.NewReader(payload)
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		if err := cmd.Run(); err != nil {
			log.Printf("details.py failed %v", err)
		}

	}
	w.Header().Set("Content-Type", "application/json")

	response := struct {
		Status     string `json:"status"`
		StatusCode int
	}{
		Status:     fmt.Sprintf(" Successfully blasted jds. have a good day"),
		StatusCode: 200,
	}
	json.NewEncoder(w).Encode(response)
}

func (h *Handler) SendRipLifecycle(w http.ResponseWriter, r *http.Request) {
	// no need to check method — mux pattern "POST /seekAshLead" already enforces this

	var req BlastRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		log.Println(err)
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	firstRunStr := "false"
	if req.FirstRun {
		firstRunStr = "true"
	} //wtf
	if firstRunStr == "true" {
		for index := range req.NumberAccounts {
			fmt.Println(index)
			var JobRipCompany []models.RipLifecycle
			var err error
			if index == 0 {
				JobRipCompany, err = h.Store.SeekRipLifecycle(true)
			} else {
				JobRipCompany, err = h.Store.SeekRipLifecycle(false)
			}

			if err != nil {
				log.Println(err)
				http.Error(w, "problem reading from db, could be unexpected format", http.StatusInternalServerError)
				return
			}

			payload, err := json.Marshal(JobRipCompany)
			if err != nil {
				log.Println(err)
				http.Error(w, "failed to marshal job data", http.StatusInternalServerError)
				return
			}

			numberof := strconv.Itoa(req.NumberAccounts)
			cmd := exec.Command("python3", "/home/ubuntu/sendrip.py", numberof, strconv.FormatBool(req.FirstRun), req.InstanceID)
			cmd.Stdin = bytes.NewReader(payload)
			cmd.Stdout = os.Stdout
			cmd.Stderr = os.Stderr

			if err := cmd.Start(); err != nil {
				log.Println(err)
				http.Error(w, "failed to start job", http.StatusInternalServerError)
				return
			}
			go func() {
				if err := cmd.Wait(); err != nil {
					log.Printf("sendorac.py (%s) exited with error: %v", req.InstanceID, err)
				}
			}()
		}
	} else {
		JobRipCompany, err := h.Store.SeekRipLifecycle(false)
		if err != nil {
			log.Println(err)
			http.Error(w, "problem reading from db, could be unexpected format", http.StatusInternalServerError)
			return
		}
		if len(JobRipCompany) == 0 {
			fmt.Println("Job Done either second last run or last run ")
			return
		}
		payload, err := json.Marshal(JobRipCompany)
		if err != nil {
			log.Println(err)
			http.Error(w, "failed to marshal job data", http.StatusInternalServerError)
			return
		}

		numberof := strconv.Itoa(req.NumberAccounts)
		cmd := exec.Command("python3", "/home/ubuntu/sendrip.py", numberof, strconv.FormatBool(req.FirstRun), req.InstanceID)
		cmd.Stdin = bytes.NewReader(payload)
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr

		if err := cmd.Start(); err != nil {
			log.Println(err)
			http.Error(w, "failed to start job", http.StatusInternalServerError)
			return
		}
		go func() {
			if err := cmd.Wait(); err != nil {
				log.Printf("sendrip.py (%s) exited with error: %v", req.InstanceID, err)
			}
		}()
	}

	w.WriteHeader(http.StatusOK)
}

func (h *Handler) SendRecruitLifecycle(w http.ResponseWriter, r *http.Request) {
	// no need to check method — mux pattern "POST /seekAshLead" already enforces this

	var req BlastRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		log.Println(err)
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	firstRunStr := "false"
	if req.FirstRun {
		firstRunStr = "true"
	} //wtf
	if firstRunStr == "true" {
		for index := range req.NumberAccounts {
			fmt.Println(index)
			var JobRecruitCompany []models.RecruitLifecycle
			var err error
			if index == 0 {
				JobRecruitCompany, err = h.Store.SeekRecruitLifecycle(true)
			} else {
				JobRecruitCompany, err = h.Store.SeekRecruitLifecycle(false)
			}

			if err != nil {
				log.Println(err)
				http.Error(w, "problem reading from db, could be unexpected format", http.StatusInternalServerError)
				return
			}

			payload, err := json.Marshal(JobRecruitCompany)
			if err != nil {
				log.Println(err)
				http.Error(w, "failed to marshal job data", http.StatusInternalServerError)
				return
			}

			numberof := strconv.Itoa(req.NumberAccounts)
			cmd := exec.Command("python3", "/home/ubuntu/sendrecruit.py", numberof, strconv.FormatBool(req.FirstRun), req.InstanceID)
			cmd.Stdin = bytes.NewReader(payload)
			cmd.Stdout = os.Stdout
			cmd.Stderr = os.Stderr

			if err := cmd.Start(); err != nil {
				log.Println(err)
				http.Error(w, "failed to start job", http.StatusInternalServerError)
				return
			}
			go func() {
				if err := cmd.Wait(); err != nil {
					log.Printf("sendrecruit.py (%s) exited with error: %v", req.InstanceID, err)
				}
			}()
		}
	} else {
		JobRecruitCompany, err := h.Store.SeekRecruitLifecycle(false)
		if err != nil {
			log.Println(err)
			http.Error(w, "problem reading from db, could be unexpected format", http.StatusInternalServerError)
			return
		}
		if len(JobRecruitCompany) == 0 {
			fmt.Println("Job Done either second last run or last run ")
			return
		}
		payload, err := json.Marshal(JobRecruitCompany)
		if err != nil {
			log.Println(err)
			http.Error(w, "failed to marshal job data", http.StatusInternalServerError)
			return
		}

		numberof := strconv.Itoa(req.NumberAccounts)
		cmd := exec.Command("python3", "/home/ubuntu/sendrecruit.py", numberof, strconv.FormatBool(req.FirstRun), req.InstanceID)
		cmd.Stdin = bytes.NewReader(payload)
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr

		if err := cmd.Start(); err != nil {
			log.Println(err)
			http.Error(w, "failed to start job", http.StatusInternalServerError)
			return
		}
		go func() {
			if err := cmd.Wait(); err != nil {
				log.Printf("sendrecruit.py (%s) exited with error: %v", req.InstanceID, err)
			}
		}()
	}

	w.WriteHeader(http.StatusOK)
}
func (h *Handler) SendTailorLifecycle(w http.ResponseWriter, r *http.Request) {
	// no need to check method — mux pattern "POST /seekAshLead" already enforces this

	var req BlastRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		log.Println(err)
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	firstRunStr := "false"
	if req.FirstRun {
		firstRunStr = "true"
	} //wtf
	if firstRunStr == "true" {
		for index := range req.NumberAccounts {
			fmt.Println(index)
			var JobTailorCompany []models.TailorLifecycle
			var err error
			if index == 0 {
				JobTailorCompany, err = h.Store.SeekTailorLifecycle(true)
			} else {
				JobTailorCompany, err = h.Store.SeekTailorLifecycle(false)
			}

			if err != nil {
				log.Println(err)
				http.Error(w, "problem reading from db, could be unexpected format", http.StatusInternalServerError)
				return
			}

			payload, err := json.Marshal(JobTailorCompany)
			if err != nil {
				log.Println(err)
				http.Error(w, "failed to marshal job data", http.StatusInternalServerError)
				return
			}

			numberof := strconv.Itoa(req.NumberAccounts)
			cmd := exec.Command("python3", "/home/ubuntu/sendtailor.py", numberof, strconv.FormatBool(req.FirstRun), req.InstanceID)
			cmd.Stdin = bytes.NewReader(payload)
			cmd.Stdout = os.Stdout
			cmd.Stderr = os.Stderr

			if err := cmd.Start(); err != nil {
				log.Println(err)
				http.Error(w, "failed to start job", http.StatusInternalServerError)
				return
			}
			go func() {
				if err := cmd.Wait(); err != nil {
					log.Printf("sendtailor.py (%s) exited with error: %v", req.InstanceID, err)
				}
			}()
		}
	} else {
		JobTailorCompany, err := h.Store.SeekTailorLifecycle(false)
		if err != nil {
			log.Println(err)
			http.Error(w, "problem reading from db, could be unexpected format", http.StatusInternalServerError)
			return
		}
		if len(JobTailorCompany) == 0 {
			fmt.Println("Job Done either second last run or last run ")
			return
		}
		payload, err := json.Marshal(JobTailorCompany)
		if err != nil {
			log.Println(err)
			http.Error(w, "failed to marshal job data", http.StatusInternalServerError)
			return
		}

		numberof := strconv.Itoa(req.NumberAccounts)
		cmd := exec.Command("python3", "/home/ubuntu/sendtailor.py", numberof, strconv.FormatBool(req.FirstRun), req.InstanceID)
		cmd.Stdin = bytes.NewReader(payload)
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr

		if err := cmd.Start(); err != nil {
			log.Println(err)
			http.Error(w, "failed to start job", http.StatusInternalServerError)
			return
		}
		go func() {
			if err := cmd.Wait(); err != nil {
				log.Printf("sendtailor.py (%s) exited with error: %v", req.InstanceID, err)
			}
		}()
	}

	w.WriteHeader(http.StatusOK)
}

func (h *Handler) SendBrezLifecycle(w http.ResponseWriter, r *http.Request) {
	// no need to check method — mux pattern "POST /seekAshLead" already enforces this

	var req BlastRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		log.Println(err)
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	firstRunStr := "false"
	if req.FirstRun {
		firstRunStr = "true"
	} //wtf
	if firstRunStr == "true" {
		for index := range req.NumberAccounts {
			fmt.Println(index)
			var JobBrezCompany []models.BrezLifecycle
			var err error
			if index == 0 {
				JobBrezCompany, err = h.Store.SeekBrezLifecycle(true)
			} else {
				JobBrezCompany, err = h.Store.SeekBrezLifecycle(false)
			}

			if err != nil {
				log.Println(err)
				http.Error(w, "problem reading from db, could be unexpected format", http.StatusInternalServerError)
				return
			}

			payload, err := json.Marshal(JobBrezCompany)
			if err != nil {
				log.Println(err)
				http.Error(w, "failed to marshal job data", http.StatusInternalServerError)
				return
			}

			numberof := strconv.Itoa(req.NumberAccounts)
			cmd := exec.Command("python3", "/home/ubuntu/sendbrez.py", numberof, strconv.FormatBool(req.FirstRun), req.InstanceID)
			cmd.Stdin = bytes.NewReader(payload)
			cmd.Stdout = os.Stdout
			cmd.Stderr = os.Stderr

			if err := cmd.Start(); err != nil {
				log.Println(err)
				http.Error(w, "failed to start job", http.StatusInternalServerError)
				return
			}
			go func() {
				if err := cmd.Wait(); err != nil {
					log.Printf("sendbrez.py (%s) exited with error: %v", req.InstanceID, err)
				}
			}()
		}
	} else {
		JobBrezCompany, err := h.Store.SeekBrezLifecycle(false)
		if err != nil {
			log.Println(err)
			http.Error(w, "problem reading from db, could be unexpected format", http.StatusInternalServerError)
			return
		}
		if len(JobBrezCompany) == 0 {
			fmt.Println("Job Done either second last run or last run ")
			return
		}
		payload, err := json.Marshal(JobBrezCompany)
		if err != nil {
			log.Println(err)
			http.Error(w, "failed to marshal job data", http.StatusInternalServerError)
			return
		}

		numberof := strconv.Itoa(req.NumberAccounts)
		cmd := exec.Command("python3", "/home/ubuntu/sendbrez.py", numberof, strconv.FormatBool(req.FirstRun), req.InstanceID)
		cmd.Stdin = bytes.NewReader(payload)
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr

		if err := cmd.Start(); err != nil {
			log.Println(err)
			http.Error(w, "failed to start job", http.StatusInternalServerError)
			return
		}
		go func() {
			if err := cmd.Wait(); err != nil {
				log.Printf("sendbrez.py (%s) exited with error: %v", req.InstanceID, err)
			}
		}()
	}

	w.WriteHeader(http.StatusOK)
}

func (h *Handler) SendZoho(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodPost {
		http.Error(w, r.Method, http.StatusBadRequest)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}

	var req BlastRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {

		log.Println(err)
		http.Error(w, "INvalid req body", http.StatusBadRequest)
	}
	defer r.Body.Close()
	firstRunStr := "false"
	if req.FirstRun {
		firstRunStr = "true"
	}

	if firstRunStr == "true" {
		for index := range req.NumberAccounts {
			fmt.Println(index)
			Urls, err := h.Store.SendZohoCompanyQuery(req.FirstRun, req.NumberAccounts, req.InstanceID)

			if err != nil {
				http.Error(w, "Internal server error", http.StatusInternalServerError)
				return
			}
			payload, _ := json.Marshal(Urls)
			log.Printf("err=%v len=%d isNil=%v Urls=%+v", err, len(Urls), Urls == nil, Urls)

			cmd := exec.Command("python3", "/home/ubuntu/sendzoho.py", "1", firstRunStr, "")
			cmd.Stdin = bytes.NewReader(payload)
			cmd.Stdout = os.Stdout
			cmd.Stderr = os.Stderr

			if err := cmd.Run(); err != nil {
				log.Printf("details.py failed %v", err)
			}
			time.Sleep(3 * time.Second)
			fmt.Println("blasted the spot", len(payload))
		}
	} else {
		Urls, err := h.Store.SendZohoCompanyQuery(req.FirstRun, req.NumberAccounts, req.InstanceID)

		if err != nil {
			http.Error(w, "Internal server error", http.StatusInternalServerError)
			return
		}
		payload, _ := json.Marshal(Urls)

		cmd := exec.Command("python3", "/home/ubuntu/sendzoho.py", "1", firstRunStr, req.InstanceID)
		cmd.Stdin = bytes.NewReader(payload)
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		if err := cmd.Run(); err != nil {
			log.Printf("details.py failed %v", err)
		}

	}
	w.Header().Set("Content-Type", "application/json")

	response := struct {
		Status     string `json:"status"`
		StatusCode int
	}{
		Status:     fmt.Sprintf(" Successfully blasted jds. have a good day"),
		StatusCode: 200,
	}
	json.NewEncoder(w).Encode(response)
}

func (h *Handler) SendZohoLifecycle(w http.ResponseWriter, r *http.Request) {
	// no need to check method — mux pattern "POST /seekAshLead" already enforces this

	var req BlastRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		log.Println(err)
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	firstRunStr := "false"
	if req.FirstRun {
		firstRunStr = "true"
	} //wtf
	if firstRunStr == "true" {
		for index := range req.NumberAccounts {
			fmt.Println(index)
			var JobZohoCompany []models.ZohoLifecycle
			var err error
			if index == 0 {
				JobZohoCompany, err = h.Store.SeekZohoLifecycle(true)
			} else {
				JobZohoCompany, err = h.Store.SeekZohoLifecycle(false)
			}

			if err != nil {
				log.Println(err)
				http.Error(w, "problem reading from db, could be unexpected format", http.StatusInternalServerError)
				return
			}

			payload, err := json.Marshal(JobZohoCompany)
			if err != nil {
				log.Println(err)
				http.Error(w, "failed to marshal job data", http.StatusInternalServerError)
				return
			}

			numberof := strconv.Itoa(req.NumberAccounts)
			cmd := exec.Command("python3", "/home/ubuntu/sendzoho.py", numberof, strconv.FormatBool(req.FirstRun), req.InstanceID)
			cmd.Stdin = bytes.NewReader(payload)
			cmd.Stdout = os.Stdout
			cmd.Stderr = os.Stderr

			if err := cmd.Start(); err != nil {
				log.Println(err)
				http.Error(w, "failed to start job", http.StatusInternalServerError)
				return
			}
			go func() {
				if err := cmd.Wait(); err != nil {
					log.Printf("sendzoho.py (%s) exited with error: %v", req.InstanceID, err)
				}
			}()
		}
	} else {
		JobZohoCompany, err := h.Store.SeekZohoLifecycle(false)
		if err != nil {
			log.Println(err)
			http.Error(w, "problem reading from db, could be unexpected format", http.StatusInternalServerError)
			return
		}
		if len(JobZohoCompany) == 0 {
			fmt.Println("Job Done either second last run or last run ")
			return
		}
		payload, err := json.Marshal(JobZohoCompany)
		if err != nil {
			log.Println(err)
			http.Error(w, "failed to marshal job data", http.StatusInternalServerError)
			return
		}

		numberof := strconv.Itoa(req.NumberAccounts)
		cmd := exec.Command("python3", "/home/ubuntu/sendzoho.py", numberof, strconv.FormatBool(req.FirstRun), req.InstanceID)
		cmd.Stdin = bytes.NewReader(payload)
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr

		if err := cmd.Start(); err != nil {
			log.Println(err)
			http.Error(w, "failed to start job", http.StatusInternalServerError)
			return
		}
		go func() {
			if err := cmd.Wait(); err != nil {
				log.Printf("sendzoho.py (%s) exited with error: %v", req.InstanceID, err)
			}
		}()
	}

	w.WriteHeader(http.StatusOK)
}

func (h *Handler) SendJazz(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodPost {
		http.Error(w, r.Method, http.StatusBadRequest)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}

	var req BlastRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {

		log.Println(err)
		http.Error(w, "INvalid req body", http.StatusBadRequest)
	}
	defer r.Body.Close()
	firstRunStr := "false"
	if req.FirstRun {
		firstRunStr = "true"
	}

	if firstRunStr == "true" {
		for index := range req.NumberAccounts {
			fmt.Println(index)
			Urls, err := h.Store.SendJazzCompanyQuery(req.FirstRun, req.NumberAccounts, req.InstanceID)

			if err != nil {
				http.Error(w, "Internal server error", http.StatusInternalServerError)
				return
			}
			payload, _ := json.Marshal(Urls)
			log.Printf("err=%v len=%d isNil=%v Urls=%+v", err, len(Urls), Urls == nil, Urls)

			cmd := exec.Command("python3", "/home/ubuntu/sendjazz.py", "1", firstRunStr, "")
			cmd.Stdin = bytes.NewReader(payload)
			cmd.Stdout = os.Stdout
			cmd.Stderr = os.Stderr

			if err := cmd.Run(); err != nil {
				log.Printf("details.py failed %v", err)
			}
			time.Sleep(3 * time.Second)
			fmt.Println("blasted the spot", len(payload))
		}
	} else {
		Urls, err := h.Store.SendJazzCompanyQuery(req.FirstRun, req.NumberAccounts, req.InstanceID)

		if err != nil {
			http.Error(w, "Internal server error", http.StatusInternalServerError)
			return
		}
		payload, _ := json.Marshal(Urls)

		cmd := exec.Command("python3", "/home/ubuntu/sendjazz.py", "1", firstRunStr, req.InstanceID)
		cmd.Stdin = bytes.NewReader(payload)
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		if err := cmd.Run(); err != nil {
			log.Printf("details.py failed %v", err)
		}

	}
	w.Header().Set("Content-Type", "application/json")

	response := struct {
		Status     string `json:"status"`
		StatusCode int
	}{
		Status:     fmt.Sprintf(" Successfully blasted jds. have a good day"),
		StatusCode: 200,
	}
	json.NewEncoder(w).Encode(response)
}

func (h *Handler) SendJazzLifecycle(w http.ResponseWriter, r *http.Request) {
	// no need to check method — mux pattern "POST /seekAshLead" already enforces this

	var req BlastRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		log.Println(err)
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	firstRunStr := "false"
	if req.FirstRun {
		firstRunStr = "true"
	} //wtf
	if firstRunStr == "true" {
		for index := range req.NumberAccounts {
			fmt.Println(index)
			var JobJazzCompany []models.JazzLifecycle
			var err error
			if index == 0 {
				JobJazzCompany, err = h.Store.SeekJazzLifecycle(true)
			} else {
				JobJazzCompany, err = h.Store.SeekJazzLifecycle(false)
			}

			if err != nil {
				log.Println(err)
				http.Error(w, "problem reading from db, could be unexpected format", http.StatusInternalServerError)
				return
			}

			payload, err := json.Marshal(JobJazzCompany)
			if err != nil {
				log.Println(err)
				http.Error(w, "failed to marshal job data", http.StatusInternalServerError)
				return
			}

			numberof := strconv.Itoa(req.NumberAccounts)
			cmd := exec.Command("python3", "/home/ubuntu/sendjazz.py", numberof, strconv.FormatBool(req.FirstRun), req.InstanceID)
			cmd.Stdin = bytes.NewReader(payload)
			cmd.Stdout = os.Stdout
			cmd.Stderr = os.Stderr

			if err := cmd.Start(); err != nil {
				log.Println(err)
				http.Error(w, "failed to start job", http.StatusInternalServerError)
				return
			}
			go func() {
				if err := cmd.Wait(); err != nil {
					log.Printf("sendjazz.py (%s) exited with error: %v", req.InstanceID, err)
				}
			}()
		}
	} else {
		JobJazzCompany, err := h.Store.SeekJazzLifecycle(false)
		if err != nil {
			log.Println(err)
			http.Error(w, "problem reading from db, could be unexpected format", http.StatusInternalServerError)
			return
		}
		if len(JobJazzCompany) == 0 {
			fmt.Println("Job Done either second last run or last run ")
			return
		}
		payload, err := json.Marshal(JobJazzCompany)
		if err != nil {
			log.Println(err)
			http.Error(w, "failed to marshal job data", http.StatusInternalServerError)
			return
		}

		numberof := strconv.Itoa(req.NumberAccounts)
		cmd := exec.Command("python3", "/home/ubuntu/sendjazz.py", numberof, strconv.FormatBool(req.FirstRun), req.InstanceID)
		cmd.Stdin = bytes.NewReader(payload)
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr

		if err := cmd.Start(); err != nil {
			log.Println(err)
			http.Error(w, "failed to start job", http.StatusInternalServerError)
			return
		}
		go func() {
			if err := cmd.Wait(); err != nil {
				log.Printf("sendjazz.py (%s) exited with error: %v", req.InstanceID, err)
			}
		}()
	}

	w.WriteHeader(http.StatusOK)
}

func (h *Handler) SendPin(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodPost {
		http.Error(w, r.Method, http.StatusBadRequest)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}

	var req BlastRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {

		log.Println(err)
		http.Error(w, "INvalid req body", http.StatusBadRequest)
	}
	defer r.Body.Close()
	firstRunStr := "false"
	if req.FirstRun {
		firstRunStr = "true"
	}

	if firstRunStr == "true" {
		for index := range req.NumberAccounts {
			fmt.Println(index)
			Urls, err := h.Store.SendPinCompanyQuery(req.FirstRun, req.NumberAccounts, req.InstanceID)

			if err != nil {
				http.Error(w, "Internal server error", http.StatusInternalServerError)
				return
			}
			payload, _ := json.Marshal(Urls)
			log.Printf("err=%v len=%d isNil=%v Urls=%+v", err, len(Urls), Urls == nil, Urls)

			cmd := exec.Command("python3", "/home/ubuntu/sendpin.py", "1", firstRunStr, "")
			cmd.Stdin = bytes.NewReader(payload)
			cmd.Stdout = os.Stdout
			cmd.Stderr = os.Stderr

			if err := cmd.Run(); err != nil {
				log.Printf("details.py failed %v", err)
			}
			time.Sleep(3 * time.Second)
			fmt.Println("blasted the spot", len(payload))
		}
	} else {
		Urls, err := h.Store.SendPinCompanyQuery(req.FirstRun, req.NumberAccounts, req.InstanceID)

		if err != nil {
			http.Error(w, "Internal server error", http.StatusInternalServerError)
			return
		}
		payload, _ := json.Marshal(Urls)

		cmd := exec.Command("python3", "/home/ubuntu/sendpin.py", "1", firstRunStr, req.InstanceID)
		cmd.Stdin = bytes.NewReader(payload)
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		if err := cmd.Run(); err != nil {
			log.Printf("details.py failed %v", err)
		}

	}
	w.Header().Set("Content-Type", "application/json")

	response := struct {
		Status     string `json:"status"`
		StatusCode int
	}{
		Status:     fmt.Sprintf(" Successfully blasted jds. have a good day"),
		StatusCode: 200,
	}
	json.NewEncoder(w).Encode(response)
}

func (h *Handler) SendPinLifecycle(w http.ResponseWriter, r *http.Request) {
	// no need to check method — mux pattern "POST /seekAshLead" already enforces this

	var req BlastRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		log.Println(err)
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	firstRunStr := "false"
	if req.FirstRun {
		firstRunStr = "true"
	} //wtf
	if firstRunStr == "true" {
		for index := range req.NumberAccounts {
			fmt.Println(index)
			var JobPinCompany []models.PinLifecycle
			var err error
			if index == 0 {
				JobPinCompany, err = h.Store.SeekPinLifecycle(true)
			} else {
				JobPinCompany, err = h.Store.SeekPinLifecycle(false)
			}

			if err != nil {
				log.Println(err)
				http.Error(w, "problem reading from db, could be unexpected format", http.StatusInternalServerError)
				return
			}

			payload, err := json.Marshal(JobPinCompany)
			if err != nil {
				log.Println(err)
				http.Error(w, "failed to marshal job data", http.StatusInternalServerError)
				return
			}

			numberof := strconv.Itoa(req.NumberAccounts)
			cmd := exec.Command("python3", "/home/ubuntu/sendpin.py", numberof, strconv.FormatBool(req.FirstRun), req.InstanceID)
			cmd.Stdin = bytes.NewReader(payload)
			cmd.Stdout = os.Stdout
			cmd.Stderr = os.Stderr

			if err := cmd.Start(); err != nil {
				log.Println(err)
				http.Error(w, "failed to start job", http.StatusInternalServerError)
				return
			}
			go func() {
				if err := cmd.Wait(); err != nil {
					log.Printf("sendpin.py (%s) exited with error: %v", req.InstanceID, err)
				}
			}()
		}
	} else {
		JobPinCompany, err := h.Store.SeekPinLifecycle(false)
		if err != nil {
			log.Println(err)
			http.Error(w, "problem reading from db, could be unexpected format", http.StatusInternalServerError)
			return
		}
		if len(JobPinCompany) == 0 {
			fmt.Println("Job Done either second last run or last run ")
			return
		}
		payload, err := json.Marshal(JobPinCompany)
		if err != nil {
			log.Println(err)
			http.Error(w, "failed to marshal job data", http.StatusInternalServerError)
			return
		}

		numberof := strconv.Itoa(req.NumberAccounts)
		cmd := exec.Command("python3", "/home/ubuntu/sendpin.py", numberof, strconv.FormatBool(req.FirstRun), req.InstanceID)
		cmd.Stdin = bytes.NewReader(payload)
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr

		if err := cmd.Start(); err != nil {
			log.Println(err)
			http.Error(w, "failed to start job", http.StatusInternalServerError)
			return
		}
		go func() {
			if err := cmd.Wait(); err != nil {
				log.Printf("sendpin.py (%s) exited with error: %v", req.InstanceID, err)
			}
		}()
	}

	w.WriteHeader(http.StatusOK)
}

func (h *Handler) SendVite(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodPost {
		http.Error(w, r.Method, http.StatusBadRequest)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}

	var req BlastRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {

		log.Println(err)
		http.Error(w, "INvalid req body", http.StatusBadRequest)
	}
	defer r.Body.Close()
	firstRunStr := "false"
	if req.FirstRun {
		firstRunStr = "true"
	}

	if firstRunStr == "true" {
		for index := range req.NumberAccounts {
			fmt.Println(index)
			Urls, err := h.Store.SendViteCompanyQuery(req.FirstRun, req.NumberAccounts, req.InstanceID)

			if err != nil {
				http.Error(w, "Internal server error", http.StatusInternalServerError)
				return
			}
			payload, _ := json.Marshal(Urls)
			log.Printf("err=%v len=%d isNil=%v Urls=%+v", err, len(Urls), Urls == nil, Urls)

			cmd := exec.Command("python3", "/home/ubuntu/sendvite.py", "1", firstRunStr, "")
			cmd.Stdin = bytes.NewReader(payload)
			cmd.Stdout = os.Stdout
			cmd.Stderr = os.Stderr

			if err := cmd.Run(); err != nil {
				log.Printf("details.py failed %v", err)
			}
			time.Sleep(3 * time.Second)
			fmt.Println("blasted the spot", len(payload))
		}
	} else {
		Urls, err := h.Store.SendViteCompanyQuery(req.FirstRun, req.NumberAccounts, req.InstanceID)

		if err != nil {
			http.Error(w, "Internal server error", http.StatusInternalServerError)
			return
		}
		payload, _ := json.Marshal(Urls)

		cmd := exec.Command("python3", "/home/ubuntu/sendvite.py", "1", firstRunStr, req.InstanceID)
		cmd.Stdin = bytes.NewReader(payload)
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		if err := cmd.Run(); err != nil {
			log.Printf("details.py failed %v", err)
		}

	}
	w.Header().Set("Content-Type", "application/json")

	response := struct {
		Status     string `json:"status"`
		StatusCode int
	}{
		Status:     fmt.Sprintf(" Successfully blasted jds. have a good day"),
		StatusCode: 200,
	}
	json.NewEncoder(w).Encode(response)
}

func (h *Handler) SendViteLifecycle(w http.ResponseWriter, r *http.Request) {
	// no need to check method — mux pattern "POST /seekAshLead" already enforces this

	var req BlastRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		log.Println(err)
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	firstRunStr := "false"
	if req.FirstRun {
		firstRunStr = "true"
	} //wtf
	if firstRunStr == "true" {
		for index := range req.NumberAccounts {
			fmt.Println(index)
			var JobViteCompany []models.ViteLifecycle
			var err error
			if index == 0 {
				JobViteCompany, err = h.Store.SeekViteLifecycle(true)
			} else {
				JobViteCompany, err = h.Store.SeekViteLifecycle(false)
			}

			if err != nil {
				log.Println(err)
				http.Error(w, "problem reading from db, could be unexpected format", http.StatusInternalServerError)
				return
			}

			payload, err := json.Marshal(JobViteCompany)
			if err != nil {
				log.Println(err)
				http.Error(w, "failed to marshal job data", http.StatusInternalServerError)
				return
			}

			numberof := strconv.Itoa(req.NumberAccounts)
			cmd := exec.Command("python3", "/home/ubuntu/sendvite.py", numberof, strconv.FormatBool(req.FirstRun), req.InstanceID)
			cmd.Stdin = bytes.NewReader(payload)
			cmd.Stdout = os.Stdout
			cmd.Stderr = os.Stderr

			if err := cmd.Start(); err != nil {
				log.Println(err)
				http.Error(w, "failed to start job", http.StatusInternalServerError)
				return
			}
			go func() {
				if err := cmd.Wait(); err != nil {
					log.Printf("sendvite.py (%s) exited with error: %v", req.InstanceID, err)
				}
			}()
		}
	} else {
		JobViteCompany, err := h.Store.SeekViteLifecycle(false)
		if err != nil {
			log.Println(err)
			http.Error(w, "problem reading from db, could be unexpected format", http.StatusInternalServerError)
			return
		}
		if len(JobViteCompany) == 0 {
			fmt.Println("Job Done either second last run or last run ")
			return
		}
		payload, err := json.Marshal(JobViteCompany)
		if err != nil {
			log.Println(err)
			http.Error(w, "failed to marshal job data", http.StatusInternalServerError)
			return
		}

		numberof := strconv.Itoa(req.NumberAccounts)
		cmd := exec.Command("python3", "/home/ubuntu/sendvite.py", numberof, strconv.FormatBool(req.FirstRun), req.InstanceID)
		cmd.Stdin = bytes.NewReader(payload)
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr

		if err := cmd.Start(); err != nil {
			log.Println(err)
			http.Error(w, "failed to start job", http.StatusInternalServerError)
			return
		}
		go func() {
			if err := cmd.Wait(); err != nil {
				log.Printf("sendvite.py (%s) exited with error: %v", req.InstanceID, err)
			}
		}()
	}

	w.WriteHeader(http.StatusOK)
}

func (h *Handler) SendGem(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodPost {
		http.Error(w, r.Method, http.StatusBadRequest)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}

	var req BlastRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {

		log.Println(err)
		http.Error(w, "INvalid req body", http.StatusBadRequest)
	}
	defer r.Body.Close()
	firstRunStr := "false"
	if req.FirstRun {
		firstRunStr = "true"
	}

	if firstRunStr == "true" {
		for index := range req.NumberAccounts {
			fmt.Println(index)
			Urls, err := h.Store.SendGemCompanyQuery(req.FirstRun, req.NumberAccounts, req.InstanceID)

			if err != nil {
				http.Error(w, "Internal server error", http.StatusInternalServerError)
				return
			}
			payload, _ := json.Marshal(Urls)
			log.Printf("err=%v len=%d isNil=%v Urls=%+v", err, len(Urls), Urls == nil, Urls)

			cmd := exec.Command("python3", "/home/ubuntu/sendgem.py", "1", firstRunStr, "")
			cmd.Stdin = bytes.NewReader(payload)
			cmd.Stdout = os.Stdout
			cmd.Stderr = os.Stderr

			if err := cmd.Run(); err != nil {
				log.Printf("details.py failed %v", err)
			}
			time.Sleep(3 * time.Second)
			fmt.Println("blasted the spot", len(payload))
		}
	} else {
		Urls, err := h.Store.SendGemCompanyQuery(req.FirstRun, req.NumberAccounts, req.InstanceID)

		if err != nil {
			http.Error(w, "Internal server error", http.StatusInternalServerError)
			return
		}
		payload, _ := json.Marshal(Urls)

		cmd := exec.Command("python3", "/home/ubuntu/sendgem.py", "1", firstRunStr, req.InstanceID)
		cmd.Stdin = bytes.NewReader(payload)
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		if err := cmd.Run(); err != nil {
			log.Printf("details.py failed %v", err)
		}

	}
	w.Header().Set("Content-Type", "application/json")

	response := struct {
		Status     string `json:"status"`
		StatusCode int
	}{
		Status:     fmt.Sprintf(" Successfully blasted jds. have a good day"),
		StatusCode: 200,
	}
	json.NewEncoder(w).Encode(response)
}

func (h *Handler) SendGemLifecycle(w http.ResponseWriter, r *http.Request) {
	// no need to check method — mux pattern "POST /seekAshLead" already enforces this

	var req BlastRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		log.Println(err)
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	firstRunStr := "false"
	if req.FirstRun {
		firstRunStr = "true"
	} //wtf
	if firstRunStr == "true" {
		for index := range req.NumberAccounts {
			fmt.Println(index)
			var JobGemCompany []models.GemLifecycle
			var err error
			if index == 0 {
				JobGemCompany, err = h.Store.SeekGemLifecycle(true)
			} else {
				JobGemCompany, err = h.Store.SeekGemLifecycle(false)
			}

			if err != nil {
				log.Println(err)
				http.Error(w, "problem reading from db, could be unexpected format", http.StatusInternalServerError)
				return
			}

			payload, err := json.Marshal(JobGemCompany)
			if err != nil {
				log.Println(err)
				http.Error(w, "failed to marshal job data", http.StatusInternalServerError)
				return
			}

			numberof := strconv.Itoa(req.NumberAccounts)
			cmd := exec.Command("python3", "/home/ubuntu/sendgem.py", numberof, strconv.FormatBool(req.FirstRun), req.InstanceID)
			cmd.Stdin = bytes.NewReader(payload)
			cmd.Stdout = os.Stdout
			cmd.Stderr = os.Stderr

			if err := cmd.Start(); err != nil {
				log.Println(err)
				http.Error(w, "failed to start job", http.StatusInternalServerError)
				return
			}
			go func() {
				if err := cmd.Wait(); err != nil {
					log.Printf("sendgem.py (%s) exited with error: %v", req.InstanceID, err)
				}
			}()
		}
	} else {
		JobGemCompany, err := h.Store.SeekGemLifecycle(false)
		if err != nil {
			log.Println(err)
			http.Error(w, "problem reading from db, could be unexpected format", http.StatusInternalServerError)
			return
		}
		if len(JobGemCompany) == 0 {
			fmt.Println("Job Done either second last run or last run ")
			return
		}
		payload, err := json.Marshal(JobGemCompany)
		if err != nil {
			log.Println(err)
			http.Error(w, "failed to marshal job data", http.StatusInternalServerError)
			return
		}

		numberof := strconv.Itoa(req.NumberAccounts)
		cmd := exec.Command("python3", "/home/ubuntu/sendgem.py", numberof, strconv.FormatBool(req.FirstRun), req.InstanceID)
		cmd.Stdin = bytes.NewReader(payload)
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr

		if err := cmd.Start(); err != nil {
			log.Println(err)
			http.Error(w, "failed to start job", http.StatusInternalServerError)
			return
		}
		go func() {
			if err := cmd.Wait(); err != nil {
				log.Printf("sendgem.py (%s) exited with error: %v", req.InstanceID, err)
			}
		}()
	}

	w.WriteHeader(http.StatusOK)
}

func (h *Handler) SendHome(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodPost {
		http.Error(w, r.Method, http.StatusBadRequest)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}

	var req BlastRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {

		log.Println(err)
		http.Error(w, "INvalid req body", http.StatusBadRequest)
	}
	defer r.Body.Close()
	firstRunStr := "false"
	if req.FirstRun {
		firstRunStr = "true"
	}

	if firstRunStr == "true" {
		for index := range req.NumberAccounts {
			fmt.Println(index)
			Urls, err := h.Store.SendHomeCompanyQuery(req.FirstRun, req.NumberAccounts, req.InstanceID)

			if err != nil {
				http.Error(w, "Internal server error", http.StatusInternalServerError)
				return
			}
			payload, _ := json.Marshal(Urls)
			log.Printf("err=%v len=%d isNil=%v Urls=%+v", err, len(Urls), Urls == nil, Urls)

			cmd := exec.Command("python3", "/home/ubuntu/sendhome.py", "1", firstRunStr, "")
			cmd.Stdin = bytes.NewReader(payload)
			cmd.Stdout = os.Stdout
			cmd.Stderr = os.Stderr

			if err := cmd.Run(); err != nil {
				log.Printf("details.py failed %v", err)
			}
			time.Sleep(3 * time.Second)
			fmt.Println("blasted the spot", len(payload))
		}
	} else {
		Urls, err := h.Store.SendHomeCompanyQuery(req.FirstRun, req.NumberAccounts, req.InstanceID)

		if err != nil {
			http.Error(w, "Internal server error", http.StatusInternalServerError)
			return
		}
		payload, _ := json.Marshal(Urls)

		cmd := exec.Command("python3", "/home/ubuntu/sendhome.py", "1", firstRunStr, req.InstanceID)
		cmd.Stdin = bytes.NewReader(payload)
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		if err := cmd.Run(); err != nil {
			log.Printf("details.py failed %v", err)
		}

	}
	w.Header().Set("Content-Type", "application/json")

	response := struct {
		Status     string `json:"status"`
		StatusCode int
	}{
		Status:     fmt.Sprintf(" Successfully blasted jds. have a good day"),
		StatusCode: 200,
	}
	json.NewEncoder(w).Encode(response)
}

func (h *Handler) SendHomeLifecycle(w http.ResponseWriter, r *http.Request) {
	// no need to check method — mux pattern "POST /seekAshLead" already enforces this

	var req BlastRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		log.Println(err)
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	firstRunStr := "false"
	if req.FirstRun {
		firstRunStr = "true"
	} //wtf
	if firstRunStr == "true" {
		for index := range req.NumberAccounts {
			fmt.Println(index)
			var JobHomeCompany []models.HomeLifecycle
			var err error
			if index == 0 {
				JobHomeCompany, err = h.Store.SeekHomeLifecycle(true)
			} else {
				JobHomeCompany, err = h.Store.SeekHomeLifecycle(false)
			}

			if err != nil {
				log.Println(err)
				http.Error(w, "problem reading from db, could be unexpected format", http.StatusInternalServerError)
				return
			}

			payload, err := json.Marshal(JobHomeCompany)
			if err != nil {
				log.Println(err)
				http.Error(w, "failed to marshal job data", http.StatusInternalServerError)
				return
			}

			numberof := strconv.Itoa(req.NumberAccounts)
			cmd := exec.Command("python3", "/home/ubuntu/sendhome.py", numberof, strconv.FormatBool(req.FirstRun), req.InstanceID)
			cmd.Stdin = bytes.NewReader(payload)
			cmd.Stdout = os.Stdout
			cmd.Stderr = os.Stderr

			if err := cmd.Start(); err != nil {
				log.Println(err)
				http.Error(w, "failed to start job", http.StatusInternalServerError)
				return
			}
			go func() {
				if err := cmd.Wait(); err != nil {
					log.Printf("sendhome.py (%s) exited with error: %v", req.InstanceID, err)
				}
			}()
		}
	} else {
		JobHomeCompany, err := h.Store.SeekHomeLifecycle(false)
		if err != nil {
			log.Println(err)
			http.Error(w, "problem reading from db, could be unexpected format", http.StatusInternalServerError)
			return
		}
		if len(JobHomeCompany) == 0 {
			fmt.Println("Job Done either second last run or last run ")
			return
		}
		payload, err := json.Marshal(JobHomeCompany)
		if err != nil {
			log.Println(err)
			http.Error(w, "failed to marshal job data", http.StatusInternalServerError)
			return
		}

		numberof := strconv.Itoa(req.NumberAccounts)
		cmd := exec.Command("python3", "/home/ubuntu/sendhome.py", numberof, strconv.FormatBool(req.FirstRun), req.InstanceID)
		cmd.Stdin = bytes.NewReader(payload)
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr

		if err := cmd.Start(); err != nil {
			log.Println(err)
			http.Error(w, "failed to start job", http.StatusInternalServerError)
			return
		}
		go func() {
			if err := cmd.Wait(); err != nil {
				log.Printf("sendgem.py (%s) exited with error: %v", req.InstanceID, err)
			}
		}()
	}

	w.WriteHeader(http.StatusOK)
}

func (h *Handler) SendPers(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodPost {
		http.Error(w, r.Method, http.StatusBadRequest)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}

	var req BlastRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {

		log.Println(err)
		http.Error(w, "INvalid req body", http.StatusBadRequest)
	}
	defer r.Body.Close()
	firstRunStr := "false"
	if req.FirstRun {
		firstRunStr = "true"
	}

	if firstRunStr == "true" {
		for index := range req.NumberAccounts {
			fmt.Println(index)
			Urls, err := h.Store.SendPersCompanyQuery(req.FirstRun, req.NumberAccounts, req.InstanceID)

			if err != nil {
				http.Error(w, "Internal server error", http.StatusInternalServerError)
				return
			}
			payload, _ := json.Marshal(Urls)
			log.Printf("err=%v len=%d isNil=%v Urls=%+v", err, len(Urls), Urls == nil, Urls)

			cmd := exec.Command("python3", "/home/ubuntu/sendpers.py", "1", firstRunStr, "")
			cmd.Stdin = bytes.NewReader(payload)
			cmd.Stdout = os.Stdout
			cmd.Stderr = os.Stderr

			if err := cmd.Run(); err != nil {
				log.Printf("details.py failed %v", err)
			}
			time.Sleep(3 * time.Second)
			fmt.Println("blasted the spot", len(payload))
		}
	} else {
		Urls, err := h.Store.SendPersCompanyQuery(req.FirstRun, req.NumberAccounts, req.InstanceID)

		if err != nil {
			http.Error(w, "Internal server error", http.StatusInternalServerError)
			return
		}
		payload, _ := json.Marshal(Urls)

		cmd := exec.Command("python3", "/home/ubuntu/sendpers.py", "1", firstRunStr, req.InstanceID)
		cmd.Stdin = bytes.NewReader(payload)
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		if err := cmd.Run(); err != nil {
			log.Printf("details.py failed %v", err)
		}

	}
	w.Header().Set("Content-Type", "application/json")

	response := struct {
		Status     string `json:"status"`
		StatusCode int
	}{
		Status:     fmt.Sprintf(" Successfully blasted jds. have a good day"),
		StatusCode: 200,
	}
	json.NewEncoder(w).Encode(response)
}

func (h *Handler) SendPersLifecycle(w http.ResponseWriter, r *http.Request) {
	// no need to check method — mux pattern "POST /seekAshLead" already enforces this

	var req BlastRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		log.Println(err)
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	firstRunStr := "false"
	if req.FirstRun {
		firstRunStr = "true"
	} //wtf
	if firstRunStr == "true" {
		for index := range req.NumberAccounts {
			fmt.Println(index)
			var JobPersCompany []models.PersLifecycle
			var err error
			if index == 0 {
				JobPersCompany, err = h.Store.SeekPersLifecycle(true)
			} else {
				JobPersCompany, err = h.Store.SeekPersLifecycle(false)
			}

			if err != nil {
				log.Println(err)
				http.Error(w, "problem reading from db, could be unexpected format", http.StatusInternalServerError)
				return
			}

			payload, err := json.Marshal(JobPersCompany)
			if err != nil {
				log.Println(err)
				http.Error(w, "failed to marshal job data", http.StatusInternalServerError)
				return
			}

			numberof := strconv.Itoa(req.NumberAccounts)
			cmd := exec.Command("python3", "/home/ubuntu/sendpers.py", numberof, strconv.FormatBool(req.FirstRun), req.InstanceID)
			cmd.Stdin = bytes.NewReader(payload)
			cmd.Stdout = os.Stdout
			cmd.Stderr = os.Stderr

			if err := cmd.Start(); err != nil {
				log.Println(err)
				http.Error(w, "failed to start job", http.StatusInternalServerError)
				return
			}
			go func() {
				if err := cmd.Wait(); err != nil {
					log.Printf("sendpers.py (%s) exited with error: %v", req.InstanceID, err)
				}
			}()
		}
	} else {
		JobPersCompany, err := h.Store.SeekPersLifecycle(false)
		if err != nil {
			log.Println(err)
			http.Error(w, "problem reading from db, could be unexpected format", http.StatusInternalServerError)
			return
		}
		if len(JobPersCompany) == 0 {
			fmt.Println("Job Done either second last run or last run ")
			return
		}
		payload, err := json.Marshal(JobPersCompany)
		if err != nil {
			log.Println(err)
			http.Error(w, "failed to marshal job data", http.StatusInternalServerError)
			return
		}

		numberof := strconv.Itoa(req.NumberAccounts)
		cmd := exec.Command("python3", "/home/ubuntu/sendpers.py", numberof, strconv.FormatBool(req.FirstRun), req.InstanceID)
		cmd.Stdin = bytes.NewReader(payload)
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr

		if err := cmd.Start(); err != nil {
			log.Println(err)
			http.Error(w, "failed to start job", http.StatusInternalServerError)
			return
		}
		go func() {
			if err := cmd.Wait(); err != nil {
				log.Printf("sendpers.py (%s) exited with error: %v", req.InstanceID, err)
			}
		}()
	}

	w.WriteHeader(http.StatusOK)
}

func (h *Handler) SendDov(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodPost {
		http.Error(w, r.Method, http.StatusBadRequest)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}

	var req BlastRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {

		log.Println(err)
		http.Error(w, "INvalid req body", http.StatusBadRequest)
	}
	defer r.Body.Close()
	firstRunStr := "false"
	if req.FirstRun {
		firstRunStr = "true"
	}

	if firstRunStr == "true" {
		for index := range req.NumberAccounts {
			fmt.Println(index)
			Urls, err := h.Store.SendDovCompanyQuery(req.FirstRun, req.NumberAccounts, req.InstanceID)

			if err != nil {
				http.Error(w, "Internal server error", http.StatusInternalServerError)
				return
			}
			payload, _ := json.Marshal(Urls)
			log.Printf("err=%v len=%d isNil=%v Urls=%+v", err, len(Urls), Urls == nil, Urls)

			cmd := exec.Command("python3", "/home/ubuntu/senddov.py", "1", firstRunStr, "")
			cmd.Stdin = bytes.NewReader(payload)
			cmd.Stdout = os.Stdout
			cmd.Stderr = os.Stderr

			if err := cmd.Run(); err != nil {
				log.Printf("details.py failed %v", err)
			}
			time.Sleep(3 * time.Second)
			fmt.Println("blasted the spot", len(payload))
		}
	} else {
		Urls, err := h.Store.SendDovCompanyQuery(req.FirstRun, req.NumberAccounts, req.InstanceID)

		if err != nil {
			http.Error(w, "Internal server error", http.StatusInternalServerError)
			return
		}
		payload, _ := json.Marshal(Urls)

		cmd := exec.Command("python3", "/home/ubuntu/senddov.py", "1", firstRunStr, req.InstanceID)
		cmd.Stdin = bytes.NewReader(payload)
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		if err := cmd.Run(); err != nil {
			log.Printf("details.py failed %v", err)
		}

	}
	w.Header().Set("Content-Type", "application/json")

	response := struct {
		Status     string `json:"status"`
		StatusCode int
	}{
		Status:     fmt.Sprintf(" Successfully blasted jds. have a good day"),
		StatusCode: 200,
	}
	json.NewEncoder(w).Encode(response)
}

func (h *Handler) SendDovLifecycle(w http.ResponseWriter, r *http.Request) {
	// no need to check method — mux pattern "POST /seekAshLead" already enforces this

	var req BlastRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		log.Println(err)
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	firstRunStr := "false"
	if req.FirstRun {
		firstRunStr = "true"
	} //wtf
	if firstRunStr == "true" {
		for index := range req.NumberAccounts {
			fmt.Println(index)
			var JobDovCompany []models.DovLifecycle
			var err error
			if index == 0 {
				JobDovCompany, err = h.Store.SeekDovLifecycle(true)
			} else {
				JobDovCompany, err = h.Store.SeekDovLifecycle(false)
			}

			if err != nil {
				log.Println(err)
				http.Error(w, "problem reading from db, could be unexpected format", http.StatusInternalServerError)
				return
			}

			payload, err := json.Marshal(JobDovCompany)
			if err != nil {
				log.Println(err)
				http.Error(w, "failed to marshal job data", http.StatusInternalServerError)
				return
			}

			numberof := strconv.Itoa(req.NumberAccounts)
			cmd := exec.Command("python3", "/home/ubuntu/senddov.py", numberof, strconv.FormatBool(req.FirstRun), req.InstanceID)
			cmd.Stdin = bytes.NewReader(payload)
			cmd.Stdout = os.Stdout
			cmd.Stderr = os.Stderr

			if err := cmd.Start(); err != nil {
				log.Println(err)
				http.Error(w, "failed to start job", http.StatusInternalServerError)
				return
			}
			go func() {
				if err := cmd.Wait(); err != nil {
					log.Printf("senddov.py (%s) exited with error: %v", req.InstanceID, err)
				}
			}()
		}
	} else {
		JobDovCompany, err := h.Store.SeekDovLifecycle(false)
		if err != nil {
			log.Println(err)
			http.Error(w, "problem reading from db, could be unexpected format", http.StatusInternalServerError)
			return
		}
		if len(JobDovCompany) == 0 {
			fmt.Println("Job Done either second last run or last run ")
			return
		}
		payload, err := json.Marshal(JobDovCompany)
		if err != nil {
			log.Println(err)
			http.Error(w, "failed to marshal job data", http.StatusInternalServerError)
			return
		}

		numberof := strconv.Itoa(req.NumberAccounts)
		cmd := exec.Command("python3", "/home/ubuntu/senddov.py", numberof, strconv.FormatBool(req.FirstRun), req.InstanceID)
		cmd.Stdin = bytes.NewReader(payload)
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr

		if err := cmd.Start(); err != nil {
			log.Println(err)
			http.Error(w, "failed to start job", http.StatusInternalServerError)
			return
		}
		go func() {
			if err := cmd.Wait(); err != nil {
				log.Printf("senddov.py (%s) exited with error: %v", req.InstanceID, err)
			}
		}()
	}

	w.WriteHeader(http.StatusOK)
}

func (h *Handler) SendKek(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodPost {
		http.Error(w, r.Method, http.StatusBadRequest)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}

	var req BlastRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {

		log.Println(err)
		http.Error(w, "INvalid req body", http.StatusBadRequest)
	}
	defer r.Body.Close()
	firstRunStr := "false"
	if req.FirstRun {
		firstRunStr = "true"
	}

	if firstRunStr == "true" {
		for index := range req.NumberAccounts {
			fmt.Println(index)
			Urls, err := h.Store.SendKekCompanyQuery(req.FirstRun, req.NumberAccounts, req.InstanceID)

			if err != nil {
				http.Error(w, "Internal server error", http.StatusInternalServerError)
				return
			}
			payload, _ := json.Marshal(Urls)
			log.Printf("err=%v len=%d isNil=%v Urls=%+v", err, len(Urls), Urls == nil, Urls)

			cmd := exec.Command("python3", "/home/ubuntu/sendkek.py", "1", firstRunStr, "")
			cmd.Stdin = bytes.NewReader(payload)
			cmd.Stdout = os.Stdout
			cmd.Stderr = os.Stderr

			if err := cmd.Run(); err != nil {
				log.Printf("details.py failed %v", err)
			}
			time.Sleep(3 * time.Second)
			fmt.Println("blasted the spot", len(payload))
		}
	} else {
		Urls, err := h.Store.SendKekCompanyQuery(req.FirstRun, req.NumberAccounts, req.InstanceID)

		if err != nil {
			http.Error(w, "Internal server error", http.StatusInternalServerError)
			return
		}
		payload, _ := json.Marshal(Urls)

		cmd := exec.Command("python3", "/home/ubuntu/sendkek.py", "1", firstRunStr, req.InstanceID)
		cmd.Stdin = bytes.NewReader(payload)
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		if err := cmd.Run(); err != nil {
			log.Printf("details.py failed %v", err)
		}

	}
	w.Header().Set("Content-Type", "application/json")

	response := struct {
		Status     string `json:"status"`
		StatusCode int
	}{
		Status:     fmt.Sprintf(" Successfully blasted jds. have a good day"),
		StatusCode: 200,
	}
	json.NewEncoder(w).Encode(response)
}

func (h *Handler) SendKekLifecycle(w http.ResponseWriter, r *http.Request) {
	// no need to check method — mux pattern "POST /seekAshLead" already enforces this

	var req BlastRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		log.Println(err)
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	firstRunStr := "false"
	if req.FirstRun {
		firstRunStr = "true"
	} //wtf
	if firstRunStr == "true" {
		for index := range req.NumberAccounts {
			fmt.Println(index)
			var JobDovCompany []models.KekLifecycle
			var err error
			if index == 0 {
				JobDovCompany, err = h.Store.SeekKekLifecycle(true)
			} else {
				JobDovCompany, err = h.Store.SeekKekLifecycle(false)
			}

			if err != nil {
				log.Println(err)
				http.Error(w, "problem reading from db, could be unexpected format", http.StatusInternalServerError)
				return
			}

			payload, err := json.Marshal(JobDovCompany)
			if err != nil {
				log.Println(err)
				http.Error(w, "failed to marshal job data", http.StatusInternalServerError)
				return
			}

			numberof := strconv.Itoa(req.NumberAccounts)
			cmd := exec.Command("python3", "/home/ubuntu/sendkek.py", numberof, strconv.FormatBool(req.FirstRun), req.InstanceID)
			cmd.Stdin = bytes.NewReader(payload)
			cmd.Stdout = os.Stdout
			cmd.Stderr = os.Stderr

			if err := cmd.Start(); err != nil {
				log.Println(err)
				http.Error(w, "failed to start job", http.StatusInternalServerError)
				return
			}
			go func() {
				if err := cmd.Wait(); err != nil {
					log.Printf("sendkek.py (%s) exited with error: %v", req.InstanceID, err)
				}
			}()
		}
	} else {
		JobDovCompany, err := h.Store.SeekKekLifecycle(false)
		if err != nil {
			log.Println(err)
			http.Error(w, "problem reading from db, could be unexpected format", http.StatusInternalServerError)
			return
		}
		if len(JobDovCompany) == 0 {
			fmt.Println("Job Done either second last run or last run ")
			return
		}
		payload, err := json.Marshal(JobDovCompany)
		if err != nil {
			log.Println(err)
			http.Error(w, "failed to marshal job data", http.StatusInternalServerError)
			return
		}

		numberof := strconv.Itoa(req.NumberAccounts)
		cmd := exec.Command("python3", "/home/ubuntu/sendkek.py", numberof, strconv.FormatBool(req.FirstRun), req.InstanceID)
		cmd.Stdin = bytes.NewReader(payload)
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr

		if err := cmd.Start(); err != nil {
			log.Println(err)
			http.Error(w, "failed to start job", http.StatusInternalServerError)
			return
		}
		go func() {
			if err := cmd.Wait(); err != nil {
				log.Printf("sendkek.py (%s) exited with error: %v", req.InstanceID, err)
			}
		}()
	}

	w.WriteHeader(http.StatusOK)
}

func (h *Handler) SendHrm(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodPost {
		http.Error(w, r.Method, http.StatusBadRequest)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}

	var req BlastRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {

		log.Println(err)
		http.Error(w, "INvalid req body", http.StatusBadRequest)
	}
	defer r.Body.Close()
	firstRunStr := "false"
	if req.FirstRun {
		firstRunStr = "true"
	}

	if firstRunStr == "true" {
		for index := range req.NumberAccounts {
			fmt.Println(index)
			Urls, err := h.Store.SendHrmCompanyQuery(req.FirstRun, req.NumberAccounts, req.InstanceID)

			if err != nil {
				http.Error(w, "Internal server error", http.StatusInternalServerError)
				return
			}
			payload, _ := json.Marshal(Urls)
			log.Printf("err=%v len=%d isNil=%v Urls=%+v", err, len(Urls), Urls == nil, Urls)

			cmd := exec.Command("python3", "/home/ubuntu/sendhrm.py", "1", firstRunStr, "")
			cmd.Stdin = bytes.NewReader(payload)
			cmd.Stdout = os.Stdout
			cmd.Stderr = os.Stderr

			if err := cmd.Run(); err != nil {
				log.Printf("details.py failed %v", err)
			}
			time.Sleep(3 * time.Second)
			fmt.Println("blasted the spot", len(payload))
		}
	} else {
		Urls, err := h.Store.SendHrmCompanyQuery(req.FirstRun, req.NumberAccounts, req.InstanceID)

		if err != nil {
			http.Error(w, "Internal server error", http.StatusInternalServerError)
			return
		}
		payload, _ := json.Marshal(Urls)

		cmd := exec.Command("python3", "/home/ubuntu/sendhrm.py", "1", firstRunStr, req.InstanceID)
		cmd.Stdin = bytes.NewReader(payload)
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		if err := cmd.Run(); err != nil {
			log.Printf("details.py failed %v", err)
		}

	}
	w.Header().Set("Content-Type", "application/json")

	response := struct {
		Status     string `json:"status"`
		StatusCode int
	}{
		Status:     fmt.Sprintf(" Successfully blasted jds. have a good day"),
		StatusCode: 200,
	}
	json.NewEncoder(w).Encode(response)
}

func (h *Handler) SendHrmLifecycle(w http.ResponseWriter, r *http.Request) {
	// no need to check method — mux pattern "POST /seekAshLead" already enforces this

	var req BlastRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		log.Println(err)
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	firstRunStr := "false"
	if req.FirstRun {
		firstRunStr = "true"
	} //wtf
	if firstRunStr == "true" {
		for index := range req.NumberAccounts {
			fmt.Println(index)
			var JobDovCompany []models.HrmLifecycle
			var err error
			if index == 0 {
				JobDovCompany, err = h.Store.SeekHrmLifecycle(true)
			} else {
				JobDovCompany, err = h.Store.SeekHrmLifecycle(false)
			}

			if err != nil {
				log.Println(err)
				http.Error(w, "problem reading from db, could be unexpected format", http.StatusInternalServerError)
				return
			}

			payload, err := json.Marshal(JobDovCompany)
			if err != nil {
				log.Println(err)
				http.Error(w, "failed to marshal job data", http.StatusInternalServerError)
				return
			}

			numberof := strconv.Itoa(req.NumberAccounts)
			cmd := exec.Command("python3", "/home/ubuntu/sendhrm.py", numberof, strconv.FormatBool(req.FirstRun), req.InstanceID)
			cmd.Stdin = bytes.NewReader(payload)
			cmd.Stdout = os.Stdout
			cmd.Stderr = os.Stderr

			if err := cmd.Start(); err != nil {
				log.Println(err)
				http.Error(w, "failed to start job", http.StatusInternalServerError)
				return
			}
			go func() {
				if err := cmd.Wait(); err != nil {
					log.Printf("sendhrm.py (%s) exited with error: %v", req.InstanceID, err)
				}
			}()
		}
	} else {
		JobDovCompany, err := h.Store.SeekHrmLifecycle(false)
		if err != nil {
			log.Println(err)
			http.Error(w, "problem reading from db, could be unexpected format", http.StatusInternalServerError)
			return
		}
		if len(JobDovCompany) == 0 {
			fmt.Println("Job Done either second last run or last run ")
			return
		}
		payload, err := json.Marshal(JobDovCompany)
		if err != nil {
			log.Println(err)
			http.Error(w, "failed to marshal job data", http.StatusInternalServerError)
			return
		}

		numberof := strconv.Itoa(req.NumberAccounts)
		cmd := exec.Command("python3", "/home/ubuntu/sendhrm.py", numberof, strconv.FormatBool(req.FirstRun), req.InstanceID)
		cmd.Stdin = bytes.NewReader(payload)
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr

		if err := cmd.Start(); err != nil {
			log.Println(err)
			http.Error(w, "failed to start job", http.StatusInternalServerError)
			return
		}
		go func() {
			if err := cmd.Wait(); err != nil {
				log.Printf("sendhrm.py (%s) exited with error: %v", req.InstanceID, err)
			}
		}()
	}

	w.WriteHeader(http.StatusOK)
}

func (h *Handler) SendSf(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodPost {
		http.Error(w, r.Method, http.StatusBadRequest)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}

	var req BlastRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {

		log.Println(err)
		http.Error(w, "INvalid req body", http.StatusBadRequest)
	}
	defer r.Body.Close()
	firstRunStr := "false"
	if req.FirstRun {
		firstRunStr = "true"
	}

	if firstRunStr == "true" {
		for index := range req.NumberAccounts {
			fmt.Println(index)
			Urls, err := h.Store.SendSfCompanyQuery(req.FirstRun, req.NumberAccounts, req.InstanceID)

			if err != nil {
				http.Error(w, "Internal server error", http.StatusInternalServerError)
				return
			}
			payload, _ := json.Marshal(Urls)
			log.Printf("err=%v len=%d isNil=%v Urls=%+v", err, len(Urls), Urls == nil, Urls)

			cmd := exec.Command("python3", "/home/ubuntu/sendsf.py", "1", firstRunStr, "")
			cmd.Stdin = bytes.NewReader(payload)
			cmd.Stdout = os.Stdout
			cmd.Stderr = os.Stderr

			if err := cmd.Run(); err != nil {
				log.Printf("details.py failed %v", err)
			}
			time.Sleep(3 * time.Second)
			fmt.Println("blasted the spot", len(payload))
		}
	} else {
		Urls, err := h.Store.SendSfCompanyQuery(req.FirstRun, req.NumberAccounts, req.InstanceID)

		if err != nil {
			http.Error(w, "Internal server error", http.StatusInternalServerError)
			return
		}
		payload, _ := json.Marshal(Urls)

		cmd := exec.Command("python3", "/home/ubuntu/sendsf.py", "1", firstRunStr, req.InstanceID)
		cmd.Stdin = bytes.NewReader(payload)
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		if err := cmd.Run(); err != nil {
			log.Printf("details.py failed %v", err)
		}

	}
	w.Header().Set("Content-Type", "application/json")

	response := struct {
		Status     string `json:"status"`
		StatusCode int
	}{
		Status:     fmt.Sprintf(" Successfully blasted jds. have a good day"),
		StatusCode: 200,
	}
	json.NewEncoder(w).Encode(response)
}

func (h *Handler) SendSfLifecycle(w http.ResponseWriter, r *http.Request) {
	// no need to check method — mux pattern "POST /seekAshLead" already enforces this

	var req BlastRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		log.Println(err)
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	firstRunStr := "false"
	if req.FirstRun {
		firstRunStr = "true"
	} //wtf
	if firstRunStr == "true" {
		for index := range req.NumberAccounts {
			fmt.Println(index)
			var JobDovCompany []models.SfLifecycle
			var err error
			if index == 0 {
				JobDovCompany, err = h.Store.SeekSfLifecycle(true)
			} else {
				JobDovCompany, err = h.Store.SeekSfLifecycle(false)
			}

			if err != nil {
				log.Println(err)
				http.Error(w, "problem reading from db, could be unexpected format", http.StatusInternalServerError)
				return
			}

			payload, err := json.Marshal(JobDovCompany)
			if err != nil {
				log.Println(err)
				http.Error(w, "failed to marshal job data", http.StatusInternalServerError)
				return
			}

			numberof := strconv.Itoa(req.NumberAccounts)
			cmd := exec.Command("python3", "/home/ubuntu/sendsf.py", numberof, strconv.FormatBool(req.FirstRun), req.InstanceID)
			cmd.Stdin = bytes.NewReader(payload)
			cmd.Stdout = os.Stdout
			cmd.Stderr = os.Stderr

			if err := cmd.Start(); err != nil {
				log.Println(err)
				http.Error(w, "failed to start job", http.StatusInternalServerError)
				return
			}
			go func() {
				if err := cmd.Wait(); err != nil {
					log.Printf("sendsf.py (%s) exited with error: %v", req.InstanceID, err)
				}
			}()
		}
	} else {
		JobSfCompany, err := h.Store.SeekSfLifecycle(false)
		if err != nil {
			log.Println(err)
			http.Error(w, "problem reading from db, could be unexpected format", http.StatusInternalServerError)
			return
		}
		if len(JobSfCompany) == 0 {
			fmt.Println("Job Done either second last run or last run ")
			return
		}
		payload, err := json.Marshal(JobSfCompany)
		if err != nil {
			log.Println(err)
			http.Error(w, "failed to marshal job data", http.StatusInternalServerError)
			return
		}

		numberof := strconv.Itoa(req.NumberAccounts)
		cmd := exec.Command("python3", "/home/ubuntu/sendsf.py", numberof, strconv.FormatBool(req.FirstRun), req.InstanceID)
		cmd.Stdin = bytes.NewReader(payload)
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr

		if err := cmd.Start(); err != nil {
			log.Println(err)
			http.Error(w, "failed to start job", http.StatusInternalServerError)
			return
		}
		go func() {
			if err := cmd.Wait(); err != nil {
				log.Printf("sendsf.py (%s) exited with error: %v", req.InstanceID, err)
			}
		}()
	}

	w.WriteHeader(http.StatusOK)
}

func (h *Handler) SendMana(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodPost {
		http.Error(w, r.Method, http.StatusBadRequest)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}

	var req BlastRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {

		log.Println(err)
		http.Error(w, "INvalid req body", http.StatusBadRequest)
	}
	defer r.Body.Close()
	firstRunStr := "false"
	if req.FirstRun {
		firstRunStr = "true"
	}

	if firstRunStr == "true" {
		for index := range req.NumberAccounts {
			fmt.Println(index)
			Urls, err := h.Store.SendManaCompanyQuery(req.FirstRun, req.NumberAccounts, req.InstanceID)

			if err != nil {
				http.Error(w, "Internal server error", http.StatusInternalServerError)
				return
			}
			payload, _ := json.Marshal(Urls)
			log.Printf("err=%v len=%d isNil=%v Urls=%+v", err, len(Urls), Urls == nil, Urls)

			cmd := exec.Command("python3", "/home/ubuntu/sendmana.py", "1", firstRunStr, "")
			cmd.Stdin = bytes.NewReader(payload)
			cmd.Stdout = os.Stdout
			cmd.Stderr = os.Stderr

			if err := cmd.Run(); err != nil {
				log.Printf("details.py failed %v", err)
			}
			time.Sleep(3 * time.Second)
			fmt.Println("blasted the spot", len(payload))
		}
	} else {
		Urls, err := h.Store.SendManaCompanyQuery(req.FirstRun, req.NumberAccounts, req.InstanceID)

		if err != nil {
			http.Error(w, "Internal server error", http.StatusInternalServerError)
			return
		}
		payload, _ := json.Marshal(Urls)

		cmd := exec.Command("python3", "/home/ubuntu/sendmana.py", "1", firstRunStr, req.InstanceID)
		cmd.Stdin = bytes.NewReader(payload)
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		if err := cmd.Run(); err != nil {
			log.Printf("details.py failed %v", err)
		}

	}
	w.Header().Set("Content-Type", "application/json")

	response := struct {
		Status     string `json:"status"`
		StatusCode int
	}{
		Status:     fmt.Sprintf(" Successfully blasted jds. have a good day"),
		StatusCode: 200,
	}
	json.NewEncoder(w).Encode(response)
}

func (h *Handler) SendManaLifecycle(w http.ResponseWriter, r *http.Request) {
	// no need to check method — mux pattern "POST /seekAshLead" already enforces this

	var req BlastRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		log.Println(err)
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	firstRunStr := "false"
	if req.FirstRun {
		firstRunStr = "true"
	} //wtf
	if firstRunStr == "true" {
		for index := range req.NumberAccounts {
			fmt.Println(index)
			var JobDovCompany []models.ManaLifecycle
			var err error
			if index == 0 {
				JobDovCompany, err = h.Store.SeekManaLifecycle(true)
			} else {
				JobDovCompany, err = h.Store.SeekManaLifecycle(false)
			}

			if err != nil {
				log.Println(err)
				http.Error(w, "problem reading from db, could be unexpected format", http.StatusInternalServerError)
				return
			}

			payload, err := json.Marshal(JobDovCompany)
			if err != nil {
				log.Println(err)
				http.Error(w, "failed to marshal job data", http.StatusInternalServerError)
				return
			}

			numberof := strconv.Itoa(req.NumberAccounts)
			cmd := exec.Command("python3", "/home/ubuntu/sendmana.py", numberof, strconv.FormatBool(req.FirstRun), req.InstanceID)
			cmd.Stdin = bytes.NewReader(payload)
			cmd.Stdout = os.Stdout
			cmd.Stderr = os.Stderr

			if err := cmd.Start(); err != nil {
				log.Println(err)
				http.Error(w, "failed to start job", http.StatusInternalServerError)
				return
			}
			go func() {
				if err := cmd.Wait(); err != nil {
					log.Printf("sendmana.py (%s) exited with error: %v", req.InstanceID, err)
				}
			}()
		}
	} else {
		JobSfCompany, err := h.Store.SeekManaLifecycle(false)
		if err != nil {
			log.Println(err)
			http.Error(w, "problem reading from db, could be unexpected format", http.StatusInternalServerError)
			return
		}
		if len(JobSfCompany) == 0 {
			fmt.Println("Job Done either second last run or last run ")
			return
		}
		payload, err := json.Marshal(JobSfCompany)
		if err != nil {
			log.Println(err)
			http.Error(w, "failed to marshal job data", http.StatusInternalServerError)
			return
		}

		numberof := strconv.Itoa(req.NumberAccounts)
		cmd := exec.Command("python3", "/home/ubuntu/sendmana.py", numberof, strconv.FormatBool(req.FirstRun), req.InstanceID)
		cmd.Stdin = bytes.NewReader(payload)
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr

		if err := cmd.Start(); err != nil {
			log.Println(err)
			http.Error(w, "failed to start job", http.StatusInternalServerError)
			return
		}
		go func() {
			if err := cmd.Wait(); err != nil {
				log.Printf("sendmana.py (%s) exited with error: %v", req.InstanceID, err)
			}
		}()
	}

	w.WriteHeader(http.StatusOK)
}

// like deed blaster but for spot
func (h *Handler) SendIcim(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodPost {
		http.Error(w, r.Method, http.StatusBadRequest)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}

	var req BlastRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {

		log.Println(err)
		http.Error(w, "INvalid req body", http.StatusBadRequest)
	}
	defer r.Body.Close()
	firstRunStr := "false"
	if req.FirstRun {
		firstRunStr = "true"
	}

	if firstRunStr == "true" {
		for index := range req.NumberAccounts {
			fmt.Println(index)
			Urls, err := h.Store.SendIcimCompanyQuery(req.FirstRun, req.NumberAccounts, req.InstanceID)

			if err != nil {
				http.Error(w, "Internal server error", http.StatusInternalServerError)
				return
			}
			payload, _ := json.Marshal(Urls)
			log.Printf("err=%v len=%d isNil=%v Urls=%+v", err, len(Urls), Urls == nil, Urls)

			cmd := exec.Command("python3", "/home/ubuntu/sendicim.py", "1", firstRunStr, "")
			cmd.Stdin = bytes.NewReader(payload)
			cmd.Stdout = os.Stdout
			cmd.Stderr = os.Stderr

			if err := cmd.Run(); err != nil {
				log.Printf("details.py failed %v", err)
			}
			time.Sleep(3 * time.Second)
			fmt.Println("blasted the spot", len(payload))
		}
	} else {
		Urls, err := h.Store.SendIcimCompanyQuery(req.FirstRun, req.NumberAccounts, req.InstanceID)

		if err != nil {
			http.Error(w, "Internal server error", http.StatusInternalServerError)
			return
		}
		payload, _ := json.Marshal(Urls)

		cmd := exec.Command("python3", "/home/ubuntu/sendicim.py", "1", firstRunStr, req.InstanceID)
		cmd.Stdin = bytes.NewReader(payload)
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		if err := cmd.Run(); err != nil {
			log.Printf("details.py failed %v", err)
		}

	}
	w.Header().Set("Content-Type", "application/json")

	response := struct {
		Status     string `json:"status"`
		StatusCode int
	}{
		Status:     fmt.Sprintf(" Successfully blasted jds. have a good day"),
		StatusCode: 200,
	}
	json.NewEncoder(w).Encode(response)
}

func (h *Handler) SendIcimLifecycle(w http.ResponseWriter, r *http.Request) {
	// no need to check method — mux pattern "POST /seekAshLead" already enforces this

	var req BlastRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		log.Println(err)
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	firstRunStr := "false"
	if req.FirstRun {
		firstRunStr = "true"
	} //wtf
	if firstRunStr == "true" {
		for index := range req.NumberAccounts {
			fmt.Println(index)
			var JobDovCompany []models.IcimLifecycle
			var err error
			if index == 0 {
				JobDovCompany, err = h.Store.SeekIcimLifecycle(true)
			} else {
				JobDovCompany, err = h.Store.SeekIcimLifecycle(false)
			}

			if err != nil {
				log.Println(err)
				http.Error(w, "problem reading from db, could be unexpected format", http.StatusInternalServerError)
				return
			}

			payload, err := json.Marshal(JobDovCompany)
			if err != nil {
				log.Println(err)
				http.Error(w, "failed to marshal job data", http.StatusInternalServerError)
				return
			}

			numberof := strconv.Itoa(req.NumberAccounts)
			cmd := exec.Command("python3", "/home/ubuntu/sendicim.py", numberof, strconv.FormatBool(req.FirstRun), req.InstanceID)
			cmd.Stdin = bytes.NewReader(payload)
			cmd.Stdout = os.Stdout
			cmd.Stderr = os.Stderr

			if err := cmd.Start(); err != nil {
				log.Println(err)
				http.Error(w, "failed to start job", http.StatusInternalServerError)
				return
			}
			go func() {
				if err := cmd.Wait(); err != nil {
					log.Printf("sendicim.py (%s) exited with error: %v", req.InstanceID, err)
				}
			}()
		}
	} else {
		JobSfCompany, err := h.Store.SeekIcimLifecycle(false)
		if err != nil {
			log.Println(err)
			http.Error(w, "problem reading from db, could be unexpected format", http.StatusInternalServerError)
			return
		}
		if len(JobSfCompany) == 0 {
			fmt.Println("Job Done either second last run or last run ")
			return
		}
		payload, err := json.Marshal(JobSfCompany)
		if err != nil {
			log.Println(err)
			http.Error(w, "failed to marshal job data", http.StatusInternalServerError)
			return
		}

		numberof := strconv.Itoa(req.NumberAccounts)
		cmd := exec.Command("python3", "/home/ubuntu/sendicim.py", numberof, strconv.FormatBool(req.FirstRun), req.InstanceID)
		cmd.Stdin = bytes.NewReader(payload)
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr

		if err := cmd.Start(); err != nil {
			log.Println(err)
			http.Error(w, "failed to start job", http.StatusInternalServerError)
			return
		}
		go func() {
			if err := cmd.Wait(); err != nil {
				log.Printf("sendicim.py (%s) exited with error: %v", req.InstanceID, err)
			}
		}()
	}

	w.WriteHeader(http.StatusOK)
}

// like deed blaster but for spot
func (h *Handler) SpotAdzuBlaster(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodPost {
		http.Error(w, r.Method, http.StatusBadRequest)
		http.Error(w, "method not allowed ", http.StatusMethodNotAllowed)
	}

	var req BlastRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		log.Println(err)
		http.Error(w, "Invalid Request body", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	SearchTerms, err := h.Store.GetSearchTerms(req.FirstRun, req.NumberAccounts, "SEARCH_TERM_ADZU")

	if err != nil {
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	if SearchTerms == nil {
		fmt.Println("Job Done either second last run or last run ")
		return
	}

	fmt.Println("here is your data", SearchTerms, len(SearchTerms))

	//SendToScroller(SearchTerms)
	//SendToScrollersqs(SearchTerms)
	firstRunStr := "no"
	if req.FirstRun {
		firstRunStr = "yes"
	}
	// if err := SummonSpot(SearchTerms[0], req.InstanceID, firstRunStr); err != nil {
	// 	log.Println(err)
	// 	http.Error(w, "Problem summoning spot instance", http.StatusInternalServerError)
	// 	return
	// }
	payload, err := SummonSpotv2(SearchTerms, req.InstanceID, firstRunStr, "/home/ubuntu/sendadzu.py")
	if err != nil {
		log.Println(err)
		http.Error(w, "Problem summoning spot instance", http.StatusInternalServerError)
		return
	}

	fmt.Println("blasted the spot", len(payload))

	w.Header().Set("Content-Type", "application/json")

	response := struct {
		Status     string `json:"status"`
		StatusCode int
	}{
		Status:     fmt.Sprintf(" Successfully blasted summonspot. have a good day"),
		StatusCode: 200,
	}

	json.NewEncoder(w).Encode(response)
}

// like deed blaster but for spot
func (h *Handler) SpotCvlibBlaster(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodPost {
		http.Error(w, r.Method, http.StatusBadRequest)
		http.Error(w, "method not allowed ", http.StatusMethodNotAllowed)
	}

	var req BlastRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		log.Println(err)
		http.Error(w, "Invalid Request body", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	SearchTerms, err := h.Store.GetSearchTerms(req.FirstRun, req.NumberAccounts, "SEARCH_TERM_CVLIB")

	if err != nil {
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	if SearchTerms == nil {
		fmt.Println("Job Done either second last run or last run ")
		return
	}

	fmt.Println("here is your data", SearchTerms, len(SearchTerms))

	//SendToScroller(SearchTerms)
	//SendToScrollersqs(SearchTerms)
	firstRunStr := "no"
	if req.FirstRun {
		firstRunStr = "yes"
	}
	// if err := SummonSpot(SearchTerms[0], req.InstanceID, firstRunStr); err != nil {
	// 	log.Println(err)
	// 	http.Error(w, "Problem summoning spot instance", http.StatusInternalServerError)
	// 	return
	// }
	payload, err := SummonSpotv2(SearchTerms, req.InstanceID, firstRunStr, "/home/ubuntu/sendcvlib.py")
	if err != nil {
		log.Println(err)
		http.Error(w, "Problem summoning spot instance", http.StatusInternalServerError)
		return
	}

	fmt.Println("blasted the spot", len(payload))

	w.Header().Set("Content-Type", "application/json")

	response := struct {
		Status     string `json:"status"`
		StatusCode int
	}{
		Status:     fmt.Sprintf(" Successfully blasted summonspot. have a good day"),
		StatusCode: 200,
	}

	json.NewEncoder(w).Encode(response)
}

// like deed blaster but for spot
func (h *Handler) SpotTotalBlaster(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodPost {
		http.Error(w, r.Method, http.StatusBadRequest)
		http.Error(w, "method not allowed ", http.StatusMethodNotAllowed)
	}

	var req BlastRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		log.Println(err)
		http.Error(w, "Invalid Request body", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	SearchTerms, err := h.Store.GetSearchTerms(req.FirstRun, req.NumberAccounts, "SEARCH_TERM_TOTAL")

	if err != nil {
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	if SearchTerms == nil {
		fmt.Println("Job Done either second last run or last run ")
		return
	}

	fmt.Println("here is your data", SearchTerms, len(SearchTerms))

	//SendToScroller(SearchTerms)
	//SendToScrollersqs(SearchTerms)
	firstRunStr := "no"
	if req.FirstRun {
		firstRunStr = "yes"
	}
	// if err := SummonSpot(SearchTerms[0], req.InstanceID, firstRunStr); err != nil {
	// 	log.Println(err)
	// 	http.Error(w, "Problem summoning spot instance", http.StatusInternalServerError)
	// 	return
	// }
	payload, err := SummonSpotv2(SearchTerms, req.InstanceID, firstRunStr, "/home/ubuntu/sendtotal.py")
	if err != nil {
		log.Println(err)
		http.Error(w, "Problem summoning spot instance", http.StatusInternalServerError)
		return
	}

	fmt.Println("blasted the spot", len(payload))

	w.Header().Set("Content-Type", "application/json")

	response := struct {
		Status     string `json:"status"`
		StatusCode int
	}{
		Status:     fmt.Sprintf(" Successfully blasted summonspot. have a good day"),
		StatusCode: 200,
	}

	json.NewEncoder(w).Encode(response)
}

func (h *Handler) SqsBlasterReed(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodPost {
		http.Error(w, r.Method, http.StatusBadRequest)
		http.Error(w, "method not allowed ", http.StatusMethodNotAllowed)
	}

	body, err := io.ReadAll(r.Body)

	if err != nil {
		http.Error(w, "Invalid requestr body", http.StatusBadRequest)
	}
	defer r.Body.Close()

	first_run_and_number_accounts := string(body)
	first_run := false
	number_accounts := 0
	//TODO dont use data for identification use something else
	if strings.Contains(first_run_and_number_accounts, "first") {

		first_run = true
		number_accounts, err = strconv.Atoi(strings.Split(first_run_and_number_accounts, " ")[1])

		if err != nil {
			log.Println(err)
			http.Error(w, "Problem executing most likely data in unexpected format", http.StatusInternalServerError)
		}

	} else {
		number_accounts, err = strconv.Atoi(first_run_and_number_accounts)
		if err != nil {
			log.Println(err)
			http.Error(w, "Problem executing most likely data in unexpected format", http.StatusInternalServerError)
		}
	}

	fmt.Println(first_run_and_number_accounts)

	SearchTerms, err := h.Store.GetSearchTerms(first_run, number_accounts, "SEARCH_TERM_REED")

	if err != nil {
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	if SearchTerms == nil {
		fmt.Println("Job Done either second last run or last run ")
		return
	}

	fmt.Println("here is your data", SearchTerms, len(SearchTerms))

	payload := SendToSqsReed(SearchTerms)

	w.Header().Set("Content-Type", "application/json")

	response := struct {
		Status     string `json:"status"`
		StatusCode int
	}{
		Status:     fmt.Sprintf(" Successfully blasted sqs. have a good day %d", len(payload)),
		StatusCode: 200,
	}

	json.NewEncoder(w).Encode(response)

}

func SendToSqsReed(SearchTerms []sqlconnect.SearchTerm) []byte {
	payload, _ := json.Marshal(SearchTerms)

	cmd := exec.Command("python3", "/home/ubuntu/sqsblasterreed.py")

	cmd.Stdin = bytes.NewReader(payload)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		log.Printf("sqsblaster.py failed %v", err)
	}
	return payload
}
