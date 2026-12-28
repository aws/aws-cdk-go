package awsservicecatalog


// The list of parameters in JSON format.
//
// For example: `[{\"Name\":\"InstanceId\",\"Type\":\"TARGET\"}] or [{\"Name\":\"InstanceId\",\"Type\":\"TEXT_VALUE\"}]` .
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_servicecatalog as servicecatalog } from '@aws-cdk/cfn-property-mixins';
//   const definitionParameterProperty: servicecatalog.CfnServiceActionPropsMixin.DefinitionParameterProperty = {
//     key: 'key',
//     value: 'value',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-servicecatalog-serviceaction-definitionparameter.html
//
type CfnServiceActionPropsMixin_DefinitionParameterProperty struct {
	// The parameter key.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-servicecatalog-serviceaction-definitionparameter.html#cfn-servicecatalog-serviceaction-definitionparameter-key
	//
	Key *string `field:"optional" json:"key" yaml:"key"`
	// The value of the parameter.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-servicecatalog-serviceaction-definitionparameter.html#cfn-servicecatalog-serviceaction-definitionparameter-value
	//
	Value *string `field:"optional" json:"value" yaml:"value"`
}

