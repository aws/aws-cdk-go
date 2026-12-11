package awskinesis

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
)

// Properties for CfnQueuePropsMixin.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   cfnQueueMixinProps := &CfnQueueMixinProps{
//   	QueueAttributes: &QueueAttributesProperty{
//   		DeadLetterConfiguration: &DeadLetterConfigurationProperty{
//   			MaxReceiveCount: jsii.Number(123),
//   			TargetType: jsii.String("targetType"),
//   		},
//   		VisibilityTimeoutSeconds: jsii.Number(123),
//   	},
//   	QueueName: jsii.String("queueName"),
//   	StreamConfigurationList: &[]interface{}{
//   		&QueueStreamConfigurationProperty{
//   			StartingPosition: &QueueStartingPositionProperty{
//   				Timestamp: jsii.String("timestamp"),
//   				Type: jsii.String("type"),
//   			},
//   			StreamArn: jsii.String("streamArn"),
//   		},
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
type CfnQueueMixinProps struct {
	// Mutable attributes that control queue consumption behavior.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-kinesis-queue.html#cfn-kinesis-queue-queueattributes
	//
	QueueAttributes interface{} `field:"optional" json:"queueAttributes" yaml:"queueAttributes"`
	// The name of the queue.
	//
	// The name's uniqueness is scoped per AWS account and region.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-kinesis-queue.html#cfn-kinesis-queue-queuename
	//
	QueueName *string `field:"optional" json:"queueName" yaml:"queueName"`
	// List of stream configurations associated with the queue.
	//
	// v1 supports a single element; the list shape allows future extensibility to fan in from multiple streams.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-kinesis-queue.html#cfn-kinesis-queue-streamconfigurationlist
	//
	StreamConfigurationList interface{} `field:"optional" json:"streamConfigurationList" yaml:"streamConfigurationList"`
	// An arbitrary set of tags (key-value pairs) to associate with the Kinesis queue.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-kinesis-queue.html#cfn-kinesis-queue-tags
	//
	Tags *[]*awscdk.CfnTag `field:"optional" json:"tags" yaml:"tags"`
}

