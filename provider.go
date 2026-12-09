package main

import (
	"context"
	"encoding/json"
	"strconv"
	"time"

	"github.com/certimate-go/certimate/pkg/core"
	upstream "github.com/go-acme/lego/v5/providers/dns/liquidweb"
)

const (
	providerType = "liquidweb-dns"
	accessType   = "liquidweb-dns"
)

type accessConfig struct {
	LwapiUsername setting `json:"lwapiUsername"`
	LwapiPassword setting `json:"lwapiPassword"`
}

func (c accessConfig) validate() error {
	return nil
}

type providerConfig struct {
	dnsSettings
	LwapiZone        setting `json:"lwapiZone"`
	LwapiUrl         setting `json:"lwapiUrl"`
	LwapiHttpTimeout setting `json:"lwapiHttpTimeout"`
}

func newChallenger(access accessConfig, opts providerConfig) (core.ACMEChallenger, error) {
	if err := access.validate(); err != nil {
		return nil, err
	}
	values := map[string]string{
		"LWAPI_USERNAME":     string(access.LwapiUsername),
		"LWAPI_PASSWORD":     string(access.LwapiPassword),
		"LWAPI_ZONE":         string(opts.LwapiZone),
		"LWAPI_URL":          string(opts.LwapiUrl),
		"LWAPI_HTTP_TIMEOUT": string(opts.LwapiHttpTimeout),
	}
	if opts.TTL > 0 {
		values["LWAPI_TTL"] = strconv.Itoa(opts.TTL)
	}
	restore, err := withEnvironment(values)
	if err != nil {
		return nil, err
	}
	defer restore()
	return upstream.NewDNSProvider()
}

func (*server) RuntimeConfig(context.Context) (json.RawMessage, error) {
	defaults := upstream.NewDefaultConfig()
	return json.Marshal(map[string]any{
		"propagation_timeout_seconds":          defaults.PropagationTimeout / time.Second,
		"propagation_polling_interval_seconds": defaults.PollingInterval / time.Second,
		"sequential":                           false,
		"sequence_interval_seconds":            0,
	})
}
