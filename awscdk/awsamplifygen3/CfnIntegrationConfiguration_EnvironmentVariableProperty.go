package awsamplifygen3


// An environment variable the integration provides to connected apps.
//
// For a custom integration, the customer defines each variable with Value and Type. For other integration types, the type provides the variables, and an entry can only rename one with KeyOverride.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   environmentVariableProperty := &EnvironmentVariableProperty{
//   	Key: jsii.String("key"),
//
//   	// the properties below are optional
//   	KeyOverride: jsii.String("keyOverride"),
//   	Type: jsii.String("type"),
//   	Value: jsii.String("value"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-amplifygen3-integrationconfiguration-environmentvariable.html
//
type CfnIntegrationConfiguration_EnvironmentVariableProperty struct {
	// The name of a variable the integration type provides.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-amplifygen3-integrationconfiguration-environmentvariable.html#cfn-amplifygen3-integrationconfiguration-environmentvariable-key
	//
	Key *string `field:"required" json:"key" yaml:"key"`
	// The name that connected apps see the variable as, in place of Key.
	//
	// Must differ from Key. Required for integration types other than custom.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-amplifygen3-integrationconfiguration-environmentvariable.html#cfn-amplifygen3-integrationconfiguration-environmentvariable-keyoverride
	//
	KeyOverride *string `field:"optional" json:"keyOverride" yaml:"keyOverride"`
	// Whether a custom integration's variable value is plaintext or sensitive.
	//
	// Required for custom integrations and can't be changed for an existing Key. Not allowed for other integration types.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-amplifygen3-integrationconfiguration-environmentvariable.html#cfn-amplifygen3-integrationconfiguration-environmentvariable-type
	//
	Type *string `field:"optional" json:"type" yaml:"type"`
	// The value of a custom integration's variable.
	//
	// Write-only. CloudFormation can't detect drift on it. Not allowed for other integration types.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-amplifygen3-integrationconfiguration-environmentvariable.html#cfn-amplifygen3-integrationconfiguration-environmentvariable-value
	//
	Value *string `field:"optional" json:"value" yaml:"value"`
}

