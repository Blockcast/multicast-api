package api

import (
	"encoding/json"
	"net/netip"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The sender hashes each service's generated JSON to decide what a reload
// rebuilds, and Traffic Ops, the config generator and the sender pin this module
// separately. So an unset SendBurstBytes must encode byte for byte as a
// DeliveryMethod did before the field existed (legacy was captured at 5eb3211).
func TestDeliveryMethodMarshalOmitsUnsetSendBurst(t *testing.T) {
	const legacy = `{"access_group":0,"interface":"","mtu":1400,"ttl":64,"start_offset":"0s","duration":null,"announce":false,"interval":"0s","repair_window":"2s","bitrate_kbps":{"avg":7000,"max":7000},"fec":[{"codePoint":0,"encoding":6,"instance":0,"redundancy":0.25,"symLength":1320,"maxSbLen":32,"numEsPerGroup":1,"endpoint":[{"sourceAddr":"192.0.2.1","destGroupAddr":"232.1.1.66","destPort":8000,"sessionId":582}]}],"pull_origin_allowed_methods":null,"broadcast_base_pattern":null,"unicast_base_pattern":null,"pull_base_pattern":null,"ultra_low_latency":false,"dash_component":null,"hls_component":null,"StoreType":""}`
	tsi := uint64(582)
	dm := DeliveryMethod{
		MTU:          1400,
		TTL:          64,
		RepairWindow: Duration(2 * time.Second),
		BitrateKbps:  BitRateType{Average: 7000, Maximum: 7000},
		FEC: FECParamsType{{
			Encoding:       RAPTORQ_FEC_ENC_ID,
			Redundancy:     0.25,
			SymbolLen:      1320,
			MaxSrcBlockLen: 32,
			NumEsPerGroup:  1,
			Endpoint: MulticastEndpointAddressesType{{
				Source:   netip.MustParseAddr("192.0.2.1"),
				Group:    netip.MustParseAddr("232.1.1.66"),
				DestPort: 8000,
				TSI:      &tsi,
			}},
		}},
	}

	t.Run("unset keeps the legacy bytes", func(t *testing.T) {
		out, err := json.Marshal(dm)
		require.NoError(t, err)
		assert.Equal(t, legacy, string(out))
	})

	t.Run("a set value survives a round trip", func(t *testing.T) {
		want := dm
		want.SendBurstBytes = 45000

		out, err := json.Marshal(want)
		require.NoError(t, err)
		assert.Contains(t, string(out), `"send_burst_bytes":45000`)

		var got DeliveryMethod
		require.NoError(t, json.Unmarshal(out, &got))
		assert.Equal(t, want, got)
	})
}
