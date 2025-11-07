package api

import (
	"encoding/json"
	"errors"
)

type GenericResponse struct {
	Code    int             `json:"code"`
	Message string          `json:"message"`
	Data    json.RawMessage `json:"data,omitempty"`
}

// ParseResponseBody 从字节流解析出 GenericResponse，
// 并在业务码非 0 时返回错误（错误包含后端 message）。
func ParseResponseBody(body []byte) (*GenericResponse, error) {
	var gr GenericResponse
	if err := json.Unmarshal(body, &gr); err != nil {
		return nil, err
	}
	if gr.Code != 0 {
		// 业务错误
		return &gr, errors.New(gr.Message)
	}
	return &gr, nil
}

// DecodeData 将 GenericResponse.Data 解析为目标结构体（非阻塞）。
// 当 Data 为空时返回错误。
func (gr *GenericResponse) DecodeData(target interface{}) error {
	if gr.Data == nil || len(gr.Data) == 0 {
		return errors.New("empty data")
	}
	return json.Unmarshal(gr.Data, target)
}
