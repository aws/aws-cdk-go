package awsdsql

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
)

// Properties for defining a `CfnStream`.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   cfnStreamProps := &CfnStreamProps{
//   	ClusterIdentifier: jsii.String("clusterIdentifier"),
//   	Format: jsii.String("format"),
//   	Ordering: jsii.String("ordering"),
//   	TargetDefinition: &TargetDefinitionProperty{
//   		Kinesis: &KinesisTargetDefinitionProperty{
//   			RoleArn: jsii.String("roleArn"),
//   			StreamArn: jsii.String("streamArn"),
//   		},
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
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-dsql-stream.html
//
type CfnStreamProps struct {
	// The ID of the cluster for which to create the stream.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-dsql-stream.html#cfn-dsql-stream-clusteridentifier
	//
	ClusterIdentifier *string `field:"required" json:"clusterIdentifier" yaml:"clusterIdentifier"`
	// The format of the stream records.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-dsql-stream.html#cfn-dsql-stream-format
	//
	Format *string `field:"required" json:"format" yaml:"format"`
	// The ordering mode for the stream.
	//
	// Determines how change events are ordered when delivered to the target.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-dsql-stream.html#cfn-dsql-stream-ordering
	//
	Ordering *string `field:"required" json:"ordering" yaml:"ordering"`
	// The target destination configuration for the stream.
	//
	// Contains Kinesis stream configuration including stream ARN and IAM role ARN.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-dsql-stream.html#cfn-dsql-stream-targetdefinition
	//
	TargetDefinition interface{} `field:"required" json:"targetDefinition" yaml:"targetDefinition"`
	// An array of key-value pairs to apply to this stream.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-dsql-stream.html#cfn-dsql-stream-tags
	//
	Tags *[]*awscdk.CfnTag `field:"optional" json:"tags" yaml:"tags"`
}

