package awssagemaker


// The configuration object of the schedule that SageMaker follows when updating the AMI.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_sagemaker as sagemaker } from '@aws-cdk/cfn-property-mixins';
//   const scheduledUpdateConfigProperty: sagemaker.CfnClusterPropsMixin.ScheduledUpdateConfigProperty = {
//     deploymentConfig: {
//       autoRollbackConfiguration: [{
//         alarmName: 'alarmName',
//       }],
//       rollingUpdatePolicy: {
//         maximumBatchSize: {
//           type: 'type',
//           value: 123,
//         },
//         rollbackMaximumBatchSize: {
//           type: 'type',
//           value: 123,
//         },
//       },
//       waitIntervalInSeconds: 123,
//     },
//     scheduleExpression: 'scheduleExpression',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-cluster-scheduledupdateconfig.html
//
type CfnClusterPropsMixin_ScheduledUpdateConfigProperty struct {
	// The configuration to use when updating the AMI versions.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-cluster-scheduledupdateconfig.html#cfn-sagemaker-cluster-scheduledupdateconfig-deploymentconfig
	//
	DeploymentConfig interface{} `field:"optional" json:"deploymentConfig" yaml:"deploymentConfig"`
	// A cron expression that specifies the schedule that SageMaker follows when updating the AMI.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-cluster-scheduledupdateconfig.html#cfn-sagemaker-cluster-scheduledupdateconfig-scheduleexpression
	//
	ScheduleExpression *string `field:"optional" json:"scheduleExpression" yaml:"scheduleExpression"`
}

