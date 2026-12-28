package awscloudformation


// Properties for CfnTypePolicyPropsMixin.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   var policyDocument interface{}
//
//   cfnTypePolicyMixinProps := &CfnTypePolicyMixinProps{
//   	PolicyDocument: policyDocument,
//   	TypeArn: jsii.String("typeArn"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-cloudformation-typepolicy.html
//
type CfnTypePolicyMixinProps struct {
	// The type policy document, as a JSON object.
	//
	// Each statement must allow or deny the cloudformation:DescribeType action on the type's unversioned ARN, to principals in your organization (account IDs, account root ARNs, or "*" with an aws:PrincipalOrgID or aws:PrincipalOrgPaths condition). The policy can have at most 25 statements and 8,192 characters. The service stores the document in a canonical form, so keep the form the service returns, to avoid drift.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-cloudformation-typepolicy.html#cfn-cloudformation-typepolicy-policydocument
	//
	PolicyDocument interface{} `field:"optional" json:"policyDocument" yaml:"policyDocument"`
	// The Amazon Resource Name (ARN) of the private resource type the policy is attached to, without a version, for example arn:aws:cloudformation:us-east-1:111122223333:type/resource/MyOrg-MyService-MyResource.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-cloudformation-typepolicy.html#cfn-cloudformation-typepolicy-typearn
	//
	TypeArn *string `field:"optional" json:"typeArn" yaml:"typeArn"`
}

