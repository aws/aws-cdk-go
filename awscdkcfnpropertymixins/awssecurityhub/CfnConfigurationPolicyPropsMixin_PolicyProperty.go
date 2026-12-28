package awssecurityhub


// An object that defines how AWS Security Hub CSPM is configured.
//
// It includes whether Security Hub CSPM is enabled or disabled, a list of enabled security standards, a list of enabled or disabled security controls, and a list of custom parameter values for specified controls. If you provide a list of security controls that are enabled in the configuration policy, Security Hub CSPM disables all other controls (including newly released controls). If you provide a list of security controls that are disabled in the configuration policy, Security Hub CSPM enables all other controls (including newly released controls).
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_securityhub as securityhub } from '@aws-cdk/cfn-property-mixins';
//   const policyProperty: securityhub.CfnConfigurationPolicyPropsMixin.PolicyProperty = {
//     securityHub: {
//       enabledStandardIdentifiers: ['enabledStandardIdentifiers'],
//       securityControlsConfiguration: {
//         disabledSecurityControlIdentifiers: ['disabledSecurityControlIdentifiers'],
//         enabledSecurityControlIdentifiers: ['enabledSecurityControlIdentifiers'],
//         securityControlCustomParameters: [{
//           parameters: {
//             parametersKey: {
//               value: {
//                 boolean: false,
//                 double: 123,
//                 enum: 'enum',
//                 enumList: ['enumList'],
//                 integer: 123,
//                 integerList: [123],
//                 string: 'string',
//                 stringList: ['stringList'],
//               },
//               valueType: 'valueType',
//             },
//           },
//           securityControlId: 'securityControlId',
//         }],
//       },
//       serviceEnabled: false,
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-securityhub-configurationpolicy-policy.html
//
type CfnConfigurationPolicyPropsMixin_PolicyProperty struct {
	// The AWS service that the configuration policy applies to.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-securityhub-configurationpolicy-policy.html#cfn-securityhub-configurationpolicy-policy-securityhub
	//
	SecurityHub interface{} `field:"optional" json:"securityHub" yaml:"securityHub"`
}

