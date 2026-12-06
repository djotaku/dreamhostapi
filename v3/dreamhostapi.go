// Package dreamhostapi contains functions for interacting with the Dreamhost API.
package dreamhostapi

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const apiURLBase = "https://api.dreamhost.com/v1"

type DreamhostAPIError string

func (apiErr DreamhostAPIError) Error() string {
	return string(apiErr)
}

// dnsRecords holds an array of DnsRecord structs returned by the Dreamhost API
type DnsRecords struct {
	Data   []DnsRecord `json:"data"`
	Result string      `json:"result"`
}

// DnsRecord is a DNS Record on Dreamhost
type DnsRecord struct {
	Record    string // the URL
	Zone      string // This is the base of the URL. If Record is www.google.com, Zone is google.com
	Value     string // this is what the zone points to - usually IP address
	Editable  string // 0 or 1 value, but comes back as a string
	ZoneType  string `json:"type"` // zone type: A,CNAME,NS,NAPTR,SRV,TXT, or AAAA
	Comment   string // comment that can be added to a record
	AccountId string `json:"account_id"` // the account associated with this record
}

func (r DnsRecord) String() string {
	return fmt.Sprintf("\nRecord (URL): %s in Zone: %s. \nIt points to %s. \nZone Type: %s \nIs it Editable? %s. \nIt Belongs to: %s. \nComment: %s\n", r.Record, r.Zone, r.Value, r.ZoneType, r.Editable, r.AccountId, r.Comment)
}

// A commandResult200 holds the JSON result from a 200 result.
type commandResult200 struct {
	Data   string `json:"data"`   // A string representing what happened, eg "record_added".
	Result string `json:"result"` // A string representing whether the API was successfully.
}

// A commandResult202 holds the JSON result form a 202 result
type commandResult202 struct {
	Status      string `json:"status"`      // A string representing the status of the task
	TaskId      string `json:"taskId"`      // A string representing a task ID of the request
	CreatedAt   string `json:"createdAt"`   // A timezone-aware date and time of the creation
	CompletedAt string `json:"completedAt"` // When the task was completed, might be "null"-value
}

// submitDreamhostCommand returns the response from the Dreamhost API as JSON as well as any errors.
// In the case of any errors (eg web access) it returns an empty string.
// The command map is essentially a map in which the keys correspond to the items that can be edited by the API.
// As of now, all [Dreamhost DNS commands] are implemented.
//
// [Dreamhost DNS commands]: https://developers.dreamhost.com/#tag/dns-overview
func submitDreamhostCommand(endpoint string, verb string, parameters map[string]string, headers map[string]string, payload *strings.Reader, apiKey string) (string, error) {
	var dreamhostResponse string

	queryParameters := url.Values{}
	queryParameters.Set("key", apiKey)
	for key, value := range parameters {
		queryParameters.Add(key, value)
	}
	fullURL := apiURLBase + endpoint + queryParameters.Encode()
	request, _ := http.NewRequest(verb, fullURL, payload)
	for key, value := range headers {
		request.Header.Add(key, value)
	}
	result, err := http.DefaultClient.Do(request)
	//dreamhostResponse, statusCode, err := WebGet(fullURL)
	if err != nil { // there was an error at the web level.
		return dreamhostResponse, err
	}

	defer result.Body.Close()
	byteResponse, err := io.ReadAll(result.Body)
	dreamhostResponse = string(byteResponse)
	statusCode := result.StatusCode
	if statusCode == 429 {
		fmt.Println("Rate limit hit. Pausing execution for 10 minutes.")
		time.Sleep(600 * time.Second)
		dreamhostResponse, err = submitDreamhostCommand(endpoint, verb, parameters, headers, payload, apiKey)
	}
	return dreamhostResponse, err
}

// getDNSRecords returns a DnsRecords struct containing all of the DNS records that correspond to this apiKey and any errors.
// It returns an empty struct in the case of any errors in the web-layer, JSON demarshalling, or API non-success result.
// parameters are "name" and an string of record names to filter (separated by a comma). And "type" and an string of arrary DNS record types to filter (separated by a comma). Provide empty arrays if you do not wish to filter.
func GetDNSRecords(apiKey string, domain string, parameters map[string]string) (DnsRecords, error) {

	var emptyRecords DnsRecords
	endpoint := "dns/" + domain + "?"
	headers := map[string]string{"Authorization": apiKey}
	payload := strings.NewReader("")
	cmdResult, err := submitDreamhostCommand(endpoint, "GET", parameters, headers, payload, apiKey)
	if err != nil {
		return emptyRecords, err // will already be the empty record
	}
	var dnsRecordList DnsRecords
	err = json.Unmarshal([]byte(cmdResult), &dnsRecordList)
	if err != nil {
		return emptyRecords, err // there was an error at the JSON unmarshalling level
	}
	if dnsRecordList.Result != "success" { // we hit the API successfully, but did not get back JSON successfully. eg: bad APIKey.
		return emptyRecords, err
	}
	return dnsRecordList, err
}
