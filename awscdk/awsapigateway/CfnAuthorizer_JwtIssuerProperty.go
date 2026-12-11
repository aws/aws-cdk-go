package awsapigateway


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   jwtIssuerProperty := &JwtIssuerProperty{
//   	Audiences: &[]*string{
//   		jsii.String("audiences"),
//   	},
//   	Issuer: jsii.String("issuer"),
//
//   	// the properties below are optional
//   	AdditionalClaims: &[]interface{}{
//   		&JwtAdditionalClaimProperty{
//   			ClaimName: jsii.String("claimName"),
//   			Format: jsii.String("format"),
//
//   			// the properties below are optional
//   			ExpectedValues: &[]*string{
//   				jsii.String("expectedValues"),
//   			},
//   			Required: jsii.Boolean(false),
//   		},
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-apigateway-authorizer-jwtissuer.html
//
type CfnAuthorizer_JwtIssuerProperty struct {
	// The values that the token's aud claim must contain at least one of.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-apigateway-authorizer-jwtissuer.html#cfn-apigateway-authorizer-jwtissuer-audiences
	//
	Audiences *[]*string `field:"required" json:"audiences" yaml:"audiences"`
	// The HTTPS URL that the token's iss claim must match.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-apigateway-authorizer-jwtissuer.html#cfn-apigateway-authorizer-jwtissuer-issuer
	//
	Issuer *string `field:"required" json:"issuer" yaml:"issuer"`
	// Other claims the token must carry.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-apigateway-authorizer-jwtissuer.html#cfn-apigateway-authorizer-jwtissuer-additionalclaims
	//
	AdditionalClaims interface{} `field:"optional" json:"additionalClaims" yaml:"additionalClaims"`
}

