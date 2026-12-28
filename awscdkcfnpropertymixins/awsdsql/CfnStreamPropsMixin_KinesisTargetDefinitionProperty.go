package awsdsql


// Kinesis stream target configuration.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   kinesisTargetDefinitionProperty := &KinesisTargetDefinitionProperty{
//   	RoleArn: jsii.String("roleArn"),
//   	StreamArn: jsii.String("streamArn"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-dsql-stream-kinesistargetdefinition.html
//
type CfnStreamPropsMixin_KinesisTargetDefinitionProperty struct {
	// The ARN of the IAM role that grants permission to write to the Kinesis stream.
	//
	// This can be a standard role (arn:aws:iam::account-id:role/role-name) or a role with a path prefix (arn:aws:iam::account-id:role/service-role/role-name), such as roles auto-created by the console.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-dsql-stream-kinesistargetdefinition.html#cfn-dsql-stream-kinesistargetdefinition-rolearn
	//
	RoleArn *string `field:"optional" json:"roleArn" yaml:"roleArn"`
	// The ARN of the Kinesis stream.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-dsql-stream-kinesistargetdefinition.html#cfn-dsql-stream-kinesistargetdefinition-streamarn
	//
	StreamArn *string `field:"optional" json:"streamArn" yaml:"streamArn"`
}

