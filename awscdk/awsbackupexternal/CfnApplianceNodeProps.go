package awsbackupexternal

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
)

// Properties for defining a `CfnApplianceNode`.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   cfnApplianceNodeProps := &CfnApplianceNodeProps{
//   	ApplianceArn: jsii.String("applianceArn"),
//   	InstanceId: jsii.String("instanceId"),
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
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-backupexternal-appliancenode.html
//
type CfnApplianceNodeProps struct {
	// The Amazon Resource Name (ARN) of the appliance whose cluster this node joins.
	//
	// Required to identify and operate on the node (GetNode/DeleteNode are scoped by appliance).
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-backupexternal-appliancenode.html#cfn-backupexternal-appliancenode-appliancearn
	//
	ApplianceArn *string `field:"required" json:"applianceArn" yaml:"applianceArn"`
	// The ID of the EC2 instance that backs this node.
	//
	// Used only at create time to discover the service-generated node (by matching the instance's private IP); the service never stores or returns it.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-backupexternal-appliancenode.html#cfn-backupexternal-appliancenode-instanceid
	//
	InstanceId *string `field:"required" json:"instanceId" yaml:"instanceId"`
	// The tags to associate with the node.
	//
	// A node has no create API of its own, so tags are applied once the node has been verified into the cluster rather than as part of a create call.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-backupexternal-appliancenode.html#cfn-backupexternal-appliancenode-tags
	//
	Tags *[]*awscdk.CfnTag `field:"optional" json:"tags" yaml:"tags"`
}

