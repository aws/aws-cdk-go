package awseventsv2


// A single Kafka record header.
//
// Key and Value each accept a literal or a JSONata expression.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   mskHeaderProperty := &MskHeaderProperty{
//   	Key: jsii.String("key"),
//
//   	// the properties below are optional
//   	Value: jsii.String("value"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-eventsv2-subscriber-mskheader.html
//
type CfnSubscriber_MskHeaderProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-eventsv2-subscriber-mskheader.html#cfn-eventsv2-subscriber-mskheader-key
	//
	Key *string `field:"required" json:"key" yaml:"key"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-eventsv2-subscriber-mskheader.html#cfn-eventsv2-subscriber-mskheader-value
	//
	Value *string `field:"optional" json:"value" yaml:"value"`
}

