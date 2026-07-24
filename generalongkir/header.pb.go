package generalongkir

import "net/http"

func SetProtoHeaderErrorInternalServer(header *Header, err error) {
	header.IsError = true
	header.Message = err.Error()
	header.StatusCode = http.StatusInternalServerError
	header.StatusMessage = "internal server error"
}

func SetProtoHeaderErrorNotFound(header *Header, err error) {
	header.IsError = true
	header.Message = err.Error()
	header.StatusCode = http.StatusNotFound
	header.StatusMessage = "not found"
}

func SetProtoHeaderErrorBadRequest(header *Header, err error) {
	header.IsError = true
	header.Message = err.Error()
	header.StatusCode = http.StatusBadRequest
	header.StatusMessage = "bad request"
}

func SetProtoHeaderSuccess(header *Header) {
	header.IsSuccess = true
	header.IsError = false
	header.StatusCode = http.StatusOK
	header.StatusMessage = "ok"
}
