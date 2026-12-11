package awsamplifygen3


// An Amazon Bedrock model integration.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   bedrockConfigurationProperty := &BedrockConfigurationProperty{
//   	ModelId: jsii.String("modelId"),
//   	RegionName: jsii.String("regionName"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-amplifygen3-integrationconfiguration-bedrockconfiguration.html
//
type CfnIntegrationConfigurationPropsMixin_BedrockConfigurationProperty struct {
	// The ID of the foundation model or system-defined inference profile.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-amplifygen3-integrationconfiguration-bedrockconfiguration.html#cfn-amplifygen3-integrationconfiguration-bedrockconfiguration-modelid
	//
	ModelId *string `field:"optional" json:"modelId" yaml:"modelId"`
	// The Region that apps invoke Amazon Bedrock in.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-amplifygen3-integrationconfiguration-bedrockconfiguration.html#cfn-amplifygen3-integrationconfiguration-bedrockconfiguration-regionname
	//
	RegionName *string `field:"optional" json:"regionName" yaml:"regionName"`
}

