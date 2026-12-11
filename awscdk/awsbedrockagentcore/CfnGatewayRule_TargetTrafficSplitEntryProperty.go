package awsbedrockagentcore


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   targetTrafficSplitEntryProperty := &TargetTrafficSplitEntryProperty{
//   	Name: jsii.String("name"),
//   	TargetName: jsii.String("targetName"),
//   	Weight: jsii.Number(123),
//
//   	// the properties below are optional
//   	Description: jsii.String("description"),
//   	Fallback: &FallbackProperty{
//   		TargetFallback: &[]interface{}{
//   			&FallbackTargetProperty{
//   				TargetName: jsii.String("targetName"),
//
//   				// the properties below are optional
//   				FirstByteTimeoutMilliseconds: jsii.Number(123),
//   				Model: jsii.String("model"),
//   				TriggerOn: &FallbackTriggersProperty{
//   					Errors: &[]*string{
//   						jsii.String("errors"),
//   					},
//   					StatusCodes: &[]*string{
//   						jsii.String("statusCodes"),
//   					},
//   				},
//   			},
//   		},
//
//   		// the properties below are optional
//   		CircuitBreaker: &CircuitBreakerConfigurationProperty{
//   			Mode: jsii.String("mode"),
//   		},
//   		FirstByteTimeoutMilliseconds: jsii.Number(123),
//   		TriggerOn: &FallbackTriggersProperty{
//   			Errors: &[]*string{
//   				jsii.String("errors"),
//   			},
//   			StatusCodes: &[]*string{
//   				jsii.String("statusCodes"),
//   			},
//   		},
//   	},
//   	Metadata: map[string]*string{
//   		"metadataKey": jsii.String("metadata"),
//   	},
//   	Model: jsii.String("model"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-bedrockagentcore-gatewayrule-targettrafficsplitentry.html
//
type CfnGatewayRule_TargetTrafficSplitEntryProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-bedrockagentcore-gatewayrule-targettrafficsplitentry.html#cfn-bedrockagentcore-gatewayrule-targettrafficsplitentry-name
	//
	Name *string `field:"required" json:"name" yaml:"name"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-bedrockagentcore-gatewayrule-targettrafficsplitentry.html#cfn-bedrockagentcore-gatewayrule-targettrafficsplitentry-targetname
	//
	TargetName *string `field:"required" json:"targetName" yaml:"targetName"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-bedrockagentcore-gatewayrule-targettrafficsplitentry.html#cfn-bedrockagentcore-gatewayrule-targettrafficsplitentry-weight
	//
	Weight *float64 `field:"required" json:"weight" yaml:"weight"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-bedrockagentcore-gatewayrule-targettrafficsplitentry.html#cfn-bedrockagentcore-gatewayrule-targettrafficsplitentry-description
	//
	Description *string `field:"optional" json:"description" yaml:"description"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-bedrockagentcore-gatewayrule-targettrafficsplitentry.html#cfn-bedrockagentcore-gatewayrule-targettrafficsplitentry-fallback
	//
	Fallback interface{} `field:"optional" json:"fallback" yaml:"fallback"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-bedrockagentcore-gatewayrule-targettrafficsplitentry.html#cfn-bedrockagentcore-gatewayrule-targettrafficsplitentry-metadata
	//
	Metadata interface{} `field:"optional" json:"metadata" yaml:"metadata"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-bedrockagentcore-gatewayrule-targettrafficsplitentry.html#cfn-bedrockagentcore-gatewayrule-targettrafficsplitentry-model
	//
	Model *string `field:"optional" json:"model" yaml:"model"`
}

