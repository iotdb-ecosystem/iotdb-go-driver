package iotdb

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"io/ioutil"
	"net/http"
	"strings"
)

const (
	iotdbQueryEndpoint        = "/rest/table/v1/query"
	iotdbNonQueryEndpoint     = "/rest/table/v1/nonQuery"
	iotdbTreeQueryEndpoint    = "/rest/v2/query"
	iotdbTreeNonQueryEndpoint = "/rest/v2/nonQuery"
	iotdbPingEndpoint         = "/ping"
)

type iotdbRESTEnvelope struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type iotdbQueryRequest struct {
	Database string `json:"database"`
	SQL      string `json:"sql"`
	RowLimit int    `json:"row_limit"`
}

type iotdbNonQueryRequest struct {
	Database string `json:"database,omitempty"`
	SQL      string `json:"sql"`
}

type iotdbTreeQueryRequest struct {
	SQL string `json:"sql"`
}

type iotdbTreeNonQueryRequest struct {
	SQL string `json:"sql"`
}

type iotdbQueryResponse struct {
	Code        int                 `json:"code"`
	Message     string              `json:"message"`
	ColumnNames []string            `json:"column_names"`
	DataTypes   []string            `json:"data_types"`
	Values      [][]json.RawMessage `json:"values"`
}

type iotdbTreeQueryResponse struct {
	Code        int                 `json:"code"`
	Message     string              `json:"message"`
	ColumnNames []string            `json:"column_names"`
	Expressions []string            `json:"expressions"`
	DataTypes   []string            `json:"data_types"`
	Timestamps  []json.RawMessage   `json:"timestamps"`
	Values      [][]json.RawMessage `json:"values"`
}

func (r *iotdbTreeQueryResponse) tableResponse(rowLimit int) (*iotdbQueryResponse, error) {
	if r == nil {
		return nil, fmt.Errorf("REST query response is empty")
	}
	if len(r.ColumnNames) > 0 {
		response := &iotdbQueryResponse{
			ColumnNames: append([]string(nil), r.ColumnNames...),
			DataTypes:   append([]string(nil), r.DataTypes...),
			Values:      cloneIoTDBRawRows(r.Values),
		}
		if len(r.Timestamps) > 0 {
			if len(r.Timestamps) > rowLimit {
				return nil, fmt.Errorf("REST query returned more than the requested row_limit of %d", rowLimit)
			}
			if len(response.Values) != len(r.Timestamps) {
				return nil, fmt.Errorf("REST query returned %d rows for %d timestamps", len(response.Values), len(r.Timestamps))
			}
			timeIndex := -1
			for index, name := range response.ColumnNames {
				if strings.EqualFold(name, "time") {
					timeIndex = index
					break
				}
			}
			if timeIndex < 0 {
				response.ColumnNames = append([]string{"Time"}, response.ColumnNames...)
				response.DataTypes = append([]string{"TIMESTAMP"}, response.DataTypes...)
				response.Values = prependIoTDBTimestamps(response.Values, r.Timestamps, -1)
			} else {
				response.Values = prependIoTDBTimestamps(response.Values, r.Timestamps, timeIndex)
			}
		}
		if len(response.Values) > rowLimit {
			return nil, fmt.Errorf("REST query returned more than the requested row_limit of %d", rowLimit)
		}
		return response, nil
	}
	if len(r.Expressions) == 0 {
		if len(r.Timestamps) == 0 && len(r.Values) == 0 {
			return &iotdbQueryResponse{}, nil
		}
		return nil, fmt.Errorf("REST query response must contain column_names or expressions")
	}
	if len(r.Expressions) != len(r.DataTypes) || len(r.Expressions) != len(r.Values) {
		return nil, fmt.Errorf("REST query response has inconsistent expression metadata")
	}
	if len(r.Timestamps) > rowLimit {
		return nil, fmt.Errorf("REST query returned more than the requested row_limit of %d", rowLimit)
	}
	if len(r.Timestamps) == 0 {
		return &iotdbQueryResponse{
			ColumnNames: append([]string(nil), r.Expressions...),
			DataTypes:   append([]string(nil), r.DataTypes...),
			Values:      [][]json.RawMessage{},
		}, nil
	}
	columns := len(r.Expressions) + 1
	rows := make([][]json.RawMessage, len(r.Timestamps))
	for rowIndex, timestamp := range r.Timestamps {
		row := make([]json.RawMessage, columns)
		row[0] = append(json.RawMessage(nil), timestamp...)
		for columnIndex, values := range r.Values {
			if len(values) != len(r.Timestamps) {
				return nil, fmt.Errorf("REST query expression %q has %d values for %d timestamps",
					r.Expressions[columnIndex], len(values), len(r.Timestamps))
			}
			row[columnIndex+1] = append(json.RawMessage(nil), values[rowIndex]...)
		}
		rows[rowIndex] = row
	}
	columnNames := make([]string, 0, columns)
	columnNames = append(columnNames, "Time")
	columnNames = append(columnNames, r.Expressions...)
	dataTypes := make([]string, 0, columns)
	dataTypes = append(dataTypes, "TIMESTAMP")
	dataTypes = append(dataTypes, r.DataTypes...)
	return &iotdbQueryResponse{ColumnNames: columnNames, DataTypes: dataTypes, Values: rows}, nil
}

func cloneIoTDBRawRows(values [][]json.RawMessage) [][]json.RawMessage {
	rows := make([][]json.RawMessage, len(values))
	for rowIndex, row := range values {
		rows[rowIndex] = make([]json.RawMessage, len(row))
		for columnIndex, value := range row {
			rows[rowIndex][columnIndex] = append(json.RawMessage(nil), value...)
		}
	}
	return rows
}

func prependIoTDBTimestamps(rows [][]json.RawMessage, timestamps []json.RawMessage, timeIndex int) [][]json.RawMessage {
	if len(rows) != len(timestamps) {
		return rows
	}
	updated := make([][]json.RawMessage, len(rows))
	for rowIndex, row := range rows {
		if timeIndex >= 0 && timeIndex < len(row) {
			updated[rowIndex] = append([]json.RawMessage(nil), row...)
			updated[rowIndex][timeIndex] = append(json.RawMessage(nil), timestamps[rowIndex]...)
			continue
		}
		updatedRow := make([]json.RawMessage, 0, len(row)+1)
		updatedRow = append(updatedRow, append(json.RawMessage(nil), timestamps[rowIndex]...))
		updatedRow = append(updatedRow, row...)
		updated[rowIndex] = updatedRow
	}
	return updated
}

// IoTDBRESTError carries the database code and HTTP status returned by IoTDB.
type IoTDBRESTError struct {
	HTTPStatus int
	Code       int
	Message    string
}

func (e *IoTDBRESTError) Error() string {
	message := e.Message
	if message == "" {
		message = "request failed"
	}
	if e.Code != 0 {
		return fmt.Sprintf("IoTDB REST error code %d (HTTP %d): %s", e.Code, e.HTTPStatus, message)
	}
	return fmt.Sprintf("IoTDB REST request failed (HTTP %d): %s", e.HTTPStatus, message)
}

func (c *iotdbConn) postJSON(ctx context.Context, endpoint string, payload interface{}, output interface{}, requireSuccessCode bool) error {
	requestBody, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("encode IoTDB REST request: %w", err)
	}

	body, statusCode, err := c.doHTTP(ctx, http.MethodPost, endpoint, bytes.NewReader(requestBody), true)
	if err != nil {
		return err
	}

	envelope := iotdbRESTEnvelope{}
	_ = json.Unmarshal(body, &envelope)
	if statusCode < http.StatusOK || statusCode >= http.StatusMultipleChoices {
		return &IoTDBRESTError{HTTPStatus: statusCode, Code: envelope.Code, Message: envelope.Message}
	}
	if envelope.Code != 0 && envelope.Code != http.StatusOK {
		return &IoTDBRESTError{HTTPStatus: statusCode, Code: envelope.Code, Message: envelope.Message}
	}
	if requireSuccessCode && envelope.Code != http.StatusOK {
		return &IoTDBRESTError{HTTPStatus: statusCode, Message: "response did not contain code 200"}
	}
	if output != nil {
		if err := json.Unmarshal(body, output); err != nil {
			return fmt.Errorf("decode IoTDB REST response: %w", err)
		}
	}
	return nil
}

func (c *iotdbConn) ping(ctx context.Context) error {
	_, statusCode, err := c.doHTTP(ctx, http.MethodGet, iotdbPingEndpoint, nil, false)
	if err != nil {
		return err
	}
	if statusCode < http.StatusOK || statusCode >= http.StatusMultipleChoices {
		return &IoTDBRESTError{HTTPStatus: statusCode, Message: "health check failed"}
	}
	return nil
}

func (c *iotdbConn) doHTTP(ctx context.Context, method, endpoint string, body io.Reader, authenticate bool) ([]byte, int, error) {
	if err := c.checkOpen(); err != nil {
		return nil, 0, err
	}
	if ctx == nil {
		ctx = context.Background()
	}

	target := *c.config.baseURL
	target.Path = strings.TrimRight(target.Path, "/") + endpoint
	target.RawPath = ""
	request, err := http.NewRequestWithContext(ctx, method, target.String(), body)
	if err != nil {
		return nil, 0, fmt.Errorf("create IoTDB REST request: %w", err)
	}
	request.Header.Set("Accept", "application/json")
	if body != nil {
		request.Header.Set("Content-Type", "application/json")
	}
	if authenticate {
		request.SetBasicAuth(c.config.username, c.config.password)
	}

	response, err := c.client.Do(request)
	if err != nil {
		return nil, 0, err
	}
	defer response.Body.Close()

	data, err := ioutil.ReadAll(io.LimitReader(response.Body, maxIoTDBResponseLength+1))
	if err != nil {
		return nil, response.StatusCode, fmt.Errorf("read IoTDB REST response: %w", err)
	}
	if int64(len(data)) > maxIoTDBResponseLength {
		return nil, response.StatusCode, fmt.Errorf("IoTDB REST response exceeds %d bytes", maxIoTDBResponseLength)
	}
	return data, response.StatusCode, nil
}
