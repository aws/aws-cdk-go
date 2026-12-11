package awskinesis


// Configuration controlling where records are sent after exceeding the maximum receive count.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   deadLetterConfigurationProperty := &DeadLetterConfigurationProperty{
//   	TargetType: jsii.String("targetType"),
//
//   	// the properties below are optional
//   	MaxReceiveCount: jsii.Number(123),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-kinesis-queue-deadletterconfiguration.html
//
type CfnQueue_DeadLetterConfigurationProperty struct {
	// The dead-letter target type.
	//
	// BUILT_IN uses a service-managed dead-letter target; NONE disables dead-lettering.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-kinesis-queue-deadletterconfiguration.html#cfn-kinesis-queue-deadletterconfiguration-targettype
	//
	TargetType *string `field:"required" json:"targetType" yaml:"targetType"`
	// The maximum number of times a record can be received before it is moved to the dead-letter target.
	//
	// Required when TargetType is BUILT_IN.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-kinesis-queue-deadletterconfiguration.html#cfn-kinesis-queue-deadletterconfiguration-maxreceivecount
	//
	MaxReceiveCount *float64 `field:"optional" json:"maxReceiveCount" yaml:"maxReceiveCount"`
}

