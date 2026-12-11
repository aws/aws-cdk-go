package awsamplifygen3


// Properties for CfnIntegrationConnectionPropsMixin.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   cfnIntegrationConnectionMixinProps := &CfnIntegrationConnectionMixinProps{
//   	EnvironmentArn: jsii.String("environmentArn"),
//   	IntegrationArn: jsii.String("integrationArn"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-amplifygen3-integrationconnection.html
//
type CfnIntegrationConnectionMixinProps struct {
	// The ARN of the environment to connect the integration configuration to.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-amplifygen3-integrationconnection.html#cfn-amplifygen3-integrationconnection-environmentarn
	//
	EnvironmentArn *string `field:"optional" json:"environmentArn" yaml:"environmentArn"`
	// The ARN of the integration configuration to connect.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-amplifygen3-integrationconnection.html#cfn-amplifygen3-integrationconnection-integrationarn
	//
	IntegrationArn *string `field:"optional" json:"integrationArn" yaml:"integrationArn"`
}

