package test

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/ec2"
	ec2types "github.com/aws/aws-sdk-go-v2/service/ec2/types"
	"github.com/gruntwork-io/terratest/modules/terraform"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestS3GatewayEndpoint(t *testing.T) {
	t.Parallel()
	skipIfShort(t)

	dir := copyFixture(t, "complete")
	opts := newOptions(t, dir, map[string]interface{}{
		"name": uniqueName("tt-s3gw"),
	})

	defer terraform.Destroy(t, opts)
	terraform.InitAndApply(t, opts)

	// ---- outputs from the fixture ----
	vpcID := terraform.Output(t, opts, "vpc_id")
	endpointID := terraform.Output(t, opts, "s3_gateway_endpoint_id")
	routeTableIDs := terraform.OutputList(t, opts, "private_route_table_ids")
	subnetIDs := terraform.OutputList(t, opts, "private_subnet_ids")

	require.NotEmpty(t, vpcID, "vpc_id output must not be empty")
	require.NotEmpty(t, endpointID, "s3_gateway_endpoint_id output must not be empty")
	require.NotEmpty(t, routeTableIDs, "private_route_table_ids output must not be empty")
	require.NotEmpty(t, subnetIDs, "private_subnet_ids output must not be empty")

	// ---- look the real resources up in AWS ----
	ctx := context.Background()
	ec2c := newEC2Client(t)

	epOut, err := ec2c.DescribeVpcEndpoints(ctx, &ec2.DescribeVpcEndpointsInput{
		VpcEndpointIds: []string{endpointID},
	})
	require.NoError(t, err)

	require.Len(t, epOut.VpcEndpoints, 1, "expected exactly one endpoint with id %s", endpointID)
	ep := epOut.VpcEndpoints[0]
	assert.True(t, strings.EqualFold(string(ep.State), "available"),
		"endpoint state should be available, got %s", ep.State)

	rtOut, err := ec2c.DescribeRouteTables(ctx, &ec2.DescribeRouteTablesInput{
		RouteTableIds: routeTableIDs,
	})
	require.NoError(t, err)

	t.Run("is gateway type for S3", func(t *testing.T) {
		assert.Equal(t, ec2types.VpcEndpointTypeGateway, ep.VpcEndpointType)
		assert.Equal(t, fmt.Sprintf("com.amazonaws.%s.s3", awsRegion()), aws.ToString(ep.ServiceName))
	})

	t.Run("belongs to module VPC", func(t *testing.T) {
		assert.Equal(t, vpcID, aws.ToString(ep.VpcId))
	})

	t.Run("attached to private route tables", func(t *testing.T) {
		assert.ElementsMatch(t, routeTableIDs, ep.RouteTableIds,
			"endpoint should be attached to exactly the private route tables")
	})

	t.Run("route tables have subnet associations", func(t *testing.T) {
		for _, rt := range rtOut.RouteTables {
			n := 0
			for _, a := range rt.Associations {
				if a.SubnetId != nil {
					n++
				}
			}
			assert.NotZero(t, n, "route table %s has no subnet associations", aws.ToString(rt.RouteTableId))
		}
	})

	t.Run("one association per subnet", func(t *testing.T) {
		counts := map[string]int{}
		for _, rt := range rtOut.RouteTables {
			for _, a := range rt.Associations {
				if a.SubnetId != nil {
					counts[aws.ToString(a.SubnetId)]++
				}
			}
		}
		for _, s := range subnetIDs {
			assert.Equal(t, 1, counts[s], "subnet %s should be associated with exactly one private route table", s)
		}
	})
}
