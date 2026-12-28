package awssecurityhub


// A list of security controls and control parameter values that are included in a configuration policy.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_securityhub as securityhub } from '@aws-cdk/cfn-property-mixins';
//   const securityControlCustomParameterProperty: securityhub.CfnConfigurationPolicyPropsMixin.SecurityControlCustomParameterProperty = {
//     parameters: {
//       parametersKey: {
//         value: {
//           boolean: false,
//           double: 123,
//           enum: 'enum',
//           enumList: ['enumList'],
//           integer: 123,
//           integerList: [123],
//           string: 'string',
//           stringList: ['stringList'],
//         },
//         valueType: 'valueType',
//       },
//     },
//     securityControlId: 'securityControlId',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-securityhub-configurationpolicy-securitycontrolcustomparameter.html
//
type CfnConfigurationPolicyPropsMixin_SecurityControlCustomParameterProperty struct {
	// An object that specifies parameter values for a control in a configuration policy.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-securityhub-configurationpolicy-securitycontrolcustomparameter.html#cfn-securityhub-configurationpolicy-securitycontrolcustomparameter-parameters
	//
	Parameters interface{} `field:"optional" json:"parameters" yaml:"parameters"`
	// The ID of the security control.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-securityhub-configurationpolicy-securitycontrolcustomparameter.html#cfn-securityhub-configurationpolicy-securitycontrolcustomparameter-securitycontrolid
	//
	SecurityControlId *string `field:"optional" json:"securityControlId" yaml:"securityControlId"`
}

