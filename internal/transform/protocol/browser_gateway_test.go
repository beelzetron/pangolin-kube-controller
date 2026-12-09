package protocol

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"

	"pangolin-kube-controller/internal/config"
)

// TestBrowserGatewayLoadBalancerRewritten pins the lab fix: browser-gateway
// services on newt sites carry raw tunnel-IP servers on port 39999, which are
// unroutable from Traefik pods. With NEWT_GATEWAY_SERVICE_* set they must
// become a weighted backend referencing that Service.
func TestBrowserGatewayLoadBalancerRewritten(t *testing.T) {
	cfg := &config.Config{
		Namespace:                   "pangolin",
		NewtGatewayServiceName:      "newt-gw",
		NewtGatewayServiceNamespace: "pangolin",
		NewtGatewayServicePort:      39998,
	}
	raw := json.RawMessage(`{"loadBalancer":{"servers":[{"url":"http://100.89.128.8:39999"}]}}`)

	tsRaw, svcs, slices, err := transformHTTPService(cfg, "pangolin", "1-bg-ssh-service", raw, nil)
	require.NoError(t, err)
	require.Empty(t, svcs, "the relay Service already exists, no generated Service")
	require.Empty(t, slices)

	var spec map[string]interface{}
	require.NoError(t, json.Unmarshal(tsRaw, &spec))
	require.NotContains(t, spec, "loadBalancer")

	weighted, ok := spec["weighted"].(map[string]interface{})
	require.True(t, ok)
	children, ok := weighted["services"].([]interface{})
	require.True(t, ok)
	require.Len(t, children, 1)
	child, ok := children[0].(map[string]interface{})
	require.True(t, ok)
	require.Equal(t, "newt-gw", child["name"])
	require.Equal(t, "Service", child["kind"])
	require.Equal(t, float64(39998), child["port"])
	require.Equal(t, "http", child["scheme"])
}

// TestEmptySpecGatewayFallback pins the second lab fix: an empty service for a
// browser-gateway resource is pointed at the Pangolin app Service instead of
// failing when TRAEFIK_LB_URL is unset.
func TestEmptySpecGatewayFallback(t *testing.T) {
	cfg := &config.Config{
		Namespace:          "pangolin",
		GatewayServiceName: "pangolin",
		GatewayServicePort: 3002,
	}

	tsRaw, svcs, slices, err := transformHTTPService(cfg, "pangolin", "1-bg-rdp-service", nil, nil)
	require.NoError(t, err)
	require.Empty(t, svcs)
	require.Empty(t, slices)

	var spec map[string]interface{}
	require.NoError(t, json.Unmarshal(tsRaw, &spec))
	weighted, ok := spec["weighted"].(map[string]interface{})
	require.True(t, ok)
	children, ok := weighted["services"].([]interface{})
	require.True(t, ok)
	require.Len(t, children, 1)
	child, ok := children[0].(map[string]interface{})
	require.True(t, ok)
	require.Equal(t, "pangolin", child["name"])
	require.Equal(t, float64(3002), child["port"])
}

func TestIsBrowserGatewayLoadBalancer(t *testing.T) {
	cases := []struct {
		name string
		lb   map[string]interface{}
		want bool
	}{
		{
			name: "tunnel IP on 39999",
			lb:   map[string]interface{}{"servers": []interface{}{map[string]interface{}{"url": "http://100.89.128.8:39999"}}},
			want: true,
		},
		{
			name: "relay port 39998 is not the gateway",
			lb:   map[string]interface{}{"servers": []interface{}{map[string]interface{}{"url": "http://10.128.1.141:39998"}}},
			want: false,
		},
		{
			name: "cluster service URL keeps its path",
			lb:   map[string]interface{}{"servers": []interface{}{map[string]interface{}{"url": "http://litellm.litellm.svc:4000"}}},
			want: false,
		},
		{
			name: "empty servers",
			lb:   map[string]interface{}{"servers": []interface{}{}},
			want: false,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, isBrowserGatewayLoadBalancer(tc.lb))
		})
	}
}
