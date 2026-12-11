package awsamplifygen3


// An environment variable for the environment.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   environmentVariableProperty := &EnvironmentVariableProperty{
//   	Key: jsii.String("key"),
//   	Type: jsii.String("type"),
//
//   	// the properties below are optional
//   	Comment: jsii.String("comment"),
//   	Scope: jsii.String("scope"),
//   	Value: jsii.String("value"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-amplifygen3-environment-environmentvariable.html
//
type CfnEnvironment_EnvironmentVariableProperty struct {
	// The name of the environment variable.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-amplifygen3-environment-environmentvariable.html#cfn-amplifygen3-environment-environmentvariable-key
	//
	Key *string `field:"required" json:"key" yaml:"key"`
	// Whether the value is plaintext or sensitive.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-amplifygen3-environment-environmentvariable.html#cfn-amplifygen3-environment-environmentvariable-type
	//
	Type *string `field:"required" json:"type" yaml:"type"`
	// A comment about the environment variable.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-amplifygen3-environment-environmentvariable.html#cfn-amplifygen3-environment-environmentvariable-comment
	//
	Comment *string `field:"optional" json:"comment" yaml:"comment"`
	// Where the environment variable is available.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-amplifygen3-environment-environmentvariable.html#cfn-amplifygen3-environment-environmentvariable-scope
	//
	Scope *string `field:"optional" json:"scope" yaml:"scope"`
	// The write-only value of the environment variable.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-amplifygen3-environment-environmentvariable.html#cfn-amplifygen3-environment-environmentvariable-value
	//
	Value *string `field:"optional" json:"value" yaml:"value"`
}

