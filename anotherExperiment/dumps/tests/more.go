package test

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/ec2"
	"github.com/gruntwork-io/terratest/modules/random"
	"github.com/gruntwork-io/terratest/modules/terraform"
	test_structure "github.com/gruntwork-io/terratest/modules/test-structure"
	"github.com/stretchr/testify/require"
)

const defaultRegion = "eu-west-2"

func awsRegion() string {
	if r := os.Getenv("AWS_REGION"); r != "" {
		return r
	}
	return defaultRegion
}

func uniqueName(prefix string) string {
	return fmt.Sprintf("%s-%s", prefix, strings.ToLower(random.UniqueId()))
}

func copyFixture(t *testing.T, fixture string) string {
	t.Helper()
	repoRoot, err := filepath.Abs("..")
	if err != nil {
		t.Fatalf("resolving repo root: %v", err)
	}
	return test_structure.CopyTerraformFolderToTemp(t, repoRoot, filepath.Join("tests", "fixtures", fixture))
}

// newOptions builds terraform.Options with the settings every test shares.
func newOptions(t *testing.T, dir string, vars map[string]interface{}) *terraform.Options {
	t.Helper()
	if vars == nil {
		vars = map[string]interface{}{}
	}
	if _, ok := vars["region"]; !ok {
		vars["region"] = awsRegion()
	}
	return terraform.WithDefaultRetryableErrors(t, &terraform.Options{
		TerraformDir: dir,
		Vars:         vars,
		NoColor:      true,
		EnvVars: map[string]string{
			"AWS_DEFAULT_REGION": awsRegion(),
		},
	})
}

func newEC2Client(t *testing.T) *ec2.Client {
	t.Helper()
	cfg, err := config.LoadDefaultConfig(context.Background(), config.WithRegion(awsRegion()))
	require.NoError(t, err, "loading AWS config")
	return ec2.NewFromConfig(cfg)
}

func skipIfShort(t *testing.T) {
	t.Helper()
	if testing.Short() {
		t.Skip("skipping test that deploys to AWS in -short mode")
	}
}
