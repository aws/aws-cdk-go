package awskinesis


// The configuration of the Kinesis stream that the queue reads from.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   queueStreamConfigurationProperty := &QueueStreamConfigurationProperty{
//   	StreamArn: jsii.String("streamArn"),
//
//   	// the properties below are optional
//   	StartingPosition: &QueueStartingPositionProperty{
//   		Type: jsii.String("type"),
//
//   		// the properties below are optional
//   		Timestamp: jsii.String("timestamp"),
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-kinesis-queue-queuestreamconfiguration.html
//
type CfnQueue_QueueStreamConfigurationProperty struct {
	// The Amazon resource name (ARN) of the Kinesis data stream that the queue reads from.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-kinesis-queue-queuestreamconfiguration.html#cfn-kinesis-queue-queuestreamconfiguration-streamarn
	//
	StreamArn *string `field:"required" json:"streamArn" yaml:"streamArn"`
	// The starting position in the source stream from which the queue reads records.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-kinesis-queue-queuestreamconfiguration.html#cfn-kinesis-queue-queuestreamconfiguration-startingposition
	//
	StartingPosition interface{} `field:"optional" json:"startingPosition" yaml:"startingPosition"`
}

