package apierror

var messagesByCode = map[string]string{
	"UNSUPPORTED_MEDIA_TYPE": "Content-Type deve ser application/json.",
	"INVALID_JSON":           "Payload invalido.",
	"VALIDATION_ERROR":       "Dados invalidos na requisicao.",
	"PRODUTO_NOT_FOUND":      "Produto nao encontrado.",
	"CODIGO_DUPLICADO":       "Ja existe produto com este codigo.",
	"SALDO_INSUFICIENTE":     "Saldo insuficiente para baixar estoque.",
	"STOCK_SERVICE_FAILURE":  "Falha ao processar operacao no servico de estoque.",
	"RATE_LIMIT_EXCEEDED":    "Rate limit excedido. Tente novamente em instantes.",
	"INTERNAL_ERROR":         "Erro interno ao processar requisicao.",
}

func MessageForCode(code string) string {
	if message, ok := messagesByCode[code]; ok {
		return message
	}

	return messagesByCode["INTERNAL_ERROR"]
}
