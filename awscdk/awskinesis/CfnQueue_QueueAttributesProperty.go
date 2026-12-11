package awskinesis


// Mutable attributes that control queue consumption behavior.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   queueAttributesProperty := &QueueAttributesProperty{
//   	DeadLetterConfiguration: &DeadLetterConfigurationProperty{
//   		TargetType: jsii.String("targetType"),
//
//   		// the properties below are optional
//   		MaxReceiveCount: jsii.Number(123),
//   	},
//   	VisibilityTimeoutSeconds: jsii.Number(123),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-kinesis-queue-queueattributes.html
//
type CfnQueue_QueueAttributesProperty struct {
	// Configuration controlling where records are sent after exceeding the maximum receive count.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-kinesis-queue-queueattributes.html#cfn-kinesis-queue-queueattributes-deadletterconfiguration
	//
	DeadLetterConfiguration interface{} `field:"optional" json:"deadLetterConfiguration" yaml:"deadLetterConfiguration"`
	// The duration, in seconds, that a received record is hidden from subsequent receive calls after being handed out to a consumer.
	//
	// Defaults to 30 seconds.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-kinesis-queue-queueattributes.html#cfn-kinesis-queue-queueattributes-visibilitytimeoutseconds
	//
	// Default: - 30.
	//
	VisibilityTimeoutSeconds *float64 `field:"optional" json:"visibilityTimeoutSeconds" yaml:"visibilityTimeoutSeconds"`
}

