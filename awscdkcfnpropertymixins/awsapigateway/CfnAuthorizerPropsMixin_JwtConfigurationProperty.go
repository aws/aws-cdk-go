package awsapigateway


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   jwtConfigurationProperty := &JwtConfigurationProperty{
//   	DefaultAlgorithms: &[]*string{
//   		jsii.String("defaultAlgorithms"),
//   	},
//   	Issuers: &[]interface{}{
//   		&JwtIssuerProperty{
//   			AdditionalClaims: &[]interface{}{
//   				&JwtAdditionalClaimProperty{
//   					ClaimName: jsii.String("claimName"),
//   					ExpectedValues: &[]*string{
//   						jsii.String("expectedValues"),
//   					},
//   					Format: jsii.String("format"),
//   					Required: jsii.Boolean(false),
//   				},
//   			},
//   			Audiences: &[]*string{
//   				jsii.String("audiences"),
//   			},
//   			Issuer: jsii.String("issuer"),
//   		},
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-apigateway-authorizer-jwtconfiguration.html
//
type CfnAuthorizerPropsMixin_JwtConfigurationProperty struct {
	// The signing algorithms the authorizer accepts: RS256, RS384, RS512, ES256, ES384 or ES512.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-apigateway-authorizer-jwtconfiguration.html#cfn-apigateway-authorizer-jwtconfiguration-defaultalgorithms
	//
	DefaultAlgorithms *[]*string `field:"optional" json:"defaultAlgorithms" yaml:"defaultAlgorithms"`
	// The token issuers the authorizer accepts.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-apigateway-authorizer-jwtconfiguration.html#cfn-apigateway-authorizer-jwtconfiguration-issuers
	//
	Issuers interface{} `field:"optional" json:"issuers" yaml:"issuers"`
}

