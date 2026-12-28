package awssagemaker


// The details of the alarm to monitor during the AMI update.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_sagemaker as sagemaker } from '@aws-cdk/cfn-property-mixins';
//   const alarmDetailsProperty: sagemaker.CfnClusterPropsMixin.AlarmDetailsProperty = {
//     alarmName: 'alarmName',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-cluster-alarmdetails.html
//
type CfnClusterPropsMixin_AlarmDetailsProperty struct {
	// The name of the alarm.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-cluster-alarmdetails.html#cfn-sagemaker-cluster-alarmdetails-alarmname
	//
	AlarmName *string `field:"optional" json:"alarmName" yaml:"alarmName"`
}

