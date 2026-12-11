package awsapigateway


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   jwtIssuerProperty := &JwtIssuerProperty{
//   	AdditionalClaims: &[]interface{}{
//   		&JwtAdditionalClaimProperty{
//   			ClaimName: jsii.String("claimName"),
//   			ExpectedValues: &[]*string{
//   				jsii.String("expectedValues"),
//   			},
//   			Format: jsii.String("format"),
//   			Required: jsii.Boolean(false),
//   		},
//   	},
//   	Audiences: &[]*string{
//   		jsii.String("audiences"),
//   	},
//   	Issuer: jsii.String("issuer"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-apigateway-authorizer-jwtissuer.html
//
type CfnAuthorizerPropsMixin_JwtIssuerProperty struct {
	// Other claims the token must carry.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-apigateway-authorizer-jwtissuer.html#cfn-apigateway-authorizer-jwtissuer-additionalclaims
	//
	AdditionalClaims interface{} `field:"optional" json:"additionalClaims" yaml:"additionalClaims"`
	// The values that the token's aud claim must contain at least one of.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-apigateway-authorizer-jwtissuer.html#cfn-apigateway-authorizer-jwtissuer-audiences
	//
	Audiences *[]*string `field:"optional" json:"audiences" yaml:"audiences"`
	// The HTTPS URL that the token's iss claim must match.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-apigateway-authorizer-jwtissuer.html#cfn-apigateway-authorizer-jwtissuer-issuer
	//
	Issuer *string `field:"optional" json:"issuer" yaml:"issuer"`
}

