package awsses


// The structure containing traffic policy conditions and actions.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_ses as ses } from '@aws-cdk/cfn-property-mixins';
//   const policyStatementProperty: ses.CfnMailManagerTrafficPolicyPropsMixin.PolicyStatementProperty = {
//     action: 'action',
//     conditions: [{
//       booleanExpression: {
//         evaluate: {
//           analysis: {
//             analyzer: 'analyzer',
//             resultField: 'resultField',
//           },
//           isInAddressList: {
//             addressLists: ['addressLists'],
//             attribute: 'attribute',
//           },
//         },
//         operator: 'operator',
//       },
//       ipExpression: {
//         evaluate: {
//           attribute: 'attribute',
//         },
//         operator: 'operator',
//         values: ['values'],
//       },
//       ipv6Expression: {
//         evaluate: {
//           attribute: 'attribute',
//         },
//         operator: 'operator',
//         values: ['values'],
//       },
//       stringExpression: {
//         evaluate: {
//           analysis: {
//             analyzer: 'analyzer',
//             resultField: 'resultField',
//           },
//           attribute: 'attribute',
//         },
//         operator: 'operator',
//         values: ['values'],
//       },
//       tlsExpression: {
//         evaluate: {
//           attribute: 'attribute',
//         },
//         operator: 'operator',
//         value: 'value',
//       },
//     }],
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ses-mailmanagertrafficpolicy-policystatement.html
//
type CfnMailManagerTrafficPolicyPropsMixin_PolicyStatementProperty struct {
	// The action that informs a traffic policy resource to either allow or block the email if it matches a condition in the policy statement.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ses-mailmanagertrafficpolicy-policystatement.html#cfn-ses-mailmanagertrafficpolicy-policystatement-action
	//
	Action *string `field:"optional" json:"action" yaml:"action"`
	// The list of conditions to apply to incoming messages for filtering email traffic.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ses-mailmanagertrafficpolicy-policystatement.html#cfn-ses-mailmanagertrafficpolicy-policystatement-conditions
	//
	Conditions interface{} `field:"optional" json:"conditions" yaml:"conditions"`
}

