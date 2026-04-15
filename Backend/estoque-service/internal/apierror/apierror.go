package apierror

type Response struct {
	Code      string `json:"code"`
	Message   string `json:"message"`
	RequestID string `json:"requestId,omitempty"`
}

func New(code, message, requestID string) Response {
	return Response{
		Code:      code,
		Message:   message,
		RequestID: requestID,
	}
}
