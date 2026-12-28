package awsrds


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_rds as rds } from '@aws-cdk/cfn-property-mixins';
//   const deploymentTaskProperty: rds.CfnDeploymentPropsMixin.DeploymentTaskProperty = {
//     taskName: 'taskName',
//     taskStatus: 'taskStatus',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-rds-deployment-deploymenttask.html
//
type CfnDeploymentPropsMixin_DeploymentTaskProperty struct {
	// The name of a Blue/Green Deployment provisioning task.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-rds-deployment-deploymenttask.html#cfn-rds-deployment-deploymenttask-taskname
	//
	TaskName *string `field:"optional" json:"taskName" yaml:"taskName"`
	// The status of a Blue/Green Deployment provisioning task.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-rds-deployment-deploymenttask.html#cfn-rds-deployment-deploymenttask-taskstatus
	//
	TaskStatus *string `field:"optional" json:"taskStatus" yaml:"taskStatus"`
}

