package awsmwaaserverless


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_mwaaserverless as mwaaserverless } from '@aws-cdk/cfn-property-mixins';
//   const scheduleConfigurationProperty: mwaaserverless.CfnWorkflowPropsMixin.ScheduleConfigurationProperty = {
//     cronExpression: 'cronExpression',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-mwaaserverless-workflow-scheduleconfiguration.html
//
type CfnWorkflowPropsMixin_ScheduleConfigurationProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-mwaaserverless-workflow-scheduleconfiguration.html#cfn-mwaaserverless-workflow-scheduleconfiguration-cronexpression
	//
	CronExpression *string `field:"optional" json:"cronExpression" yaml:"cronExpression"`
}

