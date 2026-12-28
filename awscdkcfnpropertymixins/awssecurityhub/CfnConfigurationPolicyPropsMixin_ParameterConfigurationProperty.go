package awssecurityhub


// An object that provides the current value of a security control parameter and identifies whether it has been customized.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_securityhub as securityhub } from '@aws-cdk/cfn-property-mixins';
//   const parameterConfigurationProperty: securityhub.CfnConfigurationPolicyPropsMixin.ParameterConfigurationProperty = {
//     value: {
//       boolean: false,
//       double: 123,
//       enum: 'enum',
//       enumList: ['enumList'],
//       integer: 123,
//       integerList: [123],
//       string: 'string',
//       stringList: ['stringList'],
//     },
//     valueType: 'valueType',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-securityhub-configurationpolicy-parameterconfiguration.html
//
type CfnConfigurationPolicyPropsMixin_ParameterConfigurationProperty struct {
	// The current value of a control parameter.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-securityhub-configurationpolicy-parameterconfiguration.html#cfn-securityhub-configurationpolicy-parameterconfiguration-value
	//
	Value interface{} `field:"optional" json:"value" yaml:"value"`
	// Identifies whether a control parameter uses a custom user-defined value or subscribes to the default AWS Security Hub CSPM behavior.
	//
	// When `ValueType` is set equal to `DEFAULT` , the default behavior can be a specific Security Hub CSPM default value, or the default behavior can be to ignore a specific parameter. When `ValueType` is set equal to `DEFAULT` , Security Hub CSPM ignores user-provided input for the `Value` field.
	//
	// When `ValueType` is set equal to `CUSTOM` , the `Value` field can't be empty.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-securityhub-configurationpolicy-parameterconfiguration.html#cfn-securityhub-configurationpolicy-parameterconfiguration-valuetype
	//
	ValueType *string `field:"optional" json:"valueType" yaml:"valueType"`
}

