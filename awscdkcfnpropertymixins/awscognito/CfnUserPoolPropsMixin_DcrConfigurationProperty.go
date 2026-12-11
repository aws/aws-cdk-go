package awscognito


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   dcrConfigurationProperty := &DcrConfigurationProperty{
//   	AllowedScopes: &[]*string{
//   		jsii.String("allowedScopes"),
//   	},
//   	AuthenticatedGrantTypes: &[]*string{
//   		jsii.String("authenticatedGrantTypes"),
//   	},
//   	EnableStatus: jsii.String("enableStatus"),
//   	OpenDcrEnabled: jsii.Boolean(false),
//   	OpenDcrGrantTypes: &[]*string{
//   		jsii.String("openDcrGrantTypes"),
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-cognito-userpool-dcrconfiguration.html
//
type CfnUserPoolPropsMixin_DcrConfigurationProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-cognito-userpool-dcrconfiguration.html#cfn-cognito-userpool-dcrconfiguration-allowedscopes
	//
	AllowedScopes *[]*string `field:"optional" json:"allowedScopes" yaml:"allowedScopes"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-cognito-userpool-dcrconfiguration.html#cfn-cognito-userpool-dcrconfiguration-authenticatedgranttypes
	//
	AuthenticatedGrantTypes *[]*string `field:"optional" json:"authenticatedGrantTypes" yaml:"authenticatedGrantTypes"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-cognito-userpool-dcrconfiguration.html#cfn-cognito-userpool-dcrconfiguration-enablestatus
	//
	EnableStatus *string `field:"optional" json:"enableStatus" yaml:"enableStatus"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-cognito-userpool-dcrconfiguration.html#cfn-cognito-userpool-dcrconfiguration-opendcrenabled
	//
	OpenDcrEnabled interface{} `field:"optional" json:"openDcrEnabled" yaml:"openDcrEnabled"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-cognito-userpool-dcrconfiguration.html#cfn-cognito-userpool-dcrconfiguration-opendcrgranttypes
	//
	OpenDcrGrantTypes *[]*string `field:"optional" json:"openDcrGrantTypes" yaml:"openDcrGrantTypes"`
}

