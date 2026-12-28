package awsbedrockagentcore

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
)

// Properties for defining a `CfnPolicyEngine`.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   var iam interface{}
//
//   cfnPolicyEngineProps := &CfnPolicyEngineProps{
//   	Name: jsii.String("name"),
//
//   	// the properties below are optional
//   	Description: jsii.String("description"),
//   	EncryptionKeyArn: jsii.String("encryptionKeyArn"),
//   	PolicyInformationProviderConfiguration: map[string]interface{}{
//   		"policyInformationProviderConfigurationKey": &PolicyInformationProviderConfigurationProperty{
//   			CredentialProvider: &PolicyInformationProviderCredentialProviderProperty{
//   				ApiKey: &ApiKeyCredentialProviderProperty{
//   					Arn: jsii.String("arn"),
//   				},
//   				Iam: iam,
//   			},
//
//   			// the properties below are optional
//   			Url: jsii.String("url"),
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
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-bedrockagentcore-policyengine.html
//
type CfnPolicyEngineProps struct {
	// The customer-assigned immutable name for the policy engine.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-bedrockagentcore-policyengine.html#cfn-bedrockagentcore-policyengine-name
	//
	Name *string `field:"required" json:"name" yaml:"name"`
	// A human-readable description of the policy engine's purpose and scope.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-bedrockagentcore-policyengine.html#cfn-bedrockagentcore-policyengine-description
	//
	Description *string `field:"optional" json:"description" yaml:"description"`
	// The ARN of the KMS key used to encrypt the policy engine data.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-bedrockagentcore-policyengine.html#cfn-bedrockagentcore-policyengine-encryptionkeyarn
	//
	EncryptionKeyArn *string `field:"optional" json:"encryptionKeyArn" yaml:"encryptionKeyArn"`
	// The policy information provider configurations on the policy engine, keyed by provider template id.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-bedrockagentcore-policyengine.html#cfn-bedrockagentcore-policyengine-policyinformationproviderconfiguration
	//
	PolicyInformationProviderConfiguration interface{} `field:"optional" json:"policyInformationProviderConfiguration" yaml:"policyInformationProviderConfiguration"`
	// A list of tags to assign to the policy engine.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-bedrockagentcore-policyengine.html#cfn-bedrockagentcore-policyengine-tags
	//
	Tags *[]*awscdk.CfnTag `field:"optional" json:"tags" yaml:"tags"`
}

