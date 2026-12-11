package awsamplifygen3


// An environment variable for one of the app's prescribed environments.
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
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-amplifygen3-app-environmentvariable.html
//
type CfnApp_EnvironmentVariableProperty struct {
	// The name of the environment variable.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-amplifygen3-app-environmentvariable.html#cfn-amplifygen3-app-environmentvariable-key
	//
	Key *string `field:"required" json:"key" yaml:"key"`
	// Whether the value is plaintext or sensitive.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-amplifygen3-app-environmentvariable.html#cfn-amplifygen3-app-environmentvariable-type
	//
	Type *string `field:"required" json:"type" yaml:"type"`
	// A comment about the environment variable.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-amplifygen3-app-environmentvariable.html#cfn-amplifygen3-app-environmentvariable-comment
	//
	Comment *string `field:"optional" json:"comment" yaml:"comment"`
	// Where the environment variable is available.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-amplifygen3-app-environmentvariable.html#cfn-amplifygen3-app-environmentvariable-scope
	//
	Scope *string `field:"optional" json:"scope" yaml:"scope"`
	// The write-only value of the environment variable.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-amplifygen3-app-environmentvariable.html#cfn-amplifygen3-app-environmentvariable-value
	//
	Value *string `field:"optional" json:"value" yaml:"value"`
}

