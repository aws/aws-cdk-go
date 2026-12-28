package awssagemaker


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_sagemaker as sagemaker } from '@aws-cdk/cfn-property-mixins';
//   const parameterRangeProperty: sagemaker.CfnAlgorithmPropsMixin.ParameterRangeProperty = {
//     categoricalParameterRangeSpecification: {
//       values: ['values'],
//     },
//     continuousParameterRangeSpecification: {
//       maxValue: 'maxValue',
//       minValue: 'minValue',
//     },
//     integerParameterRangeSpecification: {
//       maxValue: 'maxValue',
//       minValue: 'minValue',
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-algorithm-parameterrange.html
//
type CfnAlgorithmPropsMixin_ParameterRangeProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-algorithm-parameterrange.html#cfn-sagemaker-algorithm-parameterrange-categoricalparameterrangespecification
	//
	CategoricalParameterRangeSpecification interface{} `field:"optional" json:"categoricalParameterRangeSpecification" yaml:"categoricalParameterRangeSpecification"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-algorithm-parameterrange.html#cfn-sagemaker-algorithm-parameterrange-continuousparameterrangespecification
	//
	ContinuousParameterRangeSpecification interface{} `field:"optional" json:"continuousParameterRangeSpecification" yaml:"continuousParameterRangeSpecification"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-algorithm-parameterrange.html#cfn-sagemaker-algorithm-parameterrange-integerparameterrangespecification
	//
	IntegerParameterRangeSpecification interface{} `field:"optional" json:"integerParameterRangeSpecification" yaml:"integerParameterRangeSpecification"`
}

