package awscognito


// Properties for CfnCIMDPolicyPropsMixin.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   cfnCIMDPolicyMixinProps := &CfnCIMDPolicyMixinProps{
//   	CacheDuration: jsii.Number(123),
//   	ClientId: jsii.String("clientId"),
//   	PolicyName: jsii.String("policyName"),
//   	UrlPatterns: &[]*string{
//   		jsii.String("urlPatterns"),
//   	},
//   	UserPoolId: jsii.String("userPoolId"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-cognito-cimdpolicy.html
//
type CfnCIMDPolicyMixinProps struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-cognito-cimdpolicy.html#cfn-cognito-cimdpolicy-cacheduration
	//
	CacheDuration *float64 `field:"optional" json:"cacheDuration" yaml:"cacheDuration"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-cognito-cimdpolicy.html#cfn-cognito-cimdpolicy-clientid
	//
	ClientId *string `field:"optional" json:"clientId" yaml:"clientId"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-cognito-cimdpolicy.html#cfn-cognito-cimdpolicy-policyname
	//
	PolicyName *string `field:"optional" json:"policyName" yaml:"policyName"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-cognito-cimdpolicy.html#cfn-cognito-cimdpolicy-urlpatterns
	//
	UrlPatterns *[]*string `field:"optional" json:"urlPatterns" yaml:"urlPatterns"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-cognito-cimdpolicy.html#cfn-cognito-cimdpolicy-userpoolid
	//
	UserPoolId *string `field:"optional" json:"userPoolId" yaml:"userPoolId"`
}

