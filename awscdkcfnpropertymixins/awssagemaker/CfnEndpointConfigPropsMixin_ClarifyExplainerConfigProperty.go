package awssagemaker


// The configuration parameters for the SageMaker Clarify explainer.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_sagemaker as sagemaker } from '@aws-cdk/cfn-property-mixins';
//   const clarifyExplainerConfigProperty: sagemaker.CfnEndpointConfigPropsMixin.ClarifyExplainerConfigProperty = {
//     enableExplanations: 'enableExplanations',
//     inferenceConfig: {
//       contentTemplate: 'contentTemplate',
//       featureHeaders: ['featureHeaders'],
//       featuresAttribute: 'featuresAttribute',
//       featureTypes: ['featureTypes'],
//       labelAttribute: 'labelAttribute',
//       labelHeaders: ['labelHeaders'],
//       labelIndex: 123,
//       maxPayloadInMb: 123,
//       maxRecordCount: 123,
//       probabilityAttribute: 'probabilityAttribute',
//       probabilityIndex: 123,
//     },
//     shapConfig: {
//       numberOfSamples: 123,
//       seed: 123,
//       shapBaselineConfig: {
//         mimeType: 'mimeType',
//         shapBaseline: 'shapBaseline',
//         shapBaselineUri: 'shapBaselineUri',
//       },
//       textConfig: {
//         granularity: 'granularity',
//         language: 'language',
//       },
//       useLogit: false,
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-endpointconfig-clarifyexplainerconfig.html
//
type CfnEndpointConfigPropsMixin_ClarifyExplainerConfigProperty struct {
	// A JMESPath boolean expression used to filter which records to explain.
	//
	// Explanations are activated by default. See [`EnableExplanations`](https://docs.aws.amazon.com/sagemaker/latest/dg/clarify-online-explainability-create-endpoint.html#clarify-online-explainability-create-endpoint-enable) for additional information.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-endpointconfig-clarifyexplainerconfig.html#cfn-sagemaker-endpointconfig-clarifyexplainerconfig-enableexplanations
	//
	EnableExplanations *string `field:"optional" json:"enableExplanations" yaml:"enableExplanations"`
	// The inference configuration parameter for the model container.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-endpointconfig-clarifyexplainerconfig.html#cfn-sagemaker-endpointconfig-clarifyexplainerconfig-inferenceconfig
	//
	InferenceConfig interface{} `field:"optional" json:"inferenceConfig" yaml:"inferenceConfig"`
	// The configuration for SHAP analysis.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-endpointconfig-clarifyexplainerconfig.html#cfn-sagemaker-endpointconfig-clarifyexplainerconfig-shapconfig
	//
	ShapConfig interface{} `field:"optional" json:"shapConfig" yaml:"shapConfig"`
}

