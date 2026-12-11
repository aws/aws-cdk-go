package awsapiportal

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
)

// Properties for defining a `CfnProductSharingPolicy`.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   cfnProductSharingPolicyProps := &CfnProductSharingPolicyProps{
//   	PolicyDocument: jsii.String("policyDocument"),
//   	ProductId: jsii.String("productId"),
//
//   	// the properties below are optional
//   	Tags: &[]CfnTag{
//   		&CfnTag{
//   			Key: jsii.String("key"),
//   			Value: jsii.String("value"),
//   		},
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-apiportal-productsharingpolicy.html
//
type CfnProductSharingPolicyProps struct {
	// JSON IAM-style resource-based policy document.
	//
	// Size limit raised to 409,600 chars per RAM's recommended public-policy onboarding guidance.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-apiportal-productsharingpolicy.html#cfn-apiportal-productsharingpolicy-policydocument
	//
	PolicyDocument *string `field:"required" json:"policyDocument" yaml:"policyDocument"`
	// The identifier of the parent Product.
	//
	// Singleton key for this CFN type.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-apiportal-productsharingpolicy.html#cfn-apiportal-productsharingpolicy-productid
	//
	ProductId *string `field:"required" json:"productId" yaml:"productId"`
	// The tags associated with the product sharing policy.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-apiportal-productsharingpolicy.html#cfn-apiportal-productsharingpolicy-tags
	//
	Tags *[]*awscdk.CfnTag `field:"optional" json:"tags" yaml:"tags"`
}

