package awsredshiftserverless


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_redshiftserverless as redshiftserverless } from '@aws-cdk/cfn-property-mixins';
//   const configParameterProperty: redshiftserverless.CfnExpressConfigurationPropsMixin.ConfigParameterProperty = {
//     parameterKey: 'parameterKey',
//     parameterValue: 'parameterValue',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-redshiftserverless-expressconfiguration-configparameter.html
//
type CfnExpressConfigurationPropsMixin_ConfigParameterProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-redshiftserverless-expressconfiguration-configparameter.html#cfn-redshiftserverless-expressconfiguration-configparameter-parameterkey
	//
	ParameterKey *string `field:"optional" json:"parameterKey" yaml:"parameterKey"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-redshiftserverless-expressconfiguration-configparameter.html#cfn-redshiftserverless-expressconfiguration-configparameter-parametervalue
	//
	ParameterValue *string `field:"optional" json:"parameterValue" yaml:"parameterValue"`
}

