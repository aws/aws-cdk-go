package awsopensearchmemory


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   memoryStrategyProperty := &MemoryStrategyProperty{
//   	Name: jsii.String("name"),
//   	Type: jsii.String("type"),
//
//   	// the properties below are optional
//   	Configuration: &MemoryStrategyConfigurationProperty{
//   		ConsolidationEnabled: jsii.Boolean(false),
//   		ExtractEveryNMessages: jsii.Number(123),
//   		ExtractEveryNTokens: jsii.Number(123),
//   		ExtractionPrompt: jsii.String("extractionPrompt"),
//   		ExtractionSeedRecentN: jsii.Number(123),
//   		ExtractionSeedTopK: jsii.Number(123),
//   		IdleTimeoutSeconds: jsii.Number(123),
//   	},
//   	Description: jsii.String("description"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-opensearchmemory-space-memorystrategy.html
//
type CfnSpace_MemoryStrategyProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-opensearchmemory-space-memorystrategy.html#cfn-opensearchmemory-space-memorystrategy-name
	//
	Name *string `field:"required" json:"name" yaml:"name"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-opensearchmemory-space-memorystrategy.html#cfn-opensearchmemory-space-memorystrategy-type
	//
	Type *string `field:"required" json:"type" yaml:"type"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-opensearchmemory-space-memorystrategy.html#cfn-opensearchmemory-space-memorystrategy-configuration
	//
	Configuration interface{} `field:"optional" json:"configuration" yaml:"configuration"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-opensearchmemory-space-memorystrategy.html#cfn-opensearchmemory-space-memorystrategy-description
	//
	Description *string `field:"optional" json:"description" yaml:"description"`
}

