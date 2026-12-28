package awssecurityhub


// An object that defines how AWS Security Hub CSPM is configured.
//
// The configuration policy includes whether Security Hub CSPM is enabled or disabled, a list of enabled security standards, a list of enabled or disabled security controls, and a list of custom parameter values for specified controls. If you provide a list of security controls that are enabled in the configuration policy, Security Hub CSPM disables all other controls (including newly released controls). If you provide a list of security controls that are disabled in the configuration policy, Security Hub CSPM enables all other controls (including newly released controls).
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_securityhub as securityhub } from '@aws-cdk/cfn-property-mixins';
//   const securityHubPolicyProperty: securityhub.CfnConfigurationPolicyPropsMixin.SecurityHubPolicyProperty = {
//     enabledStandardIdentifiers: ['enabledStandardIdentifiers'],
//     securityControlsConfiguration: {
//       disabledSecurityControlIdentifiers: ['disabledSecurityControlIdentifiers'],
//       enabledSecurityControlIdentifiers: ['enabledSecurityControlIdentifiers'],
//       securityControlCustomParameters: [{
//         parameters: {
//           parametersKey: {
//             value: {
//               boolean: false,
//               double: 123,
//               enum: 'enum',
//               enumList: ['enumList'],
//               integer: 123,
//               integerList: [123],
//               string: 'string',
//               stringList: ['stringList'],
//             },
//             valueType: 'valueType',
//           },
//         },
//         securityControlId: 'securityControlId',
//       }],
//     },
//     serviceEnabled: false,
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-securityhub-configurationpolicy-securityhubpolicy.html
//
type CfnConfigurationPolicyPropsMixin_SecurityHubPolicyProperty struct {
	// A list that defines which security standards are enabled in the configuration policy.
	//
	// This property is required only if `ServiceEnabled` is set to `true` in your configuration policy.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-securityhub-configurationpolicy-securityhubpolicy.html#cfn-securityhub-configurationpolicy-securityhubpolicy-enabledstandardidentifiers
	//
	EnabledStandardIdentifiers *[]*string `field:"optional" json:"enabledStandardIdentifiers" yaml:"enabledStandardIdentifiers"`
	// An object that defines which security controls are enabled in the configuration policy.
	//
	// The enablement status of a control is aligned across all of the enabled standards in an account.
	//
	// This property is required only if `ServiceEnabled` is set to true in your configuration policy.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-securityhub-configurationpolicy-securityhubpolicy.html#cfn-securityhub-configurationpolicy-securityhubpolicy-securitycontrolsconfiguration
	//
	SecurityControlsConfiguration interface{} `field:"optional" json:"securityControlsConfiguration" yaml:"securityControlsConfiguration"`
	// Indicates whether Security Hub CSPM is enabled in the policy.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-securityhub-configurationpolicy-securityhubpolicy.html#cfn-securityhub-configurationpolicy-securityhubpolicy-serviceenabled
	//
	ServiceEnabled interface{} `field:"optional" json:"serviceEnabled" yaml:"serviceEnabled"`
}

