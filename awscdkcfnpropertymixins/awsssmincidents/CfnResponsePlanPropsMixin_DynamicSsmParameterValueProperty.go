package awsssmincidents


// The dynamic parameter value.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_ssmincidents as ssmincidents } from '@aws-cdk/cfn-property-mixins';
//   const dynamicSsmParameterValueProperty: ssmincidents.CfnResponsePlanPropsMixin.DynamicSsmParameterValueProperty = {
//     variable: 'variable',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ssmincidents-responseplan-dynamicssmparametervalue.html
//
type CfnResponsePlanPropsMixin_DynamicSsmParameterValueProperty struct {
	// Variable dynamic parameters.
	//
	// A parameter value is determined when an incident is created.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ssmincidents-responseplan-dynamicssmparametervalue.html#cfn-ssmincidents-responseplan-dynamicssmparametervalue-variable
	//
	Variable *string `field:"optional" json:"variable" yaml:"variable"`
}

