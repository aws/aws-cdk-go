package awssagemaker


// A parameter to activate explainers.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_sagemaker as sagemaker } from '@aws-cdk/cfn-property-mixins';
//   const explainerConfigProperty: sagemaker.CfnEndpointConfigPropsMixin.ExplainerConfigProperty = {
//     clarifyExplainerConfig: {
//       enableExplanations: 'enableExplanations',
//       inferenceConfig: {
//         contentTemplate: 'contentTemplate',
//         featureHeaders: ['featureHeaders'],
//         featuresAttribute: 'featuresAttribute',
//         featureTypes: ['featureTypes'],
//         labelAttribute: 'labelAttribute',
//         labelHeaders: ['labelHeaders'],
//         labelIndex: 123,
//         maxPayloadInMb: 123,
//         maxRecordCount: 123,
//         probabilityAttribute: 'probabilityAttribute',
//         probabilityIndex: 123,
//       },
//       shapConfig: {
//         numberOfSamples: 123,
//         seed: 123,
//         shapBaselineConfig: {
//           mimeType: 'mimeType',
//           shapBaseline: 'shapBaseline',
//           shapBaselineUri: 'shapBaselineUri',
//         },
//         textConfig: {
//           granularity: 'granularity',
//           language: 'language',
//         },
//         useLogit: false,
//       },
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-endpointconfig-explainerconfig.html
//
type CfnEndpointConfigPropsMixin_ExplainerConfigProperty struct {
	// A member of `ExplainerConfig` that contains configuration parameters for the SageMaker Clarify explainer.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-endpointconfig-explainerconfig.html#cfn-sagemaker-endpointconfig-explainerconfig-clarifyexplainerconfig
	//
	ClarifyExplainerConfig interface{} `field:"optional" json:"clarifyExplainerConfig" yaml:"clarifyExplainerConfig"`
}

