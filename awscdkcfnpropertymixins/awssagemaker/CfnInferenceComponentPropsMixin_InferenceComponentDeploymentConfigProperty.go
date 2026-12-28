package awssagemaker


// The deployment configuration for an endpoint that hosts inference components.
//
// The configuration includes the desired deployment strategy and rollback settings.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_sagemaker as sagemaker } from '@aws-cdk/cfn-property-mixins';
//   const inferenceComponentDeploymentConfigProperty: sagemaker.CfnInferenceComponentPropsMixin.InferenceComponentDeploymentConfigProperty = {
//     autoRollbackConfiguration: {
//       alarms: [{
//         alarmName: 'alarmName',
//       }],
//     },
//     rollingUpdatePolicy: {
//       maximumBatchSize: {
//         type: 'type',
//         value: 123,
//       },
//       maximumExecutionTimeoutInSeconds: 123,
//       rollbackMaximumBatchSize: {
//         type: 'type',
//         value: 123,
//       },
//       waitIntervalInSeconds: 123,
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-inferencecomponent-inferencecomponentdeploymentconfig.html
//
type CfnInferenceComponentPropsMixin_InferenceComponentDeploymentConfigProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-inferencecomponent-inferencecomponentdeploymentconfig.html#cfn-sagemaker-inferencecomponent-inferencecomponentdeploymentconfig-autorollbackconfiguration
	//
	AutoRollbackConfiguration interface{} `field:"optional" json:"autoRollbackConfiguration" yaml:"autoRollbackConfiguration"`
	// Specifies a rolling deployment strategy for updating a SageMaker AI endpoint.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-inferencecomponent-inferencecomponentdeploymentconfig.html#cfn-sagemaker-inferencecomponent-inferencecomponentdeploymentconfig-rollingupdatepolicy
	//
	RollingUpdatePolicy interface{} `field:"optional" json:"rollingUpdatePolicy" yaml:"rollingUpdatePolicy"`
}

