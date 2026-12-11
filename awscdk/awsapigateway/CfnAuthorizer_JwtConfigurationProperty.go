package awsapigateway


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   jwtConfigurationProperty := &JwtConfigurationProperty{
//   	DefaultAlgorithms: &[]*string{
//   		jsii.String("defaultAlgorithms"),
//   	},
//   	Issuers: &[]interface{}{
//   		&JwtIssuerProperty{
//   			Audiences: &[]*string{
//   				jsii.String("audiences"),
//   			},
//   			Issuer: jsii.String("issuer"),
//
//   			// the properties below are optional
//   			AdditionalClaims: &[]interface{}{
//   				&JwtAdditionalClaimProperty{
//   					ClaimName: jsii.String("claimName"),
//   					Format: jsii.String("format"),
//
//   					// the properties below are optional
//   					ExpectedValues: &[]*string{
//   						jsii.String("expectedValues"),
//   					},
//   					Required: jsii.Boolean(false),
//   				},
//   			},
//   		},
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-apigateway-authorizer-jwtconfiguration.html
//
type CfnAuthorizer_JwtConfigurationProperty struct {
	// The signing algorithms the authorizer accepts: RS256, RS384, RS512, ES256, ES384 or ES512.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-apigateway-authorizer-jwtconfiguration.html#cfn-apigateway-authorizer-jwtconfiguration-defaultalgorithms
	//
	DefaultAlgorithms *[]*string `field:"required" json:"defaultAlgorithms" yaml:"defaultAlgorithms"`
	// The token issuers the authorizer accepts.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-apigateway-authorizer-jwtconfiguration.html#cfn-apigateway-authorizer-jwtconfiguration-issuers
	//
	Issuers interface{} `field:"required" json:"issuers" yaml:"issuers"`
}

