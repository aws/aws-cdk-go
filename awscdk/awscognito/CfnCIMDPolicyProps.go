package awscognito


// Properties for defining a `CfnCIMDPolicy`.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   cfnCIMDPolicyProps := &CfnCIMDPolicyProps{
//   	ClientId: jsii.String("clientId"),
//   	PolicyName: jsii.String("policyName"),
//   	UrlPatterns: &[]*string{
//   		jsii.String("urlPatterns"),
//   	},
//   	UserPoolId: jsii.String("userPoolId"),
//
//   	// the properties below are optional
//   	CacheDuration: jsii.Number(123),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-cognito-cimdpolicy.html
//
type CfnCIMDPolicyProps struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-cognito-cimdpolicy.html#cfn-cognito-cimdpolicy-clientid
	//
	ClientId *string `field:"required" json:"clientId" yaml:"clientId"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-cognito-cimdpolicy.html#cfn-cognito-cimdpolicy-policyname
	//
	PolicyName *string `field:"required" json:"policyName" yaml:"policyName"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-cognito-cimdpolicy.html#cfn-cognito-cimdpolicy-urlpatterns
	//
	UrlPatterns *[]*string `field:"required" json:"urlPatterns" yaml:"urlPatterns"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-cognito-cimdpolicy.html#cfn-cognito-cimdpolicy-userpoolid
	//
	UserPoolId *string `field:"required" json:"userPoolId" yaml:"userPoolId"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-cognito-cimdpolicy.html#cfn-cognito-cimdpolicy-cacheduration
	//
	CacheDuration *float64 `field:"optional" json:"cacheDuration" yaml:"cacheDuration"`
}

