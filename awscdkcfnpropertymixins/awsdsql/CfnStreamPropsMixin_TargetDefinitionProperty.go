package awsdsql


// The target destination configuration for the stream.
//
// Contains Kinesis stream configuration including stream ARN and IAM role ARN.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   targetDefinitionProperty := &TargetDefinitionProperty{
//   	Kinesis: &KinesisTargetDefinitionProperty{
//   		RoleArn: jsii.String("roleArn"),
//   		StreamArn: jsii.String("streamArn"),
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-dsql-stream-targetdefinition.html
//
type CfnStreamPropsMixin_TargetDefinitionProperty struct {
	// Kinesis stream target configuration.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-dsql-stream-targetdefinition.html#cfn-dsql-stream-targetdefinition-kinesis
	//
	Kinesis interface{} `field:"optional" json:"kinesis" yaml:"kinesis"`
}

