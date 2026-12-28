package awssagemaker


// The configuration for container metrics scraping.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_sagemaker as sagemaker } from '@aws-cdk/cfn-property-mixins';
//   const containerMetricsConfigProperty: sagemaker.CfnInferenceComponentPropsMixin.ContainerMetricsConfigProperty = {
//     metricsEndpoints: [{
//       metricPublishFrequencyInSeconds: 123,
//       metricsEndpointPath: 'metricsEndpointPath',
//     }],
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-inferencecomponent-containermetricsconfig.html
//
type CfnInferenceComponentPropsMixin_ContainerMetricsConfigProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-inferencecomponent-containermetricsconfig.html#cfn-sagemaker-inferencecomponent-containermetricsconfig-metricsendpoints
	//
	MetricsEndpoints interface{} `field:"optional" json:"metricsEndpoints" yaml:"metricsEndpoints"`
}

