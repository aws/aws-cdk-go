package awskinesis


// The starting position in the source stream from which the queue reads records.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   queueStartingPositionProperty := &QueueStartingPositionProperty{
//   	Timestamp: jsii.String("timestamp"),
//   	Type: jsii.String("type"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-kinesis-queue-queuestartingposition.html
//
type CfnQueuePropsMixin_QueueStartingPositionProperty struct {
	// The timestamp to start reading from.
	//
	// Required when Type is AT_TIMESTAMP; the timestamp must not be in the future.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-kinesis-queue-queuestartingposition.html#cfn-kinesis-queue-queuestartingposition-timestamp
	//
	Timestamp *string `field:"optional" json:"timestamp" yaml:"timestamp"`
	// The starting position type.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-kinesis-queue-queuestartingposition.html#cfn-kinesis-queue-queuestartingposition-type
	//
	Type *string `field:"optional" json:"type" yaml:"type"`
}

