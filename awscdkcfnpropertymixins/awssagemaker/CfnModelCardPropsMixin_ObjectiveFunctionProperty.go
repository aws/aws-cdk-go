package awssagemaker


// The function that is optimized during model training.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_sagemaker as sagemaker } from '@aws-cdk/cfn-property-mixins';
//   const objectiveFunctionProperty: sagemaker.CfnModelCardPropsMixin.ObjectiveFunctionProperty = {
//     function: {
//       condition: 'condition',
//       facet: 'facet',
//       function: 'function',
//     },
//     notes: 'notes',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-modelcard-objectivefunction.html
//
type CfnModelCardPropsMixin_ObjectiveFunctionProperty struct {
	// A function object that details optimization direction, metric, and additional descriptions.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-modelcard-objectivefunction.html#cfn-sagemaker-modelcard-objectivefunction-function
	//
	Function interface{} `field:"optional" json:"function" yaml:"function"`
	// Notes about the object function, including other considerations for possible objective functions.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-modelcard-objectivefunction.html#cfn-sagemaker-modelcard-objectivefunction-notes
	//
	Notes *string `field:"optional" json:"notes" yaml:"notes"`
}

