package awscustomerprofiles


// Configuration for a single intent type.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   intentTypeConfigProperty := &IntentTypeConfigProperty{
//   	Enabled: jsii.Boolean(false),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-customerprofiles-intentdefinition-intenttypeconfig.html
//
type CfnIntentDefinitionPropsMixin_IntentTypeConfigProperty struct {
	// Whether this intent type is enabled.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-customerprofiles-intentdefinition-intenttypeconfig.html#cfn-customerprofiles-intentdefinition-intenttypeconfig-enabled
	//
	Enabled interface{} `field:"optional" json:"enabled" yaml:"enabled"`
}

