package awssecurityhub


// An object that defines which security controls are enabled in an AWS Security Hub CSPM configuration policy.
//
// The enablement status of a control is aligned across all of the enabled standards in an account.
//
// This property is required only if `ServiceEnabled` is set to `true` in your configuration policy.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_securityhub as securityhub } from '@aws-cdk/cfn-property-mixins';
//   const securityControlsConfigurationProperty: securityhub.CfnConfigurationPolicyPropsMixin.SecurityControlsConfigurationProperty = {
//     disabledSecurityControlIdentifiers: ['disabledSecurityControlIdentifiers'],
//     enabledSecurityControlIdentifiers: ['enabledSecurityControlIdentifiers'],
//     securityControlCustomParameters: [{
//       parameters: {
//         parametersKey: {
//           value: {
//             boolean: false,
//             double: 123,
//             enum: 'enum',
//             enumList: ['enumList'],
//             integer: 123,
//             integerList: [123],
//             string: 'string',
//             stringList: ['stringList'],
//           },
//           valueType: 'valueType',
//         },
//       },
//       securityControlId: 'securityControlId',
//     }],
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-securityhub-configurationpolicy-securitycontrolsconfiguration.html
//
type CfnConfigurationPolicyPropsMixin_SecurityControlsConfigurationProperty struct {
	// A list of security controls that are disabled in the configuration policy.
	//
	// Provide only one of `EnabledSecurityControlIdentifiers` or `DisabledSecurityControlIdentifiers` .
	//
	// If you provide `DisabledSecurityControlIdentifiers` , Security Hub CSPM enables all other controls not in the list, and enables [AutoEnableControls](https://docs.aws.amazon.com/securityhub/1.0/APIReference/API_UpdateSecurityHubConfiguration.html#securityhub-UpdateSecurityHubConfiguration-request-AutoEnableControls) .
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-securityhub-configurationpolicy-securitycontrolsconfiguration.html#cfn-securityhub-configurationpolicy-securitycontrolsconfiguration-disabledsecuritycontrolidentifiers
	//
	DisabledSecurityControlIdentifiers *[]*string `field:"optional" json:"disabledSecurityControlIdentifiers" yaml:"disabledSecurityControlIdentifiers"`
	// A list of security controls that are enabled in the configuration policy.
	//
	// Provide only one of `EnabledSecurityControlIdentifiers` or `DisabledSecurityControlIdentifiers` .
	//
	// If you provide `EnabledSecurityControlIdentifiers` , Security Hub CSPM disables all other controls not in the list, and disables [AutoEnableControls](https://docs.aws.amazon.com/securityhub/1.0/APIReference/API_UpdateSecurityHubConfiguration.html#securityhub-UpdateSecurityHubConfiguration-request-AutoEnableControls) .
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-securityhub-configurationpolicy-securitycontrolsconfiguration.html#cfn-securityhub-configurationpolicy-securitycontrolsconfiguration-enabledsecuritycontrolidentifiers
	//
	EnabledSecurityControlIdentifiers *[]*string `field:"optional" json:"enabledSecurityControlIdentifiers" yaml:"enabledSecurityControlIdentifiers"`
	// A list of security controls and control parameter values that are included in a configuration policy.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-securityhub-configurationpolicy-securitycontrolsconfiguration.html#cfn-securityhub-configurationpolicy-securitycontrolsconfiguration-securitycontrolcustomparameters
	//
	SecurityControlCustomParameters interface{} `field:"optional" json:"securityControlCustomParameters" yaml:"securityControlCustomParameters"`
}

