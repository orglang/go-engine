package ws

import "orglang/go-engine/internal/lib/kv"

func newExchangeCS(loader kv.Loader) (exchangeCS, error) {
	dto := new(exchangeCS)
	if err := loader.Load("exchange", dto); err != nil {
		return exchangeCS{}, err
	}
	if err := dto.Validate(); err != nil {
		return exchangeCS{}, err
	}
	return *dto, nil
}

type exchangeCS struct {
	Protocol protocolCS `mapstructure:"protocol"`
}

type protocolCS struct {
	Modes []protoModeCS `mapstructure:"modes"`
	HTTP  httpCS        `mapstructure:"http"`
}

type httpCS struct {
	Port           int  `mapstructure:"port"`
	DiagnosticMode bool `mapstructure:"diagnostic_mode"`
}

type protoModeCS string

const httpProto protoModeCS = "http"
