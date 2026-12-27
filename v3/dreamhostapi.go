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

	"github.com/google/uuid"
)

const apiURLBase = "https://api.dreamhost.com/v1/"

type DreamhostAPIError string

func (apiErr DreamhostAPIError) Error() string {
	return string(apiErr)
}

// dnsRecords holds an array of DnsRecord structs returned by the Dreamhost API
type DnsRecords struct {
	Data   []DnsRecord `json:"data"`
	Result string      `json:"result"`
}

type Field struct {
	Ip string `json:"ip"` // IP address for ipv4
}

// DnsRecord is a DNS Record on Dreamhost
type DnsRecord struct {
	Name        string // the URL
	Domain      string // This is the base of the URL. If Record is www.google.com, Zone is google.com
	Type        string `json:"type"` // zone type: A,CNAME,NS,NAPTR,SRV,TXT, or AAAA
	Value       string // this is what the zone points to - usually IP address
	Fields      Field  // ipv4
	IsProtected bool   // whether the reord is managed by DreamHost and can be modified directly
	ManagedBy   any    // string or null
}

func (r DnsRecord) String() string {
	return fmt.Sprintf("\nRecord (URL): %s in Zone: %s. \nIt points to %s. \nZone Type: %s \nIs it Editable? %t.", r.Name, r.Domain, r.Value, r.Type, r.IsProtected)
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

func (r commandResult202) String() string {
	return fmt.Sprintf("\nStatus: %s\n TaskID: %s\n CreatedAt: %s\nCompletedAT: %s", r.Status, r.TaskId, r.CreatedAt, r.CompletedAt)

}

type details400 struct {
	Field   string
	Code    string
	Message string
}

type commandResult400 struct {
	Code          string
	Message       string
	CorrelationID string
	Details       []details400
}

func (r commandResult400) String() string {
	return fmt.Sprintf("\nYour command got an error 404. Here is the information:\nCode: %s\n Message: %s. \nCorrelation ID %s. \nDetails: %v \n", r.Code, r.Message, r.CorrelationID, r.Details)
}

type commandResult401404500503 struct {
	Code          string
	Message       string
	CorrelationID string
}

type commandResult403 struct {
	Code                string
	Message             string
	CorrelationID       string
	RequiredPermissions []string
}

// submitDreamhostCommand returns the response from the Dreamhost API as JSON as well as any errors.
// In the case of any errors (eg web access) it returns an empty string.
// The command map is essentially a map in which the keys correspond to the items that can be edited by the API.
// As of now, all [Dreamhost DNS commands] are implemented.
//
// [Dreamhost DNS commands]: https://developers.dreamhost.com/#tag/dns-overview
func submitDreamhostCommand(endpoint string, verb string, parameters map[string]string, headers map[string]string, payload *strings.Reader, apiKey string) (string, int, error) {
	var dreamhostResponse string

	queryParameters := url.Values{}
	for key, value := range parameters {
		queryParameters.Add(key, value)
	}
	fullURL := apiURLBase + endpoint
	if len(parameters) > 0 {
		fullURL += "?" + queryParameters.Encode()
	}
	request, _ := http.NewRequest(verb, fullURL, payload)
	for key, value := range headers {
		request.Header.Add(key, value)
	}
	result, err := http.DefaultClient.Do(request)
	if err != nil { // there was an error at the web level.
		return dreamhostResponse, 0, err
	}

	defer result.Body.Close()
	byteResponse, err := io.ReadAll(result.Body)
	dreamhostResponse = string(byteResponse)
	statusCode := result.StatusCode
	if statusCode == 429 {
		fmt.Println("Rate limit hit. Pausing execution for 10 minutes.")
		time.Sleep(600 * time.Second)
		payload.Seek(0, io.SeekStart)
		dreamhostResponse, statusCode, err = submitDreamhostCommand(endpoint, verb, parameters, headers, payload, apiKey)
	}
	return dreamhostResponse, statusCode, err
}

// getDNSRecords returns a DnsRecords struct containing all of the DNS records that correspond to this apiKey and specified domain and any errors.
// It returns an empty struct in the case of any errors in the web-layer, JSON demarshalling, or API non-success result.
// parameters are "name" and an string of record names to filter (separated by a comma and there can be no space after the commma). And "type" and an string of arrary DNS record types to filter (separated by a comma and there can be no space after the comma). Provide empty arrays if you do not wish to filter.
func GetDNSRecords(apiKey string, domain string, parameters map[string]string) (DnsRecords, error) {

	var emptyRecords DnsRecords
	endpoint := "dns/" + domain
	headers := map[string]string{"Authorization": "Bearer " + apiKey}
	payload := strings.NewReader("")
	cmdResult, statusCode, err := submitDreamhostCommand(endpoint, "GET", parameters, headers, payload, apiKey)
	if err != nil {
		return emptyRecords, err // will already be the empty record
	}
	switch statusCode {

	case 200:

		var dnsRecordList DnsRecords
		err = json.Unmarshal([]byte(cmdResult), &dnsRecordList)
		if err != nil {
			fmt.Println("error with marshalling JSON")
			return emptyRecords, err // there was an error at the JSON unmarshalling level
		}

		return dnsRecordList, err
	case 400:
		var error400 commandResult400
		err = json.Unmarshal([]byte(cmdResult), &error400)
		if err != nil {
			fmt.Println("error with marshalling 400 JSON")
			return emptyRecords, err // there was an error at the JSON unmarshalling level
		}
		fmt.Printf("%s", error400) // may eventually make this just log or may leave as printed. Unsure right now
		return emptyRecords, fmt.Errorf("Status code: 400. Code: %s; Message: %s; Correlation ID: %s; Details: %v", error400.Code, error400.Message, error400.CorrelationID, error400.Details)
	case 401:
		var error401 commandResult401404500503
		err = json.Unmarshal([]byte(cmdResult), &error401)
		if err != nil {
			fmt.Println("error with marshalling 401 JSON")
			return emptyRecords, err // there was an error at the JSON unmarshalling level
		}
		fmt.Printf("%v", error401) // may eventually make this just log or may leave as printed. Unsure right now
		return emptyRecords, fmt.Errorf("Status code: 401. Code: %s; Message: %s; Correlation ID: %s", error401.Code, error401.Message, error401.CorrelationID)
	case 403:
		var error403 commandResult403
		err = json.Unmarshal([]byte(cmdResult), &error403)
		if err != nil {
			fmt.Println("error with marshalling 403 JSON")
			return emptyRecords, err // there was an error at the JSON unmarshalling level
		}
		fmt.Printf("%v", error403) // may eventually make this just log or may leave as printed. Unsure right now
		return emptyRecords, fmt.Errorf("Status code: 403. Code: %s; Message: %s; Correlation ID: %s; Required Permissions: %v", error403.Code, error403.Message, error403.CorrelationID, error403.RequiredPermissions)
	case 404:
		var error404 commandResult401404500503
		err = json.Unmarshal([]byte(cmdResult), &error404)
		if err != nil {
			fmt.Println("error with marshalling 404 JSON")
			return emptyRecords, err // there was an error at the JSON unmarshalling level
		}
		fmt.Printf("%v", error404) // may eventually make this just log or may leave as printed. Unsure right now
		return emptyRecords, fmt.Errorf("Status code: 404. Code: %s; Message: %s; Correlation ID: %s", error404.Code, error404.Message, error404.CorrelationID)
	case 500:
		var error500 commandResult401404500503
		err = json.Unmarshal([]byte(cmdResult), &error500)
		if err != nil {
			fmt.Println("error with marshalling 500 JSON")
			return emptyRecords, err // there was an error at the JSON unmarshalling level
		}
		fmt.Printf("%v", error500) // may eventually make this just log or may leave as printed. Unsure right now
		return emptyRecords, fmt.Errorf("Status code: 500. Code: %s; Message: %s; Correlation ID: %s", error500.Code, error500.Message, error500.CorrelationID)
	case 503:
		var error503 commandResult401404500503
		err = json.Unmarshal([]byte(cmdResult), &error503)
		if err != nil {
			fmt.Println("error with marshalling 503 JSON")
			return emptyRecords, err // there was an error at the JSON unmarshalling level
		}
		fmt.Printf("%v", error503) // may eventually make this just log or may leave as printed. Unsure right now
		return emptyRecords, fmt.Errorf("Status code: 503. Code: %s; Message: %s; Correlation ID: %s", error503.Code, error503.Message, error503.CorrelationID)
	}
	return emptyRecords, err // I think we should not get here once I am done with all the case statements
}

type DNSRecordInput struct {
	Name   string `json:"name"`   // the part that is the leftmost in a URL - eg the www to www.google.com
	Type   string `json:"type"`   // A, AAA, etc
	Fields Field  `json:"fields"` // the IP address
}

type DNSRecordInputArray struct {
	Records []DNSRecordInput `json:"records"`
}

func CreateDNSRecord(apiKey string, domain string, recordsToUpdate []DNSRecordInput) (commandResult202, error) {
	var dummyResult commandResult202
	endpoint := "dns/" + domain
	idempotencyKey := uuid.New()
	headers := map[string]string{"Authorization": "Bearer " + apiKey,
		"Idempotency-Key": idempotencyKey.String(),
		"Content-Type":    "application/json",
	}

	body := DNSRecordInputArray{Records: make([]DNSRecordInput, 0, len(recordsToUpdate))}
	for _, record := range recordsToUpdate {
		body.Records = append(body.Records, DNSRecordInput{
			Name:   record.Name,
			Type:   record.Type,
			Fields: Field{Ip: record.Fields.Ip},
		})
	}
	payloadBytes, err := json.Marshal(body)
	if err != nil {
		return dummyResult, err
	}
	payload := strings.NewReader(string(payloadBytes))

	cmdResult, statusCode, err := submitDreamhostCommand(endpoint, "POST", nil, headers, payload, apiKey)
	if err != nil {
		return dummyResult, err // will already be the empty record
	}
	switch statusCode {
	case 202:
		var successResult commandResult202
		err = json.Unmarshal([]byte(cmdResult), &successResult)
		if err != nil {
			fmt.Println("error with marshalling JSON")
			return dummyResult, err // there was an error at the JSON unmarshalling level
		}
		return successResult, err
	case 400:
		var error400 commandResult400
		err = json.Unmarshal([]byte(cmdResult), &error400)
		if err != nil {
			fmt.Println("error with marshalling 400 JSON")
			return dummyResult, err // there was an error at the JSON unmarshalling level
		}
		fmt.Printf("%s", error400) // may eventually make this just log or may leave as printed. Unsure right now
		return dummyResult, fmt.Errorf("Status code: 400. Code: %s; Message: %s; Correlation ID: %s; Details: %v", error400.Code, error400.Message, error400.CorrelationID, error400.Details)
	case 401:
		var error401 commandResult401404500503
		err = json.Unmarshal([]byte(cmdResult), &error401)
		if err != nil {
			fmt.Println("error with marshalling 401 JSON")
			return dummyResult, err // there was an error at the JSON unmarshalling level
		}
		fmt.Printf("%v", error401) // may eventually make this just log or may leave as printed. Unsure right now
		return dummyResult, fmt.Errorf("Status code: 401. Code: %s; Message: %s; Correlation ID: %s", error401.Code, error401.Message, error401.CorrelationID)
	case 403:
		var error403 commandResult403
		err = json.Unmarshal([]byte(cmdResult), &error403)
		if err != nil {
			fmt.Println("error with marshalling 403 JSON")
			return dummyResult, err // there was an error at the JSON unmarshalling level
		}
		fmt.Printf("%v", error403) // may eventually make this just log or may leave as printed. Unsure right now
		return dummyResult, fmt.Errorf("Status code: 403. Code: %s; Message: %s; Correlation ID: %s; Required Permissions: %v", error403.Code, error403.Message, error403.CorrelationID, error403.RequiredPermissions)
	case 404:
		var error404 commandResult401404500503
		err = json.Unmarshal([]byte(cmdResult), &error404)
		if err != nil {
			fmt.Println("error with marshalling 404 JSON")
			return dummyResult, err // there was an error at the JSON unmarshalling level
		}
		fmt.Printf("%v", error404) // may eventually make this just log or may leave as printed. Unsure right now
		return dummyResult, fmt.Errorf("Status code: 404. Code: %s; Message: %s; Correlation ID: %s", error404.Code, error404.Message, error404.CorrelationID)
	case 409:
		var error409 commandResult401404500503
		err = json.Unmarshal([]byte(cmdResult), &error409)
		if err != nil {
			fmt.Println("error with marshalling 409 JSON")
			return dummyResult, err // there was an error at the JSON unmarshalling level
		}
		fmt.Printf("%v", error409) // may eventually make this just log or may leave as printed. Unsure right now
		return dummyResult, fmt.Errorf("Status code: 409. Code: %s; Message: %s; Correlation ID: %s", error409.Code, error409.Message, error409.CorrelationID)
	case 500:
		var error500 commandResult401404500503
		err = json.Unmarshal([]byte(cmdResult), &error500)
		if err != nil {
			fmt.Println("error with marshalling 500 JSON")
			return dummyResult, err // there was an error at the JSON unmarshalling level
		}
		fmt.Printf("%v", error500) // may eventually make this just log or may leave as printed. Unsure right now
		return dummyResult, fmt.Errorf("Status code: 500. Code: %s; Message: %s; Correlation ID: %s", error500.Code, error500.Message, error500.CorrelationID)
	case 503:
		var error503 commandResult401404500503
		err = json.Unmarshal([]byte(cmdResult), &error503)
		if err != nil {
			fmt.Println("error with marshalling 503 JSON")
			return dummyResult, err // there was an error at the JSON unmarshalling level
		}
		fmt.Printf("%v", error503) // may eventually make this just log or may leave as printed. Unsure right now
		return dummyResult, fmt.Errorf("Status code: 503. Code: %s; Message: %s; Correlation ID: %s", error503.Code, error503.Message, error503.CorrelationID)
	}
	return dummyResult, err
}

type DNSUpdateRecord struct {
	CurrentRecord DeletionRecord `json:"currentRecord"`
	NewRecord     DNSRecordInput `json:"newRecord"`
}

func UpdateDNSRecord(apiKey string, domain string, recordToUpdate DNSUpdateRecord) (commandResult202, error) {
	var dummyResult commandResult202
	endpoint := "dns/" + domain
	idempotencyKey := uuid.New()
	headers := map[string]string{"Authorization": "Bearer " + apiKey,
		"Idempotency-Key": idempotencyKey.String(),
		"Content-Type":    "application/json",
	}

	payloadBytes, err := json.Marshal(recordToUpdate)
	if err != nil {
		return dummyResult, err
	}
	payload := strings.NewReader(string(payloadBytes))

	cmdResult, statusCode, err := submitDreamhostCommand(endpoint, "PUT", nil, headers, payload, apiKey)
	if err != nil {
		return dummyResult, err // will already be the empty record
	}
	switch statusCode {
	case 202:
		var successResult commandResult202
		err = json.Unmarshal([]byte(cmdResult), &successResult)
		if err != nil {
			fmt.Println("error with marshalling JSON")
			return dummyResult, err // there was an error at the JSON unmarshalling level
		}
		return successResult, err
	case 400:
		var error400 commandResult400
		err = json.Unmarshal([]byte(cmdResult), &error400)
		if err != nil {
			fmt.Println("error with marshalling 400 JSON")
			return dummyResult, err // there was an error at the JSON unmarshalling level
		}
		fmt.Printf("%s", error400) // may eventually make this just log or may leave as printed. Unsure right now
		return dummyResult, fmt.Errorf("Status code: 400. Code: %s; Message: %s; Correlation ID: %s; Details: %v", error400.Code, error400.Message, error400.CorrelationID, error400.Details)
	case 401:
		var error401 commandResult401404500503
		err = json.Unmarshal([]byte(cmdResult), &error401)
		if err != nil {
			fmt.Println("error with marshalling 401 JSON")
			return dummyResult, err // there was an error at the JSON unmarshalling level
		}
		fmt.Printf("%v", error401) // may eventually make this just log or may leave as printed. Unsure right now
		return dummyResult, fmt.Errorf("Status code: 401. Code: %s; Message: %s; Correlation ID: %s", error401.Code, error401.Message, error401.CorrelationID)
	case 403:
		var error403 commandResult403
		err = json.Unmarshal([]byte(cmdResult), &error403)
		if err != nil {
			fmt.Println("error with marshalling 403 JSON")
			return dummyResult, err // there was an error at the JSON unmarshalling level
		}
		fmt.Printf("%v", error403) // may eventually make this just log or may leave as printed. Unsure right now
		return dummyResult, fmt.Errorf("Status code: 403. Code: %s; Message: %s; Correlation ID: %s; Required Permissions: %v", error403.Code, error403.Message, error403.CorrelationID, error403.RequiredPermissions)
	case 404:
		var error404 commandResult401404500503
		err = json.Unmarshal([]byte(cmdResult), &error404)
		if err != nil {
			fmt.Println("error with marshalling 404 JSON")
			return dummyResult, err // there was an error at the JSON unmarshalling level
		}
		fmt.Printf("%v", error404) // may eventually make this just log or may leave as printed. Unsure right now
		return dummyResult, fmt.Errorf("Status code: 404. Code: %s; Message: %s; Correlation ID: %s", error404.Code, error404.Message, error404.CorrelationID)
	case 409:
		var error409 commandResult401404500503
		err = json.Unmarshal([]byte(cmdResult), &error409)
		if err != nil {
			fmt.Println("error with marshalling 409 JSON")
			return dummyResult, err // there was an error at the JSON unmarshalling level
		}
		fmt.Printf("%v", error409) // may eventually make this just log or may leave as printed. Unsure right now
		return dummyResult, fmt.Errorf("Status code: 409. Code: %s; Message: %s; Correlation ID: %s", error409.Code, error409.Message, error409.CorrelationID)
	case 500:
		var error500 commandResult401404500503
		err = json.Unmarshal([]byte(cmdResult), &error500)
		if err != nil {
			fmt.Println("error with marshalling 500 JSON")
			return dummyResult, err // there was an error at the JSON unmarshalling level
		}
		fmt.Printf("%v", error500) // may eventually make this just log or may leave as printed. Unsure right now
		return dummyResult, fmt.Errorf("Status code: 500. Code: %s; Message: %s; Correlation ID: %s", error500.Code, error500.Message, error500.CorrelationID)
	case 503:
		var error503 commandResult401404500503
		err = json.Unmarshal([]byte(cmdResult), &error503)
		if err != nil {
			fmt.Println("error with marshalling 503 JSON")
			return dummyResult, err // there was an error at the JSON unmarshalling level
		}
		fmt.Printf("%v", error503) // may eventually make this just log or may leave as printed. Unsure right now
		return dummyResult, fmt.Errorf("Status code: 503. Code: %s; Message: %s; Correlation ID: %s", error503.Code, error503.Message, error503.CorrelationID)
	}
	return dummyResult, err
}

type DeletionRecord struct {
	Name  string `json:"name"`
	Type  string `json:"type"`
	Value string `json:"value"` // IP address
}

type DNSDeletionPayload struct {
	Record DeletionRecord `json:"record"`
}

func DeleteDNSRecord(apiKey string, domain string, recordToUpdate DNSDeletionPayload) (commandResult202, error) {
	var dummyResult commandResult202
	endpoint := "dns/" + domain
	idempotencyKey := uuid.New()
	headers := map[string]string{"Authorization": "Bearer " + apiKey,
		"Idempotency-Key": idempotencyKey.String(),
		"Content-Type":    "application/json",
	}
	payloadBytes, err := json.Marshal(recordToUpdate)
	if err != nil {
		return dummyResult, err
	}
	payload := strings.NewReader(string(payloadBytes))

	cmdResult, statusCode, err := submitDreamhostCommand(endpoint, "DELETE", nil, headers, payload, apiKey)
	if err != nil {
		return dummyResult, err // will already be the empty record
	}
	switch statusCode {
	case 202:
		var successResult commandResult202
		err = json.Unmarshal([]byte(cmdResult), &successResult)
		if err != nil {
			fmt.Println("error with marshalling JSON")
			return dummyResult, err // there was an error at the JSON unmarshalling level
		}
		return successResult, err
	case 400:
		var error400 commandResult400
		err = json.Unmarshal([]byte(cmdResult), &error400)
		if err != nil {
			fmt.Println("error with marshalling 400 JSON")
			return dummyResult, err // there was an error at the JSON unmarshalling level
		}
		fmt.Printf("%s", error400) // may eventually make this just log or may leave as printed. Unsure right now
		return dummyResult, fmt.Errorf("Status code: 400. Code: %s; Message: %s; Correlation ID: %s; Details: %v", error400.Code, error400.Message, error400.CorrelationID, error400.Details)
	case 401:
		var error401 commandResult401404500503
		err = json.Unmarshal([]byte(cmdResult), &error401)
		if err != nil {
			fmt.Println("error with marshalling 401 JSON")
			return dummyResult, err // there was an error at the JSON unmarshalling level
		}
		fmt.Printf("%v", error401) // may eventually make this just log or may leave as printed. Unsure right now
		return dummyResult, fmt.Errorf("Status code: 401. Code: %s; Message: %s; Correlation ID: %s", error401.Code, error401.Message, error401.CorrelationID)
	case 403:
		var error403 commandResult403
		err = json.Unmarshal([]byte(cmdResult), &error403)
		if err != nil {
			fmt.Println("error with marshalling 403 JSON")
			return dummyResult, err // there was an error at the JSON unmarshalling level
		}
		fmt.Printf("%v", error403) // may eventually make this just log or may leave as printed. Unsure right now
		return dummyResult, fmt.Errorf("Status code: 403. Code: %s; Message: %s; Correlation ID: %s; Required Permissions: %v", error403.Code, error403.Message, error403.CorrelationID, error403.RequiredPermissions)
	case 404:
		var error404 commandResult401404500503
		err = json.Unmarshal([]byte(cmdResult), &error404)
		if err != nil {
			fmt.Println("error with marshalling 404 JSON")
			return dummyResult, err // there was an error at the JSON unmarshalling level
		}
		fmt.Printf("%v", error404) // may eventually make this just log or may leave as printed. Unsure right now
		return dummyResult, fmt.Errorf("Status code: 404. Code: %s; Message: %s; Correlation ID: %s", error404.Code, error404.Message, error404.CorrelationID)
	case 409:
		var error409 commandResult401404500503
		err = json.Unmarshal([]byte(cmdResult), &error409)
		if err != nil {
			fmt.Println("error with marshalling 409 JSON")
			return dummyResult, err // there was an error at the JSON unmarshalling level
		}
		fmt.Printf("%v", error409) // may eventually make this just log or may leave as printed. Unsure right now
		return dummyResult, fmt.Errorf("Status code: 409. Code: %s; Message: %s; Correlation ID: %s", error409.Code, error409.Message, error409.CorrelationID)
	case 500:
		var error500 commandResult401404500503
		err = json.Unmarshal([]byte(cmdResult), &error500)
		if err != nil {
			fmt.Println("error with marshalling 500 JSON")
			return dummyResult, err // there was an error at the JSON unmarshalling level
		}
		fmt.Printf("%v", error500) // may eventually make this just log or may leave as printed. Unsure right now
		return dummyResult, fmt.Errorf("Status code: 500. Code: %s; Message: %s; Correlation ID: %s", error500.Code, error500.Message, error500.CorrelationID)
	case 503:
		var error503 commandResult401404500503
		err = json.Unmarshal([]byte(cmdResult), &error503)
		if err != nil {
			fmt.Println("error with marshalling 503 JSON")
			return dummyResult, err // there was an error at the JSON unmarshalling level
		}
		fmt.Printf("%v", error503) // may eventually make this just log or may leave as printed. Unsure right now
		return dummyResult, fmt.Errorf("Status code: 503. Code: %s; Message: %s; Correlation ID: %s", error503.Code, error503.Message, error503.CorrelationID)
	}
	return dummyResult, err
}
