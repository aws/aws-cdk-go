package awskinesis

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
)

// Properties for defining a `CfnQueue`.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   cfnQueueProps := &CfnQueueProps{
//   	QueueName: jsii.String("queueName"),
//   	StreamConfigurationList: &[]interface{}{
//   		&QueueStreamConfigurationProperty{
//   			StreamArn: jsii.String("streamArn"),
//
//   			// the properties below are optional
//   			StartingPosition: &QueueStartingPositionProperty{
//   				Type: jsii.String("type"),
//
//   				// the properties below are optional
//   				Timestamp: jsii.String("timestamp"),
//   			},
//   		},
//   	},
//
//   	// the properties below are optional
//   	QueueAttributes: &QueueAttributesProperty{
//   		DeadLetterConfiguration: &DeadLetterConfigurationProperty{
//   			TargetType: jsii.String("targetType"),
//
//   			// the properties below are optional
//   			MaxReceiveCount: jsii.Number(123),
//   		},
//   		VisibilityTimeoutSeconds: jsii.Number(123),
//   	},
//   	Tags: &[]CfnTag{
//   		&CfnTag{
//   			Key: jsii.String("key"),
//   			Value: jsii.String("value"),
//   		},
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-kinesis-queue.html
//
type CfnQueueProps struct {
	// The name of the queue.
	//
	// The name's uniqueness is scoped per AWS account and region.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-kinesis-queue.html#cfn-kinesis-queue-queuename
	//
	QueueName *string `field:"required" json:"queueName" yaml:"queueName"`
	// List of stream configurations associated with the queue.
	//
	// v1 supports a single element; the list shape allows future extensibility to fan in from multiple streams.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-kinesis-queue.html#cfn-kinesis-queue-streamconfigurationlist
	//
	StreamConfigurationList interface{} `field:"required" json:"streamConfigurationList" yaml:"streamConfigurationList"`
	// Mutable attributes that control queue consumption behavior.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-kinesis-queue.html#cfn-kinesis-queue-queueattributes
	//
	QueueAttributes interface{} `field:"optional" json:"queueAttributes" yaml:"queueAttributes"`
	// An arbitrary set of tags (key-value pairs) to associate with the Kinesis queue.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-kinesis-queue.html#cfn-kinesis-queue-tags
	//
	Tags *[]*awscdk.CfnTag `field:"optional" json:"tags" yaml:"tags"`
}

