package integration

import (
	"context"
	"fmt"
	"time"

	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"
)

// the version the local OpenFGA of infra/compose.yaml runs
const openfgaImage = "openfga/openfga:v1.23.1"

// fgaKey is the key of the container of this run only.
const fgaKey = "integration-test-key"

// openfgaContainer is an OpenFGA of its own with its data in memory: the tests
// never touch the developer's OpenFGA or its database, and nothing outlives
// the run.
type openfgaContainer struct {
	container testcontainers.Container
	url       string
}

func startOpenFGA(ctx context.Context) (*openfgaContainer, error) {
	c, err := testcontainers.Run(ctx, openfgaImage,
		testcontainers.WithExposedPorts("8080/tcp"),
		testcontainers.WithEnv(map[string]string{
			"OPENFGA_DATASTORE_ENGINE":     "memory",
			"OPENFGA_AUTHN_METHOD":         "preshared",
			"OPENFGA_AUTHN_PRESHARED_KEYS": fgaKey,
			"OPENFGA_PLAYGROUND_ENABLED":   "false",
			// as in infra/compose.yaml
			"OPENFGA_RESOLVE_NODE_LIMIT":                    "40",
			"OPENFGA_MAX_CONCURRENT_CHECKS_PER_BATCH_CHECK": "10",
		}),
		testcontainers.WithCmd("run"),
		testcontainers.WithWaitStrategy(wait.ForHTTP("/healthz").WithPort("8080/tcp").WithStartupTimeout(60*time.Second)),
	)
	if err != nil {
		return nil, fmt.Errorf("start the OpenFGA container (is Docker running?): %w", err)
	}
	endpoint, err := c.PortEndpoint(ctx, "8080/tcp", "http")
	if err != nil {
		_ = testcontainers.TerminateContainer(c, testcontainers.RemoveVolumes())
		return nil, err
	}
	return &openfgaContainer{container: c, url: endpoint}, nil
}

// Terminate removes the container.
func (c *openfgaContainer) Terminate() {
	_ = testcontainers.TerminateContainer(c.container, testcontainers.RemoveVolumes())
}
