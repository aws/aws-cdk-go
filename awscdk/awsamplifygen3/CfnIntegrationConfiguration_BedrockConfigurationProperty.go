package awsamplifygen3


// An Amazon Bedrock model integration.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   bedrockConfigurationProperty := &BedrockConfigurationProperty{
//   	RegionName: jsii.String("regionName"),
//
//   	// the properties below are optional
//   	ModelId: jsii.String("modelId"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-amplifygen3-integrationconfiguration-bedrockconfiguration.html
//
type CfnIntegrationConfiguration_BedrockConfigurationProperty struct {
	// The Region that apps invoke Amazon Bedrock in.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-amplifygen3-integrationconfiguration-bedrockconfiguration.html#cfn-amplifygen3-integrationconfiguration-bedrockconfiguration-regionname
	//
	RegionName *string `field:"required" json:"regionName" yaml:"regionName"`
	// The ID of the foundation model or system-defined inference profile.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-amplifygen3-integrationconfiguration-bedrockconfiguration.html#cfn-amplifygen3-integrationconfiguration-bedrockconfiguration-modelid
	//
	ModelId *string `field:"optional" json:"modelId" yaml:"modelId"`
}

