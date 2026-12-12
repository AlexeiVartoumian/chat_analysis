package test

import (
	"testing"

	"github.com/gruntwork-io/terratest/modules/terraform"
)

// TestSetup_FixturesValidate is a smoke test for the harness itself.
// It needs no AWS credentials: it only runs `terraform init` + `terraform validate`
// on every fixture. If it passes, Go, Terratest, Terraform and the fixture->module
// wiring all work, and you can start writing real tests.
func TestSetup_FixturesValidate(t *testing.T) {
	t.Parallel()

	for _, fixture := range []string{"minimal", "complete"} {
		fixture := fixture
		t.Run(fixture, func(t *testing.T) {
			t.Parallel()
			dir := copyFixture(t, fixture)
			opts := &terraform.Options{TerraformDir: dir, NoColor: true}
			terraform.InitAndValidate(t, opts)
		})
	}
}
