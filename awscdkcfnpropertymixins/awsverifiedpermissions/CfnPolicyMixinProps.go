package awsverifiedpermissions


// Properties for CfnPolicyPropsMixin.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_verifiedpermissions as verifiedpermissions } from '@aws-cdk/cfn-property-mixins';
//   const cfnPolicyMixinProps: verifiedpermissions.CfnPolicyMixinProps = {
//     definition: {
//       static: {
//         description: 'description',
//         statement: 'statement',
//       },
//       templateLinked: {
//         policyTemplateId: 'policyTemplateId',
//         principal: {
//           entityId: 'entityId',
//           entityType: 'entityType',
//         },
//         resource: {
//           entityId: 'entityId',
//           entityType: 'entityType',
//         },
//       },
//     },
//     name: 'name',
//     policyStoreId: 'policyStoreId',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-verifiedpermissions-policy.html
//
type CfnPolicyMixinProps struct {
	// Specifies the policy type and content to use for the new or updated policy.
	//
	// The definition structure must include either a `Static` or a `TemplateLinked` element.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-verifiedpermissions-policy.html#cfn-verifiedpermissions-policy-definition
	//
	Definition interface{} `field:"optional" json:"definition" yaml:"definition"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-verifiedpermissions-policy.html#cfn-verifiedpermissions-policy-name
	//
	Name *string `field:"optional" json:"name" yaml:"name"`
	// Specifies the `PolicyStoreId` of the policy store you want to store the policy in.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-verifiedpermissions-policy.html#cfn-verifiedpermissions-policy-policystoreid
	//
	PolicyStoreId *string `field:"optional" json:"policyStoreId" yaml:"policyStoreId"`
}

