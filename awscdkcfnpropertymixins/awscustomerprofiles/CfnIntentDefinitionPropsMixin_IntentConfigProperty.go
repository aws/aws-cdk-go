package awscustomerprofiles


// Configuration for a single intent type within an intent domain.
//
// Exactly one member must be set.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   intentConfigProperty := &IntentConfigProperty{
//   	LastSearchIntentConfig: &IntentTypeConfigProperty{
//   		Enabled: jsii.Boolean(false),
//   	},
//   	PriceSensitivityConfig: &IntentTypeConfigProperty{
//   		Enabled: jsii.Boolean(false),
//   	},
//   	UpgradeUpsellPropensityConfig: &IntentTypeConfigProperty{
//   		Enabled: jsii.Boolean(false),
//   	},
//   	WebSessionSummaryConfig: &IntentTypeConfigProperty{
//   		Enabled: jsii.Boolean(false),
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-customerprofiles-intentdefinition-intentconfig.html
//
type CfnIntentDefinitionPropsMixin_IntentConfigProperty struct {
	// Configuration for a single intent type.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-customerprofiles-intentdefinition-intentconfig.html#cfn-customerprofiles-intentdefinition-intentconfig-lastsearchintentconfig
	//
	LastSearchIntentConfig interface{} `field:"optional" json:"lastSearchIntentConfig" yaml:"lastSearchIntentConfig"`
	// Configuration for a single intent type.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-customerprofiles-intentdefinition-intentconfig.html#cfn-customerprofiles-intentdefinition-intentconfig-pricesensitivityconfig
	//
	PriceSensitivityConfig interface{} `field:"optional" json:"priceSensitivityConfig" yaml:"priceSensitivityConfig"`
	// Configuration for a single intent type.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-customerprofiles-intentdefinition-intentconfig.html#cfn-customerprofiles-intentdefinition-intentconfig-upgradeupsellpropensityconfig
	//
	UpgradeUpsellPropensityConfig interface{} `field:"optional" json:"upgradeUpsellPropensityConfig" yaml:"upgradeUpsellPropensityConfig"`
	// Configuration for a single intent type.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-customerprofiles-intentdefinition-intentconfig.html#cfn-customerprofiles-intentdefinition-intentconfig-websessionsummaryconfig
	//
	WebSessionSummaryConfig interface{} `field:"optional" json:"webSessionSummaryConfig" yaml:"webSessionSummaryConfig"`
}

