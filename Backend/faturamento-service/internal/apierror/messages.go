package apierror

var messagesByCode = map[string]string{
	"UNSUPPORTED_MEDIA_TYPE": "Content-Type deve ser application/json.",
	"INVALID_JSON":           "Payload invalido.",
	"VALIDATION_ERROR":       "Dados invalidos na requisicao.",
	"NOTA_NOT_FOUND":         "Nota fiscal nao encontrada.",
	"NOTA_NAO_ABERTA":        "Apenas notas abertas podem ser alteradas ou impressas.",
	"NOTA_SEM_ITENS":         "Nao e possivel imprimir nota fiscal sem itens.",
	"SALDO_INSUFICIENTE":     "Saldo insuficiente para imprimir a nota fiscal.",
	"PRODUTO_NOT_FOUND":      "Produto nao encontrado no estoque.",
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
