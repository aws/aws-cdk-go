package awsopensearchmemory

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
)

// Properties for defining a `CfnSpace`.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   cfnSpaceProps := &CfnSpaceProps{
//   	Name: jsii.String("name"),
//
//   	// the properties below are optional
//   	EncryptionConfiguration: &EncryptionConfigurationProperty{
//   		KmsKeyArn: jsii.String("kmsKeyArn"),
//   	},
//   	EventExpiryDays: jsii.Number(123),
//   	ExtractionModelId: jsii.String("extractionModelId"),
//   	MemoryExpiryDays: jsii.Number(123),
//   	MemoryStrategies: &[]interface{}{
//   		&MemoryStrategyProperty{
//   			Name: jsii.String("name"),
//   			Type: jsii.String("type"),
//
//   			// the properties below are optional
//   			Configuration: &MemoryStrategyConfigurationProperty{
//   				ConsolidationEnabled: jsii.Boolean(false),
//   				ExtractEveryNMessages: jsii.Number(123),
//   				ExtractEveryNTokens: jsii.Number(123),
//   				ExtractionPrompt: jsii.String("extractionPrompt"),
//   				ExtractionSeedRecentN: jsii.Number(123),
//   				ExtractionSeedTopK: jsii.Number(123),
//   				IdleTimeoutSeconds: jsii.Number(123),
//   			},
//   			Description: jsii.String("description"),
//   		},
//   	},
//   	Tags: &[]CfnTag{
//   		&CfnTag{
//   			Key: jsii.String("key"),
//   			Value: jsii.String("value"),
//   		},
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-opensearchmemory-space.html
//
type CfnSpaceProps struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-opensearchmemory-space.html#cfn-opensearchmemory-space-name
	//
	Name *string `field:"required" json:"name" yaml:"name"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-opensearchmemory-space.html#cfn-opensearchmemory-space-encryptionconfiguration
	//
	EncryptionConfiguration interface{} `field:"optional" json:"encryptionConfiguration" yaml:"encryptionConfiguration"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-opensearchmemory-space.html#cfn-opensearchmemory-space-eventexpirydays
	//
	EventExpiryDays *float64 `field:"optional" json:"eventExpiryDays" yaml:"eventExpiryDays"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-opensearchmemory-space.html#cfn-opensearchmemory-space-extractionmodelid
	//
	ExtractionModelId *string `field:"optional" json:"extractionModelId" yaml:"extractionModelId"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-opensearchmemory-space.html#cfn-opensearchmemory-space-memoryexpirydays
	//
	MemoryExpiryDays *float64 `field:"optional" json:"memoryExpiryDays" yaml:"memoryExpiryDays"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-opensearchmemory-space.html#cfn-opensearchmemory-space-memorystrategies
	//
	MemoryStrategies interface{} `field:"optional" json:"memoryStrategies" yaml:"memoryStrategies"`
	// An array of key-value pairs to apply to this resource.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-opensearchmemory-space.html#cfn-opensearchmemory-space-tags
	//
	Tags *[]*awscdk.CfnTag `field:"optional" json:"tags" yaml:"tags"`
}

