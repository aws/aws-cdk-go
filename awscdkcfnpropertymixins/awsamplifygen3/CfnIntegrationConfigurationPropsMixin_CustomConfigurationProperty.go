package awsamplifygen3


// A custom resource integration.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   customConfigurationProperty := &CustomConfigurationProperty{
//   	ResourceArn: jsii.String("resourceArn"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-amplifygen3-integrationconfiguration-customconfiguration.html
//
type CfnIntegrationConfigurationPropsMixin_CustomConfigurationProperty struct {
	// The ARN of the custom resource, when the target is ARN-addressable.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-amplifygen3-integrationconfiguration-customconfiguration.html#cfn-amplifygen3-integrationconfiguration-customconfiguration-resourcearn
	//
	ResourceArn *string `field:"optional" json:"resourceArn" yaml:"resourceArn"`
}

