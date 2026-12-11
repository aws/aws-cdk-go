package awsamplifygen3

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
)

// Properties for defining a `CfnNetworkConnector`.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   cfnNetworkConnectorProps := &CfnNetworkConnectorProps{
//   	NetworkConnectorName: jsii.String("networkConnectorName"),
//   	NetworkConnectorRoleArn: jsii.String("networkConnectorRoleArn"),
//   	SecurityGroupIds: &[]*string{
//   		jsii.String("securityGroupIds"),
//   	},
//   	SubnetIds: &[]*string{
//   		jsii.String("subnetIds"),
//   	},
//
//   	// the properties below are optional
//   	Tags: &[]CfnTag{
//   		&CfnTag{
//   			Key: jsii.String("key"),
//   			Value: jsii.String("value"),
//   		},
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-amplifygen3-networkconnector.html
//
type CfnNetworkConnectorProps struct {
	// The name of the network connector.
	//
	// The name must be unique within the account and Region.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-amplifygen3-networkconnector.html#cfn-amplifygen3-networkconnector-networkconnectorname
	//
	NetworkConnectorName *string `field:"required" json:"networkConnectorName" yaml:"networkConnectorName"`
	// The ARN of the IAM role in your account that grants the service access to your VPC.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-amplifygen3-networkconnector.html#cfn-amplifygen3-networkconnector-networkconnectorrolearn
	//
	NetworkConnectorRoleArn *string `field:"required" json:"networkConnectorRoleArn" yaml:"networkConnectorRoleArn"`
	// The IDs of the security groups attached to the connector's network interfaces.
	//
	// They must belong to the connector's VPC.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-amplifygen3-networkconnector.html#cfn-amplifygen3-networkconnector-securitygroupids
	//
	SecurityGroupIds *[]*string `field:"required" json:"securityGroupIds" yaml:"securityGroupIds"`
	// The IDs of the subnets to place the connector in.
	//
	// The connector uses the VPC that the subnets belong to. Subnets given in an update must belong to that same VPC; to move the connector to another VPC, replace it.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-amplifygen3-networkconnector.html#cfn-amplifygen3-networkconnector-subnetids
	//
	SubnetIds *[]*string `field:"required" json:"subnetIds" yaml:"subnetIds"`
	// The tags to apply to the network connector.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-amplifygen3-networkconnector.html#cfn-amplifygen3-networkconnector-tags
	//
	Tags *[]*awscdk.CfnTag `field:"optional" json:"tags" yaml:"tags"`
}

