package awscustomerprofiles

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
)

// Properties for defining a `CfnIntentDefinition`.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   cfnIntentDefinitionProps := &CfnIntentDefinitionProps{
//   	DomainName: jsii.String("domainName"),
//   	IntentDomain: jsii.String("intentDomain"),
//   	Intents: &[]interface{}{
//   		&IntentConfigProperty{
//   			LastSearchIntentConfig: &IntentTypeConfigProperty{
//   				Enabled: jsii.Boolean(false),
//   			},
//   			PriceSensitivityConfig: &IntentTypeConfigProperty{
//   				Enabled: jsii.Boolean(false),
//   			},
//   			UpgradeUpsellPropensityConfig: &IntentTypeConfigProperty{
//   				Enabled: jsii.Boolean(false),
//   			},
//   			WebSessionSummaryConfig: &IntentTypeConfigProperty{
//   				Enabled: jsii.Boolean(false),
//   			},
//   		},
//   	},
//
//   	// the properties below are optional
//   	Tags: &[]CfnTag{
//   		&CfnTag{
//   			Key: jsii.String("key"),
//   			Value: jsii.String("value"),
//   		},
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-customerprofiles-intentdefinition.html
//
type CfnIntentDefinitionProps struct {
	// The name of the domain for which the intent definition is created.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-customerprofiles-intentdefinition.html#cfn-customerprofiles-intentdefinition-domainname
	//
	DomainName *string `field:"required" json:"domainName" yaml:"domainName"`
	// The intent domain the intent definition applies to.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-customerprofiles-intentdefinition.html#cfn-customerprofiles-intentdefinition-intentdomain
	//
	IntentDomain *string `field:"required" json:"intentDomain" yaml:"intentDomain"`
	// The list of intent type configurations for this intent domain.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-customerprofiles-intentdefinition.html#cfn-customerprofiles-intentdefinition-intents
	//
	Intents interface{} `field:"required" json:"intents" yaml:"intents"`
	// The tags used to organize, track, or control access for this resource.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-customerprofiles-intentdefinition.html#cfn-customerprofiles-intentdefinition-tags
	//
	Tags *[]*awscdk.CfnTag `field:"optional" json:"tags" yaml:"tags"`
}

