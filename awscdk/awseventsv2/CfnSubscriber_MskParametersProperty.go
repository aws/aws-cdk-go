package awseventsv2


// Parameters for producing events to an Amazon Managed Streaming for Apache Kafka (Amazon MSK) cluster, used when TargetArn is an Amazon MSK cluster ARN.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   mskParametersProperty := &MskParametersProperty{
//   	Connectivity: jsii.String("connectivity"),
//   	TopicName: jsii.String("topicName"),
//
//   	// the properties below are optional
//   	Acks: jsii.String("acks"),
//   	ClientId: jsii.String("clientId"),
//   	Compression: jsii.String("compression"),
//   	Headers: &[]interface{}{
//   		&MskHeaderProperty{
//   			Key: jsii.String("key"),
//
//   			// the properties below are optional
//   			Value: jsii.String("value"),
//   		},
//   	},
//   	PartitionKey: jsii.String("partitionKey"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-eventsv2-subscriber-mskparameters.html
//
type CfnSubscriber_MskParametersProperty struct {
	// Specifies how the service connects to the Amazon MSK cluster.
	//
	// PUBLIC connects through the cluster's public access. PRIVATE connects through the cluster's multi-VPC private connectivity. You must turn on the chosen connectivity path, with IAM access control, on the cluster.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-eventsv2-subscriber-mskparameters.html#cfn-eventsv2-subscriber-mskparameters-connectivity
	//
	Connectivity *string `field:"required" json:"connectivity" yaml:"connectivity"`
	// Name of the Kafka topic events are produced to.
	//
	// Accepts a literal or a JSONata expression.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-eventsv2-subscriber-mskparameters.html#cfn-eventsv2-subscriber-mskparameters-topicname
	//
	TopicName *string `field:"required" json:"topicName" yaml:"topicName"`
	// Producer acknowledgement mode.
	//
	// ALL waits for all in-sync replicas. LEADER waits for the partition leader only. Defaults to ALL.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-eventsv2-subscriber-mskparameters.html#cfn-eventsv2-subscriber-mskparameters-acks
	//
	Acks *string `field:"optional" json:"acks" yaml:"acks"`
	// Producer client.id passed to the Kafka broker. A literal, not a JSONata expression.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-eventsv2-subscriber-mskparameters.html#cfn-eventsv2-subscriber-mskparameters-clientid
	//
	ClientId *string `field:"optional" json:"clientId" yaml:"clientId"`
	// Producer compression codec applied to the record batch.
	//
	// Defaults to NONE.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-eventsv2-subscriber-mskparameters.html#cfn-eventsv2-subscriber-mskparameters-compression
	//
	Compression *string `field:"optional" json:"compression" yaml:"compression"`
	// Kafka record headers attached to each produced record.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-eventsv2-subscriber-mskparameters.html#cfn-eventsv2-subscriber-mskparameters-headers
	//
	Headers interface{} `field:"optional" json:"headers" yaml:"headers"`
	// Kafka record key.
	//
	// Accepts a literal or a JSONata expression; the resolved value selects the destination partition.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-eventsv2-subscriber-mskparameters.html#cfn-eventsv2-subscriber-mskparameters-partitionkey
	//
	PartitionKey *string `field:"optional" json:"partitionKey" yaml:"partitionKey"`
}

