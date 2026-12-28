package awsssm


// The `TaskInvocationParameters` property type specifies the task execution parameters for a maintenance window task in AWS Systems Manager .
//
// `TaskInvocationParameters` is a property of the [AWS::SSM::MaintenanceWindowTask](https://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-ssm-maintenancewindowtask.html) property type.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_ssm as ssm } from '@aws-cdk/cfn-property-mixins';
//
//   declare const parameters: any;
//   const taskInvocationParametersProperty: ssm.CfnMaintenanceWindowTaskPropsMixin.TaskInvocationParametersProperty = {
//     maintenanceWindowAutomationParameters: {
//       documentVersion: 'documentVersion',
//       parameters: parameters,
//     },
//     maintenanceWindowLambdaParameters: {
//       clientContext: 'clientContext',
//       payload: 'payload',
//       qualifier: 'qualifier',
//     },
//     maintenanceWindowRunCommandParameters: {
//       cloudWatchOutputConfig: {
//         cloudWatchLogGroupName: 'cloudWatchLogGroupName',
//         cloudWatchOutputEnabled: false,
//       },
//       comment: 'comment',
//       documentHash: 'documentHash',
//       documentHashType: 'documentHashType',
//       documentVersion: 'documentVersion',
//       notificationConfig: {
//         notificationArn: 'notificationArn',
//         notificationEvents: ['notificationEvents'],
//         notificationType: 'notificationType',
//       },
//       outputS3BucketName: 'outputS3BucketName',
//       outputS3KeyPrefix: 'outputS3KeyPrefix',
//       parameters: parameters,
//       serviceRoleArn: 'serviceRoleArn',
//       timeoutSeconds: 123,
//     },
//     maintenanceWindowStepFunctionsParameters: {
//       input: 'input',
//       name: 'name',
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ssm-maintenancewindowtask-taskinvocationparameters.html
//
type CfnMaintenanceWindowTaskPropsMixin_TaskInvocationParametersProperty struct {
	// The parameters for an `AUTOMATION` task type.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ssm-maintenancewindowtask-taskinvocationparameters.html#cfn-ssm-maintenancewindowtask-taskinvocationparameters-maintenancewindowautomationparameters
	//
	MaintenanceWindowAutomationParameters interface{} `field:"optional" json:"maintenanceWindowAutomationParameters" yaml:"maintenanceWindowAutomationParameters"`
	// The parameters for a `LAMBDA` task type.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ssm-maintenancewindowtask-taskinvocationparameters.html#cfn-ssm-maintenancewindowtask-taskinvocationparameters-maintenancewindowlambdaparameters
	//
	MaintenanceWindowLambdaParameters interface{} `field:"optional" json:"maintenanceWindowLambdaParameters" yaml:"maintenanceWindowLambdaParameters"`
	// The parameters for a `RUN_COMMAND` task type.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ssm-maintenancewindowtask-taskinvocationparameters.html#cfn-ssm-maintenancewindowtask-taskinvocationparameters-maintenancewindowruncommandparameters
	//
	MaintenanceWindowRunCommandParameters interface{} `field:"optional" json:"maintenanceWindowRunCommandParameters" yaml:"maintenanceWindowRunCommandParameters"`
	// The parameters for a `STEP_FUNCTIONS` task type.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ssm-maintenancewindowtask-taskinvocationparameters.html#cfn-ssm-maintenancewindowtask-taskinvocationparameters-maintenancewindowstepfunctionsparameters
	//
	MaintenanceWindowStepFunctionsParameters interface{} `field:"optional" json:"maintenanceWindowStepFunctionsParameters" yaml:"maintenanceWindowStepFunctionsParameters"`
}

