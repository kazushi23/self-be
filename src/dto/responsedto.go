package dto

import (
	"reflect"
)

type ResponseDto struct {
	Code  int         `json:"code"`
	Msg   string      `json:"msg"`
	Data  interface{} `json:"data,omitempty"`
	Count int64       `json:"count"`
}

func Success(data interface{}) *ResponseDto {
	if data == nil {
		// Replace nil with an empty array for slices
		data = []interface{}{}
	} else if reflect.TypeOf(data).Kind() == reflect.Slice && reflect.ValueOf(data).IsNil() {
		// Handle nil slices of a specific type
		data = []interface{}{}
	}
	msg := &ResponseDto{
		Code:  0,
		Msg:   "SUCCESS",
		Data:  data,
		Count: 0,
	}
	return msg
}

func SuccessMessage(message string, data interface{}) *ResponseDto {
	msg := &ResponseDto{
		Code:  0,
		Msg:   message,
		Data:  data,
		Count: 0,
	}
	return msg
}

func SuccessCount(data interface{}, count int64) *ResponseDto {
	msg := &ResponseDto{
		Code:  0,
		Msg:   "SUCCESS",
		Data:  data,
		Count: count,
	}
	return msg
}

func Fail(msg string) *ResponseDto {
	msgObj := &ResponseDto{
		Code: 1,
		Msg:  msg,
	}
	return msgObj
}

func FailCode(code int) *ResponseDto {
	msgObj := &ResponseDto{
		Code: code,
		Msg:  "No Permission",
	}
	return msgObj
}

type NullDto struct {
}
