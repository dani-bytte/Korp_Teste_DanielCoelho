package apierror

import "testing"

func TestMessageForCodeReturnsPortugueseMessages(t *testing.T) {
	tests := []struct {
		name     string
		code     string
		expected string
	}{
		{name: "unsupported media type", code: "UNSUPPORTED_MEDIA_TYPE", expected: "Content-Type deve ser application/json."},
		{name: "invalid json", code: "INVALID_JSON", expected: "Payload invalido."},
		{name: "validation", code: "VALIDATION_ERROR", expected: "Dados invalidos na requisicao."},
		{name: "nota not found", code: "NOTA_NOT_FOUND", expected: "Nota fiscal nao encontrada."},
		{name: "nota not open", code: "NOTA_NAO_ABERTA", expected: "Apenas notas abertas podem ser alteradas ou impressas."},
		{name: "nota without items", code: "NOTA_SEM_ITENS", expected: "Nao e possivel imprimir nota fiscal sem itens."},
		{name: "insufficient stock", code: "SALDO_INSUFICIENTE", expected: "Saldo insuficiente para imprimir a nota fiscal."},
		{name: "produto not found", code: "PRODUTO_NOT_FOUND", expected: "Produto nao encontrado no estoque."},
		{name: "stock service", code: "STOCK_SERVICE_FAILURE", expected: "Falha ao processar operacao no servico de estoque."},
		{name: "rate limit", code: "RATE_LIMIT_EXCEEDED", expected: "Rate limit excedido. Tente novamente em instantes."},
		{name: "internal", code: "INTERNAL_ERROR", expected: "Erro interno ao processar requisicao."},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := MessageForCode(tt.code); got != tt.expected {
				t.Fatalf("expected message %q for code %q, got %q", tt.expected, tt.code, got)
			}
		})
	}
}

func TestMessageForCodeFallsBackToInternalError(t *testing.T) {
	if got := MessageForCode("UNKNOWN_CODE"); got != "Erro interno ao processar requisicao." {
		t.Fatalf("expected fallback message for unknown code, got %q", got)
	}
}
