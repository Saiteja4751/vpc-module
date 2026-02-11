package test

import (
	"testing"

	terratestAws "github.com/gruntwork-io/terratest/modules/aws"
	"github.com/gruntwork-io/terratest/modules/terraform"
	"github.com/stretchr/testify/assert"
)

func TestVPCWithAWSAPI(t *testing.T) {
	t.Parallel()

	tfOptions := &terraform.Options{
		TerraformDir: "../example/basics",
	}

	defer terraform.Destroy(t, tfOptions)
	terraform.InitAndApply(t, tfOptions)

	vpcID := terraform.Output(t, tfOptions, "vpc_id")
	assert.NotEmpty(t, vpcID)

	region := "ap-south-1"

	vpc := terratestAws.GetVpcById(t, vpcID, region)

	assert.Equal(t, "10.0.0.0/16", vpc.CidrBlock)
	// assert.Equal(t, "available", vpc.State)
}
