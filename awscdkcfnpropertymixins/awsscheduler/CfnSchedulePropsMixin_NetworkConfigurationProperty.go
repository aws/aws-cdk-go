package awsscheduler


// Specifies the network configuration for an ECS task.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_scheduler as scheduler } from '@aws-cdk/cfn-property-mixins';
//   const networkConfigurationProperty: scheduler.CfnSchedulePropsMixin.NetworkConfigurationProperty = {
//     awsvpcConfiguration: {
//       assignPublicIp: 'assignPublicIp',
//       securityGroups: ['securityGroups'],
//       subnets: ['subnets'],
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-scheduler-schedule-networkconfiguration.html
//
type CfnSchedulePropsMixin_NetworkConfigurationProperty struct {
	// Specifies the Amazon VPC subnets and security groups for the task, and whether a public IP address is to be used.
	//
	// This structure is relevant only for ECS tasks that use the awsvpc network mode.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-scheduler-schedule-networkconfiguration.html#cfn-scheduler-schedule-networkconfiguration-awsvpcconfiguration
	//
	AwsvpcConfiguration interface{} `field:"optional" json:"awsvpcConfiguration" yaml:"awsvpcConfiguration"`
}

