package awsapigateway


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   jwtAdditionalClaimProperty := &JwtAdditionalClaimProperty{
//   	ClaimName: jsii.String("claimName"),
//   	Format: jsii.String("format"),
//
//   	// the properties below are optional
//   	ExpectedValues: &[]*string{
//   		jsii.String("expectedValues"),
//   	},
//   	Required: jsii.Boolean(false),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-apigateway-authorizer-jwtadditionalclaim.html
//
type CfnAuthorizer_JwtAdditionalClaimProperty struct {
	// The claim name.
	//
	// Can't be iss, aud, exp, nbf, iat, scope or scp.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-apigateway-authorizer-jwtadditionalclaim.html#cfn-apigateway-authorizer-jwtadditionalclaim-claimname
	//
	ClaimName *string `field:"required" json:"claimName" yaml:"claimName"`
	// The claim's format.
	//
	// SINGLE_STRING is the only format.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-apigateway-authorizer-jwtadditionalclaim.html#cfn-apigateway-authorizer-jwtadditionalclaim-format
	//
	Format *string `field:"required" json:"format" yaml:"format"`
	// The value the claim must have.
	//
	// Leave it out to check only that the claim is present.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-apigateway-authorizer-jwtadditionalclaim.html#cfn-apigateway-authorizer-jwtadditionalclaim-expectedvalues
	//
	ExpectedValues *[]*string `field:"optional" json:"expectedValues" yaml:"expectedValues"`
	// Whether the token must carry the claim.
	//
	// Defaults to false.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-apigateway-authorizer-jwtadditionalclaim.html#cfn-apigateway-authorizer-jwtadditionalclaim-required
	//
	Required interface{} `field:"optional" json:"required" yaml:"required"`
}

