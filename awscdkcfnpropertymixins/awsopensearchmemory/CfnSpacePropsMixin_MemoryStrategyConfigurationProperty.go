package awsopensearchmemory


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   memoryStrategyConfigurationProperty := &MemoryStrategyConfigurationProperty{
//   	ConsolidationEnabled: jsii.Boolean(false),
//   	ExtractEveryNMessages: jsii.Number(123),
//   	ExtractEveryNTokens: jsii.Number(123),
//   	ExtractionPrompt: jsii.String("extractionPrompt"),
//   	ExtractionSeedRecentN: jsii.Number(123),
//   	ExtractionSeedTopK: jsii.Number(123),
//   	IdleTimeoutSeconds: jsii.Number(123),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-opensearchmemory-space-memorystrategyconfiguration.html
//
type CfnSpacePropsMixin_MemoryStrategyConfigurationProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-opensearchmemory-space-memorystrategyconfiguration.html#cfn-opensearchmemory-space-memorystrategyconfiguration-consolidationenabled
	//
	ConsolidationEnabled interface{} `field:"optional" json:"consolidationEnabled" yaml:"consolidationEnabled"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-opensearchmemory-space-memorystrategyconfiguration.html#cfn-opensearchmemory-space-memorystrategyconfiguration-extracteverynmessages
	//
	ExtractEveryNMessages *float64 `field:"optional" json:"extractEveryNMessages" yaml:"extractEveryNMessages"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-opensearchmemory-space-memorystrategyconfiguration.html#cfn-opensearchmemory-space-memorystrategyconfiguration-extracteveryntokens
	//
	ExtractEveryNTokens *float64 `field:"optional" json:"extractEveryNTokens" yaml:"extractEveryNTokens"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-opensearchmemory-space-memorystrategyconfiguration.html#cfn-opensearchmemory-space-memorystrategyconfiguration-extractionprompt
	//
	ExtractionPrompt *string `field:"optional" json:"extractionPrompt" yaml:"extractionPrompt"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-opensearchmemory-space-memorystrategyconfiguration.html#cfn-opensearchmemory-space-memorystrategyconfiguration-extractionseedrecentn
	//
	ExtractionSeedRecentN *float64 `field:"optional" json:"extractionSeedRecentN" yaml:"extractionSeedRecentN"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-opensearchmemory-space-memorystrategyconfiguration.html#cfn-opensearchmemory-space-memorystrategyconfiguration-extractionseedtopk
	//
	ExtractionSeedTopK *float64 `field:"optional" json:"extractionSeedTopK" yaml:"extractionSeedTopK"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-opensearchmemory-space-memorystrategyconfiguration.html#cfn-opensearchmemory-space-memorystrategyconfiguration-idletimeoutseconds
	//
	IdleTimeoutSeconds *float64 `field:"optional" json:"idleTimeoutSeconds" yaml:"idleTimeoutSeconds"`
}

