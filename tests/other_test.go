package test

import (
	"fmt"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/terraform-ibm-modules/ibmcloud-terratest-wrapper/testhelper"
)

func TestRunBasicExample(t *testing.T) {
	// t.Parallel() // Remove parallel testing due to rate limiting set by transit gateway team

	options := setupOptionsBasicExample(t, "tg")

	output, err := options.RunTestConsistency()
	assert.Nil(t, err, "This should not have errored")
	assert.NotNil(t, output, "Expected some output")
}

func TestRunMultipleConnectionsExample(t *testing.T) {
	// t.Parallel()  // Remove parallel testing due to rate limiting set by transit gateway team

	options := setupOptionsMultipleConnectionsExample(t, "multiconns-tg")

	output, err := options.RunTestConsistency()
	assert.Nil(t, err, "This should not have errored")
	assert.NotNil(t, output, "Expected some output")
}

func TestRun2VpcsExample(t *testing.T) {
	// t.Parallel()  // Remove parallel testing due to rate limiting set by transit gateway team

	options := setupOptions2VpcsExample(t, "twovpcs-tg")

	output, err := options.RunTestConsistency()
	assert.Nil(t, err, "This should not have errored")
	assert.NotNil(t, output, "Expected some output")
}

func setupOptionsCrossaccountsExample(t *testing.T, prefix string) *testhelper.TestOptions {
	const crossaccountsTerraformDir = "examples/crossaccounts"

	// Load API keys from environment variables and map them to the variable names
	ibmCloudApiKeyA, presentA := os.LookupEnv("TF_VAR_ibmcloud_api_key")
	require.True(t, presentA, "TF_VAR_ibmcloud_api_key must be set")
	ibmCloudApiKeyB, presentB := os.LookupEnv("TF_VAR_ibmcloud_api_key_ext")
	require.True(t, presentB, "TF_VAR_ibmcloud_api_key_ext must be set")

	options := testhelper.TestOptionsDefault(&testhelper.TestOptions{
		Testing:       t,
		Prefix:        prefix,
		TerraformDir:  crossaccountsTerraformDir,
		ResourceGroup: resourceGroup,
	})

	options.TerraformVars = map[string]interface{}{
		"ibmcloud_api_key_account_a": ibmCloudApiKeyA,
		"ibmcloud_api_key_account_b": ibmCloudApiKeyB,
		"transit_gateway_name":       fmt.Sprintf("%s-%s", options.Prefix, "crosstg"),
		"region_account_a":           options.Region,
		"region_account_b":           options.Region,
		"prefix_account_a":           fmt.Sprintf("%s-%s", options.Prefix, "a"),
		"prefix_account_b":           fmt.Sprintf("%s-%s", options.Prefix, "b"),
		"resource_group_account_a":   options.ResourceGroup,
	}

	return options
}

func TestRunCrossaccountsExample(t *testing.T) {
	// t.Parallel() // Remove parallel testing due to rate limiting set by transit gateway team

	options := setupOptionsCrossaccountsExample(t, "cross")

	output, err := options.RunTestConsistency()
	assert.Nil(t, err, "This should not have errored")
	assert.NotNil(t, output, "Expected some output")
}
