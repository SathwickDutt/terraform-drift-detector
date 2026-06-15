package state_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sathwick/terraform-drift-detector/internal/state"
)

func TestParser_ParseFile(t *testing.T) {
	path := filepath.Join("..", "..", "test", "fixtures", "state", "sample.tfstate")
	p := state.NewParser()
	resources, err := p.ParseFile(path)
	require.NoError(t, err)
	require.Len(t, resources, 3)

	byAddr := map[string]state.Resource{}
	for _, r := range resources {
		byAddr[r.Address] = r
	}

	inst := byAddr["aws_instance.web"]
	assert.Equal(t, "aws_instance", inst.Type)
	assert.Equal(t, "i-0123456789abcdef0", inst.ID)
	assert.Equal(t, "t3.micro", inst.Attributes["instance_type"])
	assert.Equal(t, "staging", inst.Tags["Environment"])

	vpc := byAddr["module.network.aws_vpc.main"]
	assert.Equal(t, "vpc-0abc123", vpc.ID)
	assert.Equal(t, "10.0.0.0/16", vpc.Attributes["cidr_block"])

	bucket := byAddr["aws_s3_bucket.logs"]
	assert.Equal(t, "my-app-logs", bucket.ID)
}

func TestParser_InvalidJSON(t *testing.T) {
	tmp := t.TempDir()
	path := filepath.Join(tmp, "bad.tfstate")
	require.NoError(t, os.WriteFile(path, []byte("{invalid"), 0o644))
	p := state.NewParser()
	_, err := p.ParseFile(path)
	assert.Error(t, err)
}
